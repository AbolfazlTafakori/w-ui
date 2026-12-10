package reconciler

import (
	"context"
	"time"

	"github.com/abolfazl/w-ui/internal/backend"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/enforce"
	"github.com/abolfazl/w-ui/internal/idset"
)

// collectSelfMetered folds the usage of the userspace drivers into the same
// billing path as the kernel's counters.
//
// A self-metered driver (xray) has no tunnel address for nftables to meter, so
// its bytes never reach collect's counter drain. Instead the driver reports
// them here, and they are submitted exactly as the drain's are: each account's
// own figure for its row in the per-user table, and the sum per customer, keyed
// the way the kernel drain keys a customer, so it meets the quota and the
// exhausted sweep cuts them off like anyone else. Nothing about enforce, the
// kernel table, or the address-based protocols is touched.
//
// It returns the bytes these drivers carried this tick, to add to the tick's
// throughput total. A server with no self-metered driver does one type
// assertion per interface and returns zero.
func (r *Reconciler) collectSelfMetered(ctx context.Context, now time.Time) uint64 {
	if r.pool == nil {
		return 0
	}

	// One account's worth of usage, before it is known which customer it
	// belongs to.
	type acctBytes struct {
		account  uint
		up, down uint64
	}
	var reported []acctBytes
	for ifaceID, b := range r.pool.All() {
		sm, ok := b.(backend.SelfMetered)
		if !ok {
			continue
		}
		usage, err := sm.Usage(ctx)
		if err != nil {
			r.log.Warn("self-metered driver usage unavailable", "interface", ifaceID, "error", err)
			continue
		}
		for _, u := range usage {
			if u.Up == 0 && u.Down == 0 {
				continue
			}
			reported = append(reported, acctBytes{u.Account, u.Up, u.Down})
		}
	}
	// The device's own row in the per-user table is measured on its own, just
	// as the kernel counts each file, and is written now -- it is keyed by
	// account and needs no client lookup, so it is durable even if the lookup
	// below fails. total is this tick's throughput: the fresh driver bytes
	// alone, never the carried-over ones, which were counted in their own tick.
	var total uint64
	for _, a := range reported {
		total += a.up + a.down
		r.writer.submit(trafficUpdate{AccountID: a.account, DevUp: a.up, DevDown: a.down, At: now})
	}

	// What each account owes its customer's quota: this tick's fresh bytes plus
	// anything an earlier tick drained but could not charge because the read
	// failed. Device rows for the carried-over bytes were already written in
	// their own tick, so only the client charge is carried here.
	owed := make(map[uint]usageDelta, len(reported)+len(r.pendingSM))
	for _, a := range reported {
		owed[a.account] = owed[a.account].add(usageDelta{Up: a.up, Down: a.down})
	}
	for acc, d := range r.pendingSM {
		owed[acc] = owed[acc].add(d)
	}
	if len(owed) == 0 {
		r.pendingSM = nil
		return total
	}

	// Which customer each account belongs to, read authoritatively from the
	// database rather than inferred: a customer's bill must not depend on
	// whether the account happened to be observed live this tick, or a byte
	// that crossed the quota would go uncharged and never cut anyone off.
	ids := make([]uint, 0, len(owed))
	for acc := range owed {
		ids = append(ids, acc)
	}
	clientOf, readErr := r.clientsOfAccounts(ctx, ids)

	perClient := map[uint]usageDelta{}
	var pending map[uint]usageDelta
	for acc, d := range owed {
		if cid, ok := clientOf[acc]; ok {
			perClient[cid] = perClient[cid].add(d)
			continue
		}
		// Unresolved. If the read failed, the account's row was simply not seen
		// and its bytes must be charged on a later tick, so carry them. If the
		// read succeeded and the account is still absent, it has been deleted --
		// there is no customer to charge, so the bytes are dropped on purpose.
		if readErr != nil {
			if pending == nil {
				pending = map[uint]usageDelta{}
			}
			pending[acc] = d
		}
	}
	r.pendingSM = pending

	for cid, d := range perClient {
		r.writer.submit(trafficUpdate{
			Key:   enforce.Key(cid),
			Bytes: d.Up + d.Down,
			Up:    d.Up,
			Down:  d.Down,
			At:    now,
		})
	}
	return total
}

// clientsOfAccounts reads which customer each account belongs to, in batches
// no statement is too small to name. The error is non-nil if any chunk failed
// to read, so the caller can tell an account that is genuinely gone (absent
// from a successful read) from one it could not look up (read failed) and must
// not drop.
func (r *Reconciler) clientsOfAccounts(ctx context.Context, ids []uint) (map[uint]uint, error) {
	out := make(map[uint]uint, len(ids))
	db := r.db.WithContext(ctx)
	var readErr error
	for _, part := range idset.Chunks(ids, idset.Batch) {
		var rows []struct {
			ID       uint
			ClientID uint
		}
		if err := db.Model(&model.Account{}).Select("id, client_id").
			Where("id IN ?", part).Scan(&rows).Error; err != nil {
			r.log.Warn("could not read which customers these self-metered accounts belong to", "error", err)
			if readErr == nil {
				readErr = err
			}
			continue
		}
		for _, row := range rows {
			out[row.ID] = row.ClientID
		}
	}
	return out, readErr
}
