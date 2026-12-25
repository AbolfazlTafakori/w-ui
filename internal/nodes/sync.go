package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/fleet"
	"github.com/abolfazl/w-ui/internal/idset"
	"github.com/abolfazl/w-ui/internal/service"
)

// Carrying the panel's decisions out to the servers that terminate tunnels.
//
// The shape is the one Marzban settled on and it is the right one: the panel
// that holds the records is a data plane like any other, with no special case
// for itself. Its own tunnels are programmed by its own reconciler; a remote
// node's tunnels are pushed to the panel running there and programmed by that
// one's reconciler. Usage comes back from both and lands in a single total.
//
// What crosses the wire is desired state, never a command. A node that was
// unreachable for an hour is not owed a replay: the next successful push is the
// whole truth, and its counters kept accumulating in the meantime so nothing
// was lost either.

const (
	// syncTimeout bounds one call to one node. Long enough for a panel with a
	// few thousand peers to accept a push, short enough that an unreachable
	// node does not hold the round open.
	syncTimeout = 30 * time.Second

	// sessionInterval is how often each node is asked what is live on it.
	// Fast, because it decides whether a customer's second device is let
	// on, and cheap, because the answer is a few bytes per live session
	// rather than the whole state.
	sessionInterval = 3 * time.Second

	// syncInterval is how often the desired state is pushed.
	//
	// Slower than the local reconciler on purpose. This crosses the internet to
	// another machine, and the thing it carries — who is allowed on — changes
	// when a customer runs out, not every two seconds. Usage is drained on the
	// same beat, so a customer's spending on a node reaches their total within
	// one interval.
	syncInterval = 20 * time.Second
)

// Syncer keeps remote nodes matching this panel's records.
type Syncer struct {
	db  *gorm.DB
	log *slog.Logger
	// onReport is where what a node counted is handed back to the caller,
	// charged at the node's price: what each customer spent, folded into the
	// same per-customer total the local kernel feeds, and what each of their
	// files carried, by the file's id on this panel.
	onReport func([]fleet.NodeUsage, []fleet.NodeDeviceUsage)

	// Sessions is where what a node reports live on it is handed back, for
	// the connections limit. Holds answers which devices the panel has
	// decided to hold off, carried in every push. Either may be nil.
	Sessions func(nodeID uint, sessions []fleet.NodeSession)
	Holds    func() map[uint]time.Time

	// XUIMirror holds a 3x-ui node's inbounds as this panel's tunnels
	// there (service.Interfaces.MirrorXUI).
	XUIMirror func(ctx context.Context, nodeID uint, host string, seen []service.XUIInboundSeen) error
	// xuiRounds counts each 3x-ui or Pasarguard node's rounds, for
	// rereading its links; inboundPrints is each one's inbounds' fingerprints
	// the round before (xrayround.go).
	xuiRounds map[uint]int
	// xuiSeen is, per 3x-ui node, since when each of its files has been seen
	// online: how the oldest connection is told from the newest.
	xuiSeen map[uint]map[uint]time.Time
	// xuiAddrs is, per 3x-ui node, how many places each online file was
	// last seen connecting from, and xuiAddrsAt when that was asked.
	xuiAddrs   map[uint]map[string]int
	xuiAddrsAt map[uint]time.Time
	// addrsWG is the address questions still out, for a test to wait on.
	addrsWG       sync.WaitGroup
	inboundPrints map[uint]map[int]string

	mu sync.Mutex
	// lastErr is the failure already reported per node, so an unreachable node
	// does not write the same line to the log three times a minute forever.
	lastErr map[uint]string
}

// NewSyncer builds the loop. onReport is called with whatever a node reports.
func NewSyncer(db *gorm.DB, onReport func([]fleet.NodeUsage, []fleet.NodeDeviceUsage), log *slog.Logger) *Syncer {
	return &Syncer{
		db:       db,
		log:      log,
		onReport: onReport,
		lastErr:  map[uint]string{},
	}
}

// Start runs until ctx is done.
func (s *Syncer) Start(ctx context.Context) {
	go func() {
		t := time.NewTicker(syncInterval)
		defer t.Stop()

		// Straight away, so a panel that has just restarted does not leave a
		// node running whatever it had for the first interval.
		s.Round(ctx)

		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.Round(ctx)
			}
		}
	}()
	go func() {
		t := time.NewTicker(sessionInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s.sessionsRound(ctx)
			}
		}
	}()
}

// sessionsRound asks every node what is live on it. Nodes in parallel, as
// in Round; a node that does not answer keeps its last report until it
// goes stale on the reconciler's side.
func (s *Syncer) sessionsRound(ctx context.Context) {
	if s.Sessions == nil {
		return
	}
	var remotes []model.Node
	if err := s.db.WithContext(ctx).
		Where("kind IN ? AND enabled = ?", []model.NodeKind{model.KindRemote, model.KindXUI, model.KindPG}, true).
		Find(&remotes).Error; err != nil {
		s.log.Warn("could not list the nodes to ask what is live", "error", err)
		return
	}
	var wg sync.WaitGroup
	for i := range remotes {
		node := remotes[i]
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch node.Kind {
			case model.KindXUI:
				s.xuiSessions(ctx, node)
				return
			case model.KindPG:
				s.pgSessions(ctx, node)
				return
			}
			var reply struct {
				Sessions []fleet.NodeSession `json:"sessions"`
			}
			if err := s.post(ctx, node, "/api/node/sessions", nil, &reply); err != nil {
				return // reported by the next Round, which fails the same way
			}
			s.Sessions(node.ID, reply.Sessions)
		}()
	}
	wg.Wait()
}

// PushHold tells one node, now, to hold a device off. Called from the
// reconciler's tick, so the call itself happens off that goroutine; the
// next push carries the same hold again in case this one is lost.
func (s *Syncer) PushHold(nodeID uint, hold fleet.NodeHold) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), syncTimeout)
		defer cancel()
		var node model.Node
		if err := s.db.WithContext(ctx).First(&node, nodeID).Error; err != nil {
			s.log.Warn("could not read the node to hold a device off on", "node", nodeID, "error", err)
			return
		}
		// A 3x-ui or Pasarguard node has no hold of its own: its round
		// switches the held file off there, and is run now rather than at
		// the next interval.
		switch node.Kind {
		case model.KindXUI:
			s.xuiOne(ctx, node)
			return
		case model.KindPG:
			s.pgOne(ctx, node)
			return
		}
		body := map[string]any{"holds": []fleet.NodeHold{hold}}
		if err := s.post(ctx, node, "/api/node/hold", body, nil); err != nil {
			s.log.Warn("could not hold a device off on a node", "node", node.Name, "error", err)
		}
	}()
}

// Round pushes to every enabled remote node and drains what they counted.
//
// Nodes are done in parallel: one that has gone away must not delay the others,
// and with ten nodes a serial round would spend its whole interval waiting on
// timeouts.
func (s *Syncer) Round(ctx context.Context) {
	var remotes []model.Node
	if err := s.db.WithContext(ctx).
		Where("kind IN ? AND enabled = ?", []model.NodeKind{model.KindRemote, model.KindXUI, model.KindPG}, true).
		Find(&remotes).Error; err != nil {
		s.log.Error("could not list nodes to sync", "error", err)
		return
	}
	if len(remotes) == 0 {
		return
	}

	var wg sync.WaitGroup
	for i := range remotes {
		node := remotes[i]
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch node.Kind {
			case model.KindXUI:
				s.xuiOne(ctx, node)
				return
			case model.KindPG:
				s.pgOne(ctx, node)
				return
			}
			s.one(ctx, node)
		}()
	}
	wg.Wait()
}

func (s *Syncer) one(ctx context.Context, node model.Node) {
	states, err := s.desired(ctx, node.ID, node.OverAllowance)
	if err != nil {
		s.report(node, fmt.Errorf("could not build the state for it: %w", err))
		return
	}

	keep := make([]uint, 0, len(states))
	for _, state := range states {
		if err := s.post(ctx, node, "/api/node/sync", state, nil); err != nil {
			s.report(node, fmt.Errorf("pushing %s: %w", state.Interface.Name, err))
			return
		}
		keep = append(keep, state.Interface.OriginID)
	}

	// Drained after the push, so a customer disabled in this round stops before
	// their last bytes are counted rather than after. The same call names
	// the tunnels the node should still have, so one deleted here is taken
	// down there.
	var reply struct {
		Usage   []fleet.NodeUsage       `json:"usage"`
		Devices []fleet.NodeDeviceUsage `json:"devices"`
	}
	if err := s.post(ctx, node, "/api/node/usage", map[string]any{"keep": keep}, &reply); err != nil {
		s.report(node, fmt.Errorf("reading its usage: %w", err))
		return
	}
	// The node's own allowance is counted in what actually crossed its wire,
	// before the coefficient: the coefficient is a price, and the host bills
	// bytes. Recorded even when it is zero, so a month that rolls over on a
	// quiet node still rolls over.
	var raw uint64
	for _, u := range reply.Usage {
		raw += u.Bytes
	}
	if err := fleet.RecordNodeTraffic(ctx, s.db, node.ID, raw, time.Now().UTC()); err != nil {
		s.log.Warn("could not record what a node carried", "node", node.Name, "error", err)
	}

	if (len(reply.Usage) > 0 || len(reply.Devices) > 0) && s.onReport != nil {
		clientOf, err := s.customersOf(ctx, reply.Devices)
		if err != nil {
			// Charged anyway, each file on its own: a customer's usage is
			// never held back for want of their files' owners.
			s.log.Warn("could not read whose files a node reported", "node", node.Name, "error", err)
		}
		s.onReport(chargeReport(reply.Usage, reply.Devices, node.UsageCoefficient, clientOf))
	}
	s.report(node, nil)
}

// customersOf reads which customer each reported file belongs to.
func (s *Syncer) customersOf(ctx context.Context, devices []fleet.NodeDeviceUsage) (map[uint]uint, error) {
	out := make(map[uint]uint, len(devices))
	if len(devices) == 0 {
		return out, nil
	}
	ids := make([]uint, 0, len(devices))
	for _, d := range devices {
		ids = append(ids, d.OriginID)
	}
	for _, part := range idset.Chunks(idset.Unique(ids), idset.Batch) {
		var rows []struct {
			ID       uint
			ClientID uint
		}
		if err := s.db.WithContext(ctx).Model(&model.Account{}).Select("id, client_id").
			Where("id IN ?", part).Scan(&rows).Error; err != nil {
			return out, err
		}
		for _, r := range rows {
			out[r.ID] = r.ClientID
		}
	}
	return out, nil
}

// desired builds one payload per tunnel assigned to this node.
//
// Per tunnel rather than one big payload: a node with three interfaces should
// not have all three refused because one of them has a customer with a bad row,
// and a failure that names the tunnel is one an operator can act on.
func (s *Syncer) desired(ctx context.Context, nodeID uint, spent bool) ([]fleet.NodeState, error) {
	db := s.db.WithContext(ctx)

	// The node's OpenConnect certificate is this panel's to make and renew,
	// as for its own tunnels. Its IKEv2 devices' certificates are made beside
	// the reconciler (reconciler.issueCertificates), for every node: a key
	// is slow, and made here thousands of them held the node's sync back.
	if err := service.EnsureOpenConnectCerts(ctx, s.db, nodeID, service.PanelCert{}, time.Now()); err != nil {
		s.log.Warn("OpenConnect certificates for a node", "node", nodeID, "error", err)
	}

	var interfaces []model.Interface
	if err := db.Where("node_id = ?", nodeID).Find(&interfaces).Error; err != nil {
		return nil, fmt.Errorf("load interfaces: %w", err)
	}
	if len(interfaces) == 0 {
		return nil, nil
	}

	ids := make([]uint, 0, len(interfaces))
	for _, iface := range interfaces {
		ids = append(ids, iface.ID)
	}

	var accounts []model.Account
	if err := db.Where("interface_id IN ?", ids).Find(&accounts).Error; err != nil {
		return nil, fmt.Errorf("load accounts: %w", err)
	}

	clientIDs := make([]uint, 0, len(accounts))
	seen := map[uint]bool{}
	for _, a := range accounts {
		if !seen[a.ClientID] {
			seen[a.ClientID] = true
			clientIDs = append(clientIDs, a.ClientID)
		}
	}

	clients := map[uint]model.Client{}
	if len(clientIDs) > 0 {
		for _, part := range idset.Chunks(clientIDs, idset.Batch) {
			var rows []model.Client
			if err := db.Where("id IN ?", part).Find(&rows).Error; err != nil {
				return nil, fmt.Errorf("load clients: %w", err)
			}
			for _, c := range rows {
				clients[c.ID] = c
			}
		}
	}

	var holds map[uint]time.Time
	if s.Holds != nil {
		holds = s.Holds()
	}
	// Who above a customer is paused, read once for the push. A failed read
	// fails the push: the node keeps what it had rather than being told the
	// paused are served.
	suspended, err := service.SuspendedOwners(ctx, db, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("read paused operators: %w", err)
	}

	out := make([]fleet.NodeState, 0, len(interfaces))
	for _, iface := range interfaces {
		state := fleet.NodeState{Interface: interfaceState(iface)}

		grouped := map[uint][]fleet.NodeAccount{}
		for _, a := range accounts {
			if a.InterfaceID != iface.ID {
				continue
			}
			na := fleet.NodeAccount{
				OriginID:      a.ID,
				DeviceName:    a.DeviceName,
				IP:            a.IP,
				Enabled:       a.Enabled,
				PrivateKey:    a.PrivateKey,
				PublicKey:     a.PublicKey,
				PresharedKey:  a.PresharedKey,
				StealthSecret: a.StealthSecret,
				Username:      a.Username,
				Secret:        a.Secret,
				CertPEM:       a.CertPEM,
			}
			if until, held := holds[a.ID]; held {
				u := until
				na.HeldUntil = &u
			}
			grouped[a.ClientID] = append(grouped[a.ClientID], na)
		}

		for clientID, accs := range grouped {
			c, ok := clients[clientID]
			if !ok {
				continue
			}
			// The one decision a node is given. Everything behind it — the
			// allowance, the date, an operator's switch — was resolved here,
			// because the allowance is one number spent across every node and
			// only this panel can see the whole of it.
			// What they have left, for the node to hold them to in its own
			// kernel; none for a plan with no allowance.
			var allowance *uint64
			if c.QuotaBytes > 0 {
				left := uint64(0)
				if c.QuotaBytes > c.UsedBytes {
					left = c.QuotaBytes - c.UsedBytes
				}
				allowance = &left
			}
			state.Clients = append(state.Clients, fleet.NodeClient{
				OriginID: c.ID,
				// A server past its host's transfer allowance carries nobody.
				// Sent as a disabled customer rather than an omitted one so the
				// node keeps the record and lets them straight back on when the
				// month rolls over, instead of rebuilding every peer.
				Enabled:        !spent && service.ServesNow(&c, suspended),
				RateBitsPerSec: c.RateBitsPerSec,
				DeviceLimit:    c.DeviceLimit,
				AllowanceBytes: allowance,
				Accounts:       accs,
			})
		}
		out = append(out, state)
	}
	return out, nil
}

func interfaceState(iface model.Interface) fleet.NodeInterface {
	out := fleet.NodeInterface{
		OriginID:     iface.ID,
		Name:         iface.Name,
		Protocol:     iface.Protocol,
		Enabled:      iface.Enabled,
		ListenPort:   iface.ListenPort,
		Subnet:       iface.Subnet,
		EndpointHost: iface.EndpointHost,
		MTU:          iface.MTU,
		DNS:          iface.DNS,
		NATInterface: iface.NATInterface,
		Mode:         iface.Mode,
		// The server's own key material. It has to go: the node is the machine
		// that terminates the tunnel, and a customer's configuration names this
		// public key. Generating a second one there would hand every customer a
		// file for a server that does not exist.
		PrivateKey: iface.PrivateKey,
		PublicKey:  iface.PublicKey,
	}
	if awg := iface.AWG.V; awg != (model.AWGParams{}) {
		v := awg
		out.AWG = &v
	}
	if ovpn := iface.OpenVPN.V; ovpn.CACert != "" {
		v := ovpn
		out.OpenVPN = &v
	}
	if iface.Protocol == model.ProtocolL2TP {
		v := iface.L2TP.V
		out.L2TP = &v
	}
	if st := iface.Stealth.V; st != (model.StealthParams{}) {
		out.Stealth = &st
	}
	if iface.Protocol == model.ProtocolIKEv2 {
		v := iface.IKEv2.V
		v.CAKey = "" // the authority's key stays with the panel that issues
		out.IKEv2 = &v
	}
	if iface.Protocol == model.ProtocolOpenConnect {
		v := iface.OpenConnect.V
		out.OpenConnect = &v
	}
	out.ProxySettings = model.ProxySettingsOf(iface)
	return out
}

func (s *Syncer) post(ctx context.Context, node model.Node, path string, body, into any) error {
	return postNode(ctx, s.db, node, path, body, into)
}

// errNoEndpoint is a node that has no such endpoint: an older panel.
var errNoEndpoint = errors.New("it has no node endpoint")

// postNode calls a W-UI node's API: with its token, under the certificate
// rules set for it, and this panel's client certificate where it asks for one.
func postNode(ctx context.Context, db *gorm.DB, node model.Node, path string, body, into any) error {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode: %w", err)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()

	endpoint := strings.TrimRight(node.Address, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("bad address: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+node.Token)
	req.Header.Set("Content-Type", "application/json")

	// Built per node, because each carries its own idea of which certificate
	// to accept and a shared transport would pool a connection opened under
	// one node's rules and hand it to another.
	var id *Identity
	if node.TLSMode == model.TLSMutual {
		// Loaded only when a node asks for it: a panel managing nothing over
		// mutual TLS never mints a key it will not use.
		if id, err = EnsureIdentity(db); err != nil {
			return fmt.Errorf("could not load this panel's client certificate: %w", err)
		}
	}

	client, err := clientFor(node, syncTimeout, id)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach it: %w", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return fmt.Errorf("the token was refused; issue a new one on that panel")
	case resp.StatusCode == http.StatusNotFound:
		// The likeliest cause by far, and worth naming rather than reporting a
		// bare 404 an operator would go looking for in their own logs.
		return fmt.Errorf("%w; that panel is older than this one", errNoEndpoint)
	case resp.StatusCode >= 300:
		// A refusal says why; that is what the operator needs to read.
		var refused struct {
			Error string `json:"error"`
		}
		if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&refused) == nil && refused.Error != "" {
			return fmt.Errorf("it refused: %s", refused.Error)
		}
		return fmt.Errorf("it answered %s", resp.Status)
	}

	if into != nil {
		if err := json.NewDecoder(resp.Body).Decode(into); err != nil {
			return fmt.Errorf("it answered, but not like a W-UI panel")
		}
	}
	return nil
}

// report logs a node's state only when it changes.
func (s *Syncer) report(node model.Node, err error) {
	msg := ""
	if err != nil {
		msg = err.Error()
	}

	s.mu.Lock()
	previous := s.lastErr[node.ID]
	s.lastErr[node.ID] = msg
	s.mu.Unlock()

	if msg == previous {
		return
	}
	if err != nil {
		s.log.Warn("node is not in step with this panel", "node", node.Name, "error", err)
		return
	}
	s.log.Info("node is in step with this panel", "node", node.Name)
}

// SyncInterval is how often a node is asked what its customers used, which
// is the time the traffic in one report covers.
const SyncInterval = syncInterval
