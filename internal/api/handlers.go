package api

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/fleet"
	"github.com/abolfazl/w-ui/internal/i18n"
	"github.com/abolfazl/w-ui/internal/logger"
	"github.com/abolfazl/w-ui/internal/service"
)

// metaResponse tells the frontend what this server can actually do, so the UI
// offers only protocols that have a driver and warns when quota enforcement is
// not running.
type metaResponse struct {
	Version            string           `json:"version,omitempty"`
	Protocols          []model.Protocol `json:"protocols"`
	Locales            []string         `json:"locales"`
	DefaultLocale      string           `json:"defaultLocale"`
	EnforcementActive  bool             `json:"enforcementActive"`
	EnforcementMessage string           `json:"enforcementMessage,omitempty"`
	ShapingActive      bool             `json:"shapingActive"`
	ShapingMessage     string           `json:"shapingMessage,omitempty"`
	// AWGPresets are the ready I1-I5 packets the tunnel form offers.
	AWGPresets []service.AWGPreset `json:"awgPresets,omitempty"`
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	resp := metaResponse{
		Protocols:     backend.Registered(),
		Locales:       s.catalog.Locales(),
		DefaultLocale: i18n.DefaultLocale,
	}
	// The sign-in page needs the languages and nothing else. The version and
	// the state of the kernel engines -- whose messages name modules and
	// commands -- are for someone who has signed in.
	if !s.signedIn(r) {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp.Version = s.version
	resp.AWGPresets = service.AWGPresets()
	if err := s.enforcer.Health(r.Context()); err != nil {
		resp.EnforcementMessage = err.Error()
	} else {
		resp.EnforcementActive = true
	}
	if s.shaper != nil {
		if err := s.shaper.Health(r.Context()); err != nil {
			resp.ShapingMessage = err.Error()
		} else {
			resp.ShapingActive = true
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleMessages serves a locale merged over English, so the frontend never has
// to deal with a missing key.
func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	locale := r.PathValue("locale")
	writeJSON(w, http.StatusOK, map[string]any{
		"locale":    locale,
		"direction": i18n.DirectionOf(locale),
		"messages":  s.catalog.Messages(locale),
	})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	o, err := s.clients.Overview(r.Context())
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// --- interfaces -------------------------------------------------------------

// interfaceView pairs an interface with what it is carrying: how full its
// address pool is, and how many customers and how much traffic sit on it.
type interfaceView struct {
	model.Interface
	Allocated int    `json:"allocated"`
	Capacity  int    `json:"capacity"`
	Clients   int64  `json:"clients"`
	Devices   int64  `json:"devices"`
	UsedBytes uint64 `json:"usedBytes"`
	UpBytes   uint64 `json:"upBytes"`
	DownBytes uint64 `json:"downBytes"`
	Active    int64  `json:"active"`
	Disabled  int64  `json:"disabled"`
	Depleted  int64  `json:"depleted"`
	Online    int64  `json:"online"`
	// Speed is what the customers on it are moving right now; nil when
	// nothing is.
	Speed *model.Speed `json:"speed"`

	// Which server this tunnel runs on, and whether that server is answering.
	//
	// The id alone tells an operator nothing, and a tunnel on a node that has
	// gone quiet looks identical to one that is working: the panel holds the
	// records either way, and the customers on it are the ones who find out.
	NodeName  string `json:"nodeName"`
	NodeLocal bool   `json:"nodeLocal"`
	NodeUp    bool   `json:"nodeUp"`

	// Running is whether a driver is actually open for this tunnel, which is a
	// different question from whether the row is enabled. A tunnel switched on
	// whose port was taken, or whose tool is missing, is enabled and carrying
	// nobody — and telling those apart is the whole of "is this server up".
	Running bool `json:"running"`
}

// redactKeys strips the server's own key material from an interface before it
// leaves this process.
//
// The OpenVPN parameters are stored as JSON, so the struct that holds the
// server private key and the tls-crypt key is the same one the database column
// is built from — tagging those fields json:"-" would stop them being saved at
// all. They are removed here instead, on the way out.
//
// This matters more than it looks. Whoever holds the server key can present
// themselves as this VPN server to every customer on it, and a response body
// travels through browser memory, proxy logs and error reporting on its way to
// a page that never needed it.
func redactKeys(iface model.Interface) model.Interface {
	p := iface.OpenVPN.V
	configured := p.ServerKey != "" && p.CACert != ""

	p.ServerKey = ""
	p.TLSCryptKey = ""
	p.ServerCert = ""
	// The certificate authority stays: it is public by design, it is what every
	// customer's own configuration already carries, and the panel shows it.
	iface.OpenVPN = model.JSON(p)
	iface.Configured = configured

	// IKEv2's authority and server keys likewise; its certificates are
	// public, and a page shows them to whoever installs them.
	if iface.Protocol == model.ProtocolIKEv2 {
		k := iface.IKEv2.V
		iface.Configured = k.CAKey != "" && k.ServerKey != ""
		k.CAKey, k.ServerKey = "", ""
		iface.IKEv2 = model.JSON(k)
	}
	// OpenConnect's server key; its certificate is what every device is
	// shown anyway.
	if iface.Protocol == model.ProtocolOpenConnect {
		k := iface.OpenConnect.V
		iface.Configured = k.Key != "" && k.Cert != ""
		k.Key = ""
		iface.OpenConnect = model.JSON(k)
	}

	// A stealth transport's private keys: anchor's, drift's, relay's
	// and bare's, which profiles carry the public half of, and anchor's
	// certificate keys, whose holder can answer as this server to every
	// device that pins it. The certificates themselves are public: every
	// visitor is shown one.
	if k := iface.Stealth.V; k.Key != "" || k.PreviousKey != "" || k.CertKey != "" || k.PanelCertKey != "" || k.NodeKey != "" {
		k.Key, k.PreviousKey, k.CertKey, k.PanelCertKey, k.NodeKey = "", "", "", "", ""
		iface.Stealth = model.JSON(k)
	}

	// A proxy inbound's private keys: Reality's, whose holder can answer as
	// this server, and its certificate's.
	iface.RedactProxyKeys()

	// Whether the tunnel has stopped on its own allowance or lifetime, so a page
	// can tell that apart from one an operator switched off by hand.
	iface.OverCapacity = iface.OverCap()
	iface.Expired = iface.InboundExpired(time.Now().UTC())

	// The WireGuard private key is already hidden by its struct tag; cleared
	// here as well so this function is the one place to look.
	iface.PrivateKey = ""
	return iface
}

// interfaceViews builds the list once so both the interfaces page and the
// overview report the same numbers.
func (s *Server) interfaceViews(r *http.Request) ([]interfaceView, error) {
	list, err := s.ifaces.List(r.Context())
	if err != nil {
		return nil, err
	}
	loads, err := s.ifaces.Loads(r.Context())
	if err != nil {
		return nil, err
	}

	// One query for the names rather than one per row.
	nodesByID := map[uint]model.Node{}
	if all, err := s.nodes.List(r.Context()); err == nil {
		for _, n := range all {
			nodesByID[n.ID] = n
		}
	}

	out := make([]interfaceView, 0, len(list))
	for i := range list {
		v := interfaceView{Interface: redactKeys(list[i])}
		if n, ok := nodesByID[list[i].NodeID]; ok {
			v.NodeName = n.Name
			v.NodeLocal = n.Kind == model.KindLocal
			// The local node is up by definition: this code is running on it.
			v.NodeUp = v.NodeLocal || n.Reachable
		}
		if u, err := s.ifaces.PoolUsage(list[i].ID); err == nil {
			v.Allocated, v.Capacity = u.Allocated, u.Capacity
		}
		if l, ok := loads[list[i].ID]; ok {
			v.Clients, v.Devices, v.UsedBytes = l.Clients, l.Devices, l.UsedBytes
			v.UpBytes, v.DownBytes = l.UpBytes, l.DownBytes
			v.Active, v.Disabled, v.Depleted, v.Online = l.Active, l.Disabled, l.Depleted, l.Online
			v.Speed = l.Speed
		}
		// A tunnel on another node is that node's to run, and this panel has no
		// driver for it: reported as running when the node itself is answering,
		// which is as much as can be known from here.
		if v.NodeLocal || v.NodeName == "" {
			// Open AND confirmed up. A report engine that is configured but whose
			// agent has not answered is kept open so its accounts stay in sync,
			// yet it is not carrying anyone, so it is not "running" until its
			// status clears -- the same test the health metric uses.
			_, open := s.pool.Get(list[i].ID)
			v.Running = open && s.pool.ErrorFor(list[i].ID) == nil
		} else {
			v.Running = v.NodeUp && list[i].Enabled
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Server) handleListInterfaces(w http.ResponseWriter, r *http.Request) {
	out, err := s.interfaceViews(r)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	// A reseller reaches this only because the customer form needs a server
	// picker, and the picker must offer what the owner allowed them and
	// nothing else. What comes back is also thinner: a tunnel's load, its
	// address pool and which node runs it are the owner's business, and a
	// reseller reading them would be reading every other reseller's
	// customers in aggregate.
	sc := service.ScopeOf(r.Context())
	if sc.Restricted {
		allowed := make([]interfaceView, 0, len(out))
		for _, v := range out {
			if !sc.Allows(v.Interface.ID) {
				continue
			}
			allowed = append(allowed, interfaceView{
				Interface: model.Interface{
					ID:           v.Interface.ID,
					Name:         v.Interface.Name,
					Protocol:     v.Interface.Protocol,
					Mode:         v.Interface.Mode,
					Enabled:      v.Interface.Enabled,
					EndpointHost: v.Interface.EndpointHost,
					ListenPort:   v.Interface.ListenPort,
				},
				Running: v.Running,
			})
		}
		out = allowed
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleUpdateInterface(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in service.UpdateInterfaceInput
	if !decode(w, r, &in) {
		return
	}
	iface, err := s.ifaces.Update(r.Context(), id, in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, redactKeys(*iface))
}

func (s *Server) handleDrawAWG(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	num := func(k string) int {
		// A number with a fallback: what does not read is the default, as the code below says.
		n, _ := strconv.Atoi(q.Get(k))
		return n
	}
	p, err := s.ifaces.DrawAWGFor(r.Context(), uint(num("nodeId")), uint(num("except")), num("mtu"), q.Get("level"))
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleDeleteInterface(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.ifaces.Delete(r.Context(), id); err != nil {
		fail(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// openWaitInRequest bounds how long a request that opens a tunnel waits for it.
//
// A driver that hands the tunnel to an agent waits for the agent's first report
// (agentkit.OpenWait, ten seconds), which is the right patience for a service
// starting but far too long to hold an operator's request -- and, when the
// engine never answers, it held it for the whole ten. Past this the tunnel is
// left starting: the reconciler carries on from there and the panel shows it
// as it stands.
const openWaitInRequest = 4 * time.Second

func (s *Server) handleCreateInterface(w http.ResponseWriter, r *http.Request) {
	var in service.CreateInterfaceInput
	if !decode(w, r, &in) {
		return
	}
	iface, err := s.ifaces.Create(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}

	// Opened now rather than at the next tick, so the operator finds out here
	// whether the port was free and the tool was installed. A failure is
	// reported alongside the interface rather than instead of it: the row is
	// created either way, and the reconciler keeps retrying.
	out := map[string]any{"interface": redactKeys(*iface)}
	// Only a tunnel on this machine. One on another node has its kernel
	// somewhere else: opening a driver here would build a device nobody dials,
	// and its failure to open would be reported as a fault on a server that is
	// working. The sync loop carries it to the node that owns it instead.
	if s.pool != nil && iface.NodeID == s.localNodeID {
		ctx, cancel := context.WithTimeout(r.Context(), openWaitInRequest)
		defer cancel()
		if err := s.pool.Open(ctx, iface); err != nil {
			s.log.Warn("a new interface would not come up",
				"interface", iface.Name, "error", err)
			out["warning"] = humanMessage(err)
		}
	}
	writeJSON(w, http.StatusCreated, out)
}

// --- clients ----------------------------------------------------------

func (s *Server) handleListClients(w http.ResponseWriter, r *http.Request) {
	res, err := s.clients.List(r.Context(), listFilter(r))
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleMatchingIDs is every customer the list's filter matches, across every
// page: what "select all" selects.
func (s *Server) handleMatchingIDs(w http.ResponseWriter, r *http.Request) {
	ids, err := s.clients.MatchingIDs(r.Context(), listFilter(r))
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ids": ids, "total": len(ids)})
}

// listFilter reads the customer list's query string. The list and the
// matching selection read it through here alike, so selecting "every
// customer that matches" selects exactly what the list shows.
func listFilter(r *http.Request) service.ListFilter {
	q := r.URL.Query()
	// A number with a fallback: what does not read is the default, as the code below says.
	page, _ := strconv.Atoi(q.Get("page"))
	// A number with a fallback: what does not read is the default, as the code below says.
	perPage, _ := strconv.Atoi(q.Get("perPage"))
	return service.ListFilter{
		Search:   q.Get("search"),
		Status:   model.ClientStatus(q.Get("status")),
		Protocol: model.Protocol(q.Get("protocol")),
		Group:    q.Get("group"),
		Sort:     q.Get("sort"),
		Page:     page,
		PerPage:  perPage,

		// The filter drawer's fields. Repeatable ones arrive comma-separated so
		// the query string stays readable in a log and copyable from one.
		Buckets:      csv(q.Get("buckets")),
		Protocols:    protocols(csv(q.Get("protocols"))),
		InterfaceIDs: ids(csv(q.Get("interfaceIds"))),
		Groups:       csv(q.Get("groups")),
		ExpiryFrom:   whenParam(q.Get("expiryFrom")),
		ExpiryTo:     whenParam(q.Get("expiryTo")),
		UsedFrom:     gigabytesParam(q.Get("usedFromGB")),
		UsedTo:       gigabytesParam(q.Get("usedToGB")),
		Renews:       q.Get("renews"),
		HasNote:      q.Get("hasNote"),
	}
}

// Parsing the filter drawer's query string.
//
// Every one of these ignores what it cannot read rather than failing the
// request. A filter is a narrowing, and a narrowing nobody can parse should
// leave the list alone -- returning 400 because one value in a saved URL went
// stale would be worse than showing everything.

func csv(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func protocols(in []string) []model.Protocol {
	var out []model.Protocol
	for _, v := range in {
		if p := model.Protocol(v); p.Valid() {
			out = append(out, p)
		}
	}
	return out
}

func ids(in []string) []uint {
	var out []uint
	for _, v := range in {
		if n, err := strconv.ParseUint(v, 10, 32); err == nil && n > 0 {
			out = append(out, uint(n))
		}
	}
	return out
}

// whenParam reads a date the browser's date input produces, and treats it as
// the whole of that day rather than its first instant.
func whenParam(v string) *time.Time {
	if v == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		if t, err = time.Parse(time.RFC3339, v); err != nil {
			return nil
		}
	}
	return &t
}

func gigabytesParam(v string) *uint64 {
	if v == "" {
		return nil
	}
	gb, err := strconv.ParseFloat(v, 64)
	if err != nil || gb < 0 {
		return nil
	}
	bytes := uint64(gb * 1024 * 1024 * 1024)
	return &bytes
}

func (s *Server) handleCreateClient(w http.ResponseWriter, r *http.Request) {
	var in service.CreateInput
	if !decode(w, r, &in) {
		return
	}
	client, err := s.clients.Create(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	// Handed on as it was made: to a paused receiver it is off now.
	if in.HandTo != nil {
		s.reconcileNow()
	}
	writeJSON(w, http.StatusCreated, client)
}

func (s *Server) handleGetClient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	client, err := s.clients.Get(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, client)
}

func (s *Server) handleUpdateClient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in service.UpdateInput
	if !decode(w, r, &in) {
		return
	}
	client, err := s.clients.Update(r.Context(), id, in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if in.HandTo != nil {
		s.reconcileNow()
	}
	writeJSON(w, http.StatusOK, client)
}

func (s *Server) handleDeleteClient(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.clients.Delete(r.Context(), id); err != nil {
		fail(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleResetTraffic(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	client, err := s.clients.ResetTraffic(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, client)
}

// handleInterfaceProfile hands over the one OpenVPN file a tunnel has.
//
// The same file for everybody on it, on purpose: an OpenVPN profile carries
// nothing about who is connecting. An operator gives this out once and then
// sells access by creating credentials, which is also what makes revoking work
// — the customer's file keeps opening and connects to nothing.
func (s *Server) handleInterfaceProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	name, body, err := s.ifaces.Profile(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}

	h := w.Header()
	setDownload(h, name)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	// Writing an answer to a client that may have gone: there is nobody left to tell.
	_, _ = w.Write([]byte(body))
}

// handleClientConfigs hands an operator every configuration one customer has.
//
// An archive by default, because a .conf file holds exactly one [Interface]:
// a customer with two devices cannot be given one file, and joining them —
// which is what the subscription formats do — quietly delivers only the first.
func (s *Server) handleClientConfigs(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "zip"
	}

	bundle, err := s.subs.BundleForClient(r.Context(), id, format)
	if err != nil {
		fail(w, s.log, err)
		return
	}

	h := w.Header()
	h.Set("Content-Type", bundle.ContentType)
	h.Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", bundle.Filename))
	// These are keys. Nothing between here and the operator should keep a copy.
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	// Writing an answer to a client that may have gone: there is nobody left to tell.
	_, _ = w.Write(bundle.Body)
}

// handleBulk applies one action to a selected set of clients.
func (s *Server) handleBulk(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action string `json:"action"`
		IDs    []uint `json:"ids"`
	}
	if !decode(w, r, &body) {
		return
	}

	n, err := s.clients.Bulk(r.Context(), service.BulkAction(body.Action), body.IDs)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": n})
}

// --- devices ----------------------------------------------------------------

func (s *Server) handleAddDevice(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &body) {
		return
	}
	acc, err := s.clients.AddDevice(r.Context(), id, body.Name)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, acc)
}

func (s *Server) handleRemoveDevice(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.clients.RemoveDevice(r.Context(), id); err != nil {
		fail(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleProfile returns a device's configuration, either as JSON for the UI to
// display and turn into a QR code, or as a file download.
func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	all, err := s.clients.Profiles(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	// ?host= picks the file written for one host; without it, the first.
	profile := &all[0]
	if h := r.URL.Query().Get("host"); h != "" {
		for i := range all {
			if fmt.Sprint(all[i].HostID) == h {
				profile = &all[i]
			}
		}
	}

	if r.URL.Query().Get("download") != "1" {
		writeJSON(w, http.StatusOK, profile)
		return
	}
	setDownload(w.Header(), profile.Filename)
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(profile.Body)); err != nil {
		s.log.Error("write profile", "error", err)
	}
}

func pathID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	raw := r.PathValue("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid id %q", raw))
		return 0, false
	}
	return uint(id), true
}

// --- groups -----------------------------------------------------------------

func (s *Server) handleListGroups(w http.ResponseWriter, r *http.Request) {
	res, err := s.clients.Groups(r.Context())
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleGroupNames(w http.ResponseWriter, r *http.Request) {
	names, err := s.clients.ListGroupNames(r.Context())
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, names)
}

func (s *Server) handleRenameGroup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !decode(w, r, &body) {
		return
	}
	n, err := s.clients.RenameGroup(r.Context(), body.From, body.To)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": n})
}

// handleRotateKeys issues a customer fresh credentials for their files.
func (s *Server) handleRotateKeys(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	// SubToken rotates the subscription link in the same change, for the
	// button that means "everything this customer holds": one change, so
	// one charge for it.
	var body service.RotateInput
	if r.ContentLength != 0 && !decodeLenient(w, r, &body) {
		return
	}
	n, err := s.clients.RotateKeys(r.Context(), id, body)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	out := map[string]any{"rotated": n}
	if body.SubToken {
		token, err := s.subs.EnsureToken(r.Context(), id)
		if err != nil {
			fail(w, s.log, err)
			return
		}
		if link, err := s.subs.LinkFor(r.Context(), token, r.Host); err == nil {
			out["link"] = link
		}
		out["token"] = token
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAssignGroup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Group  string `json:"group"`
		IDs    []uint `json:"ids"`
		Remove bool   `json:"remove"`
	}
	if !decode(w, r, &body) {
		return
	}
	n, err := s.clients.AssignGroup(r.Context(), body.Group, body.IDs, body.Remove)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": n})
}

func (s *Server) handleGroupAction(w http.ResponseWriter, r *http.Request) {
	var op service.GroupOp
	if !decode(w, r, &op) {
		return
	}
	n, err := s.clients.ApplyToGroup(r.Context(), op)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": n})
}

// --- client bulk operations -------------------------------------------------

func (s *Server) handleAdjust(w http.ResponseWriter, r *http.Request) {
	var in service.AdjustInput
	if !decode(w, r, &in) {
		return
	}
	n, err := s.clients.Adjust(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": n})
}

// handleExtend adds time or traffic to the selected customers, or takes it
// back. A dry run says what would happen and changes nothing, which is what
// the page shows before it is confirmed.
func (s *Server) handleExtend(w http.ResponseWriter, r *http.Request) {
	var in service.ExtendInput
	if !decode(w, r, &in) {
		return
	}
	if in.DryRun {
		changedNothing(w)
	}
	res, err := s.clients.Extend(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if !in.DryRun && res.Changed > 0 {
		s.log.Warn("time or traffic changed for customers in bulk",
			"kind", in.Kind, "subtract", in.Subtract, "amount", res.Amount,
			"changed", res.Changed, "by", adminName(r), "ip", clientIP(r))
		// At once rather than at the next tick: a customer revived is back
		// on now, and one whose time was taken back is off now.
		s.reconcileNow()
	}
	writeJSON(w, http.StatusOK, res)
}

// handleTransfer hands customers to another operator.
func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	var in service.TransferInput
	if !decode(w, r, &in) {
		return
	}
	if in.DryRun {
		changedNothing(w)
	}
	res, err := s.clients.Transfer(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if !in.DryRun && res.Moved > 0 {
		s.log.Warn("customers handed to another operator", "to", in.To, "moved", res.Moved,
			"units", res.Units, "carryUsage", in.CarryUsage, "by", adminName(r), "ip", clientIP(r))
		// At once: a customer handed to a paused operator is off now.
		s.reconcileNow()
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleResetAll(w http.ResponseWriter, r *http.Request) {
	n, err := s.clients.ResetAllTraffic(r.Context())
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": n})
}

func (s *Server) handlePurge(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status string `json:"status"`
	}
	if !decode(w, r, &body) {
		return
	}
	n, err := s.clients.DeleteByStatus(r.Context(), model.ClientStatus(body.Status))
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"affected": n})
}

func (s *Server) handleCreateBatch(w http.ResponseWriter, r *http.Request) {
	var in service.BatchInput
	if !decode(w, r, &in) {
		return
	}
	created, err := s.clients.CreateBatch(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"created": len(created),
		"clients": created,
	})
}

// handleExport writes every client as JSON for the operator to keep.
//
// Credentials are left out: this is a record of who was sold what, not a
// portable copy of the tunnels, and an export that leaks keys is a liability
// sitting in someone's downloads folder.
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	page, err := s.clients.List(r.Context(), service.ListFilter{PerPage: 200, Page: 1})
	if err != nil {
		fail(w, s.log, err)
		return
	}

	all := make([]model.Client, 0, page.Total)
	all = append(all, page.Items...)
	for p := 2; int64(len(all)) < page.Total; p++ {
		next, err := s.clients.List(r.Context(), service.ListFilter{PerPage: 200, Page: p})
		if err != nil {
			fail(w, s.log, err)
			return
		}
		if len(next.Items) == 0 {
			break
		}
		all = append(all, next.Items...)
	}

	// Written in the shape import reads, so the file this produces is one the
	// panel can take back.
	records := make([]service.ClientRecord, 0, len(all))
	for _, c := range all {
		records = append(records, service.ToRecord(c))
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf("attachment; filename=%q",
			"wui-clients-"+time.Now().Format("2006-01-02")+".json"))
	writeJSON(w, http.StatusOK, map[string]any{
		"exportedAt": time.Now().UTC(),
		"count":      len(records),
		"clients":    records,
	})
}

// handleImport loads a client list produced by the export.
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	var in service.ImportInput
	if !decode(w, r, &in) {
		return
	}

	report, err := s.clients.Import(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	s.log.Info("client list imported",
		"created", report.Created, "replaced", report.Replaced,
		"skipped", report.Skipped, "failed", report.Failed)
	writeJSON(w, http.StatusOK, report)
}

// handleLogs serves the panel's recent log.
//
// Diagnosing a customer's problem otherwise means an SSH session and
// journalctl, on a different machine from the panel already open in front of
// whoever is looking.
func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := 200
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 1000 {
			limit = n
		}
	}
	level, search := q.Get("level"), q.Get("q")

	// The journal is the same panel's lines, kept by the system rather than by
	// this process — which is the only place they survive a restart, and a
	// restart is usually what an operator is asking about.
	if q.Get("source") == "journal" {
		entries, err := logger.Journal(r.Context(), limit, level, search)
		if err != nil {
			// Not a failure of the request. The page asked for a source this
			// server cannot offer, and should say so rather than show nothing.
			writeJSON(w, http.StatusOK, map[string]any{
				"entries": []logger.Entry{},
				"source":  "journal",
				"notice":  err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"entries": entries, "source": "journal"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"entries": logger.Recent.Recent(limit, level, search),
		"source":  "panel",
	})
}

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		Note string `json:"note"`
	}
	if !decode(w, r, &in) {
		return
	}
	g, err := s.clients.CreateGroup(r.Context(), in.Name, in.Note)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	ungrouped, err := s.clients.DeleteGroup(r.Context(), in.Name)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ungrouped": ungrouped})
}

// --- nodes ------------------------------------------------------------

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	list, err := s.nodes.List(r.Context())
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var in fleet.NodeInput
	if !decode(w, r, &in) {
		return
	}
	node, err := s.nodes.Create(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	// Probed straight away, so an operator finds out about a wrong address or a
	// refused token now rather than in half a minute.
	if s.prober != nil {
		s.prober.ProbeOne(r.Context(), *node)
		node = s.reloadNode(r.Context(), node)
	}
	writeJSON(w, http.StatusCreated, node)
}

func (s *Server) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in fleet.NodeInput
	if !decode(w, r, &in) {
		return
	}
	node, err := s.nodes.Update(r.Context(), id, in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if s.prober != nil {
		s.prober.ProbeOne(r.Context(), *node)
		node = s.reloadNode(r.Context(), node)
	}
	writeJSON(w, http.StatusOK, node)
}

// reloadNode is the node as the probe just left it, or as it was when it
// cannot be read again.
func (s *Server) reloadNode(ctx context.Context, node *model.Node) *model.Node {
	if fresh, err := s.nodes.Get(ctx, node.ID); err == nil {
		return fresh
	}
	return node
}

// handleNodeInboundKinds says what a node of another panel can serve.
func (s *Server) handleNodeInboundKinds(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	node, err := s.nodes.Get(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"kind": node.Kind, "version": node.Version,
		"kinds": service.InboundKinds(node.Kind, node.Version),
	})
}

// handleNodeUsers lists a node's own users that can be brought in.
func (s *Server) handleNodeUsers(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	users, err := s.clients.NodeUsers(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if users == nil {
		users = []service.ImportCandidate{}
	}
	writeJSON(w, http.StatusOK, users)
}

// handleImportNodeUsers brings a node's own users in as customers.
func (s *Server) handleImportNodeUsers(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Keys []string `json:"keys"`
	}
	if !decode(w, r, &in) {
		return
	}
	res, err := s.clients.ImportNodeUsers(r.Context(), id, in.Keys)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if res == nil {
		res = []service.ImportResult{}
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleXrayKeys(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind   string `json:"kind"`
		Method string `json:"method"`
		Domain string `json:"domain"`
	}
	if !decode(w, r, &in) {
		return
	}
	keys, err := service.XrayKeys(in.Kind, in.Method, in.Domain)
	if err != nil {
		fail(w, s.log, fmt.Errorf("%w: %v", service.ErrInvalid, err))
		return
	}
	writeJSON(w, http.StatusOK, keys)
}

func (s *Server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.nodes.Delete(r.Context(), id); err != nil {
		fail(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleProbeNode asks one node now, for the button next to it.
func (s *Server) handleProbeNode(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	node, err := s.nodes.Get(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if s.prober == nil {
		fail(w, s.log, fmt.Errorf("probing is not available"))
		return
	}

	s.prober.ProbeOne(r.Context(), *node)
	writeJSON(w, http.StatusOK, s.reloadNode(r.Context(), node))
}

func (s *Server) handleListTokens(w http.ResponseWriter, r *http.Request) {
	list, err := s.nodes.ListTokens(r.Context())
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleIssueToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	issued, err := s.nodes.IssueToken(r.Context(), in.Name)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	// The only time the secret exists outside the caller's hands. It is stored
	// as a hash, so this response is the one chance to copy it.
	writeJSON(w, http.StatusCreated, issued)
}

func (s *Server) handleUpdateToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := s.nodes.SetTokenEnabled(r.Context(), id, in.Enabled); err != nil {
		fail(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRevokeToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.nodes.RevokeToken(r.Context(), id); err != nil {
		fail(w, s.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleRestartInterface reopens one interface's driver.
//
// The reconciler heals most things on its own, but not a driver whose Open
// failed at startup — a tunnel whose port was taken, or whose tool was not yet
// installed. Without this the only way out is restarting the whole panel, which
// disconnects every customer on every other interface to fix one.
func (s *Server) handleRestartInterface(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	iface, err := s.ifaces.Get(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	// Through the pool, so the reopened driver is the one the reconciler will
	// use. Building a driver here and keeping it to ourselves is what the old
	// version did, and it left the interface looking restarted while nothing
	// was actually pushing peers to it.
	ctx, cancel := context.WithTimeout(r.Context(), openWaitInRequest)
	defer cancel()
	if err := s.pool.Open(ctx, iface); err != nil {
		// Reported rather than hidden: the reason a tunnel will not come up is
		// the whole content of this request.
		s.log.Warn("interface restart failed", "interface", iface.Name, "error", err)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        false,
			"interface": iface.Name,
			"error":     humanMessage(err),
		})
		return
	}

	s.log.Info("interface restarted", "interface", iface.Name)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "interface": iface.Name})
}

// handleCloneInterface copies a tunnel's settings into a new one.
func (s *Server) handleCloneInterface(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	var in service.CloneInput
	if !decode(w, r, &in) {
		return
	}

	iface, err := s.ifaces.Clone(r.Context(), id, in)
	if err != nil {
		fail(w, s.log, err)
		return
	}

	// Opened straight away, so an operator does not have to wait a tick to find
	// out whether the port they chose was free.
	if s.pool != nil && iface.NodeID == s.localNodeID {
		ctx, cancel := context.WithTimeout(r.Context(), openWaitInRequest)
		defer cancel()
		if err := s.pool.Open(ctx, iface); err != nil {
			s.log.Warn("the copy was created but would not start",
				"interface", iface.Name, "error", err)
		}
	}

	s.log.Info("interface copied", "id", id, "to", iface.Name,
		"by", adminName(r), "ip", clientIP(r))

	writeJSON(w, http.StatusCreated, redactKeys(*iface))
}
