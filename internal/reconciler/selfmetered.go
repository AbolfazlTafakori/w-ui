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
	if len(reported) == 0 {
		return 0
	}

	// Which customer each reported account belongs to, read authoritatively
	// from the database rather than inferred: a customer's bill must not depend
	// on whether the account happened to be observed live this tick, or a byte
	// that crossed the quota would go uncharged and never cut anyone off.
	ids := make([]uint, 0, len(reported))
	for _, a := range reported {
		ids = append(ids, a.account)
	}
	clientOf := r.clientsOfAccounts(ctx, ids)

	var total uint64
	perClient := map[uint]usageDelta{}
	for _, a := range reported {
		total += a.up + a.down
		// The device's own row in the per-user table, measured on its own just
		// as the kernel counts each file.
		r.writer.submit(trafficUpdate{AccountID: a.account, DevUp: a.up, DevDown: a.down, At: now})
		if cid, ok := clientOf[a.account]; ok {
			perClient[cid] = perClient[cid].add(usageDelta{Up: a.up, Down: a.down})
		}
	}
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
// no statement is too small to name.
func (r *Reconciler) clientsOfAccounts(ctx context.Context, ids []uint) map[uint]uint {
	out := make(map[uint]uint, len(ids))
	db := r.db.WithContext(ctx)
	for _, part := range idset.Chunks(ids, idset.Batch) {
		var rows []struct {
			ID       uint
			ClientID uint
		}
		if err := db.Model(&model.Account{}).Select("id, client_id").
			Where("id IN ?", part).Scan(&rows).Error; err != nil {
			r.log.Warn("could not read which customers these self-metered accounts belong to", "error", err)
			continue
		}
		for _, row := range rows {
			out[row.ID] = row.ClientID
		}
	}
	return out
}
