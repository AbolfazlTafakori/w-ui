package backend

import "context"

// noReportWaitKey marks a context whose caller is not waiting for an answer.
type noReportWaitKey struct{}

// WithNoReportWait says that nobody is waiting on this open.
//
// Some drivers hand the tunnel to an agent and, once the state is written, wait
// a few seconds for the agent's first report so an operator who just pressed a
// button sees whether the engine came up. The reconciler's retry of an
// interface that failed to open is not an operator: it comes round every tick,
// and a wait spent on each broken interface each time is how one engine that
// never reports stalls the whole pass. A driver that waits checks
// ReportWaitDisabled and skips the wait -- the state is still written, since
// that is what starts the agent; only the looking-on is dropped.
//
// A context value rather than a parameter because Open is one signature shared
// by every driver, and most of them have nothing to wait for.
func WithNoReportWait(ctx context.Context) context.Context {
	return context.WithValue(ctx, noReportWaitKey{}, true)
}

// ReportWaitDisabled reports whether the open should not wait for the agent's
// report: see WithNoReportWait.
func ReportWaitDisabled(ctx context.Context) bool {
	off, _ := ctx.Value(noReportWaitKey{}).(bool)
	return off
}
