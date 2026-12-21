package backend

import (
	"context"
	"testing"
)

func TestReportWaitIsOnUnlessAskedOff(t *testing.T) {
	ctx := context.Background()
	if ReportWaitDisabled(ctx) {
		t.Fatal("a plain context turns the wait off")
	}
	if !ReportWaitDisabled(WithNoReportWait(ctx)) {
		t.Fatal("WithNoReportWait did not turn the wait off")
	}
}
