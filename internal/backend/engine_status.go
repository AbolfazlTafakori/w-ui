package backend

import (
	"errors"
	"fmt"
)

// ErrEngineStarting marks a report-based engine driver (xray, sing-box, and the
// agent-run tunnels) whose desired state was written to disk but whose agent
// has not yet confirmed the engine is up.
//
// The distinction matters for a real reason. Writing the state file IS the
// configuration step: the agent reads that file and (re)configures the engine
// with the interface and every customer account on it. Whether the agent has
// answered yet is a question of readiness, not of whether the config was
// applied. If the pool treated "not answering yet" as a plain open failure it
// would drop the driver, and the reconciler -- which only syncs accounts to the
// drivers the pool still holds -- would never write the accounts into the state
// file. A slow or flapping engine would then come up with no users at all, and
// every client config, correct in every other way, would be rejected by a
// server that has never been told who may connect.
//
// So the pool keeps a driver that reports this: its accounts stay in sync in
// the state file, ready for the moment the engine answers, while its "not up
// yet" status is still shown through ErrorFor.
var ErrEngineStarting = errors.New("engine is starting")

// EngineStarting wraps a report driver's not-yet-ready error so the pool can
// tell "configured, engine not confirmed" from a genuine failure to open. A nil
// error -- the engine answered -- stays nil.
func EngineStarting(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrEngineStarting, err)
}
