package dashboard_test

import (
	"context"
	"testing"

	"github.com/kandev/kandev/internal/office/dashboard"
)

func TestOfficeTaskUpdateRepeatedResumeDispatchesOnce(t *testing.T) {
	deps := newTestDeps(t)
	insertTestTask(t, deps.db, "replay-card", "ws-replay", "Check build", "done", 2)
	rec := &recordingReactivity{}
	deps.svc.SetReactivityApplier(rec)
	req := dashboard.TaskStatusUpdateRequest{RunID: "run", ActorAgentID: "worker", TaskID: "replay-card", NewStatus: "todo", Comment: "Recheck build", ReopenIntent: true, ResumeIntent: true}
	update := func() {
		t.Helper()
		if err := deps.svc.UpdateTaskStatus(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	}
	update()
	update()
	if len(rec.calls) != 1 || rec.calls[0].Comment == nil || !rec.calls[0].ResumeIntent {
		t.Fatalf("resume delivery: %+v", rec.calls)
	}
	req.RequestID = "second-pass"
	update()
	update()
	if len(rec.calls) != 2 || rec.calls[1].Comment.ID == rec.calls[0].Comment.ID {
		t.Fatalf("distinct follow-up: %+v", rec.calls)
	}
}
