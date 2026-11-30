package rpcsetup_test

import (
	"encoding/json"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

type checklistOut struct {
	Model   bool `json:"model"`
	Channel bool `json:"channel"`
	Hi      bool `json:"hi"`
}

func homeChecklist(t *testing.T, get func(token, name, input string) (int, string), token string) checklistOut {
	t.Helper()
	status, body := get(token, "getHome", "")
	if status != 200 {
		t.Fatalf("getHome: %d %s", status, body)
	}
	var out struct{ Checklist checklistOut }
	testutil.Must(t, json.Unmarshal([]byte(body), &out))
	return out.Checklist
}

// addRun writes a run; model nil is a run no model answered.
func addRun(t *testing.T, q db.Q, id, trigger, status string, model any) {
	t.Helper()
	_, err := q.Exec("INSERT INTO runs (id, trigger, status, model, started_at) VALUES (?, ?, ?, ?, 1)", id, trigger, status, model)
	testutil.Must(t, err)
}

// A model connector that is on may point at a dead port, and a sent message
// may never get an answer, so neither counts on its own. The web chat is a
// channel you can finish the list with.
func TestFirstRunChecklistWaitsForAnAnswer(t *testing.T) {
	d := testutil.DB(t)
	testutil.SeedConnector(t, d, "web", "channel", testutil.SeedOptions{}, 1)
	testutil.SeedConnector(t, d, "cliproxy", "model", testutil.SeedOptions{}, 1)
	e, token := env(t, d, t.TempDir(), nil, 0, "")

	got := homeChecklist(t, e.Get, token)
	if got.Model || got.Hi || !got.Channel {
		t.Fatalf("on a new install with the web chat: %+v, want only channel", got)
	}

	// The web chat's first send used to tick "Say hi" before any answer.
	testutil.Must(t, settings.Set(d, "firstRun", settings.FirstRun{SaidHi: true}, 1))
	if got = homeChecklist(t, e.Get, token); got.Hi {
		t.Fatalf("after a send with no reply: %+v, want hi not done", got)
	}

	addRun(t, d, "run_job", "job", "ok", "claude-sonnet-4-6")
	addRun(t, d, "run_failed", "message", "error", "claude-sonnet-4-6")
	addRun(t, d, "run_no_model", "message", "ok", nil)
	got = homeChecklist(t, e.Get, token)
	if !got.Model || got.Hi {
		t.Fatalf("after a job turn and a failed reply: %+v, want model done and hi not", got)
	}

	addRun(t, d, "run_reply", "message", "ok", "claude-sonnet-4-6")
	if got = homeChecklist(t, e.Get, token); !got.Hi {
		t.Fatalf("after a reply: %+v, want hi done", got)
	}
}

func TestFirstRunChecklistCountsAPassedModelTest(t *testing.T) {
	rt := fakeRuntime(t, []FakeConnector{
		{ID: "cliproxy", Enabled: true, Test: connectors.TestResult{OK: true, Detail: "3 models available"}},
		{ID: "notes", Enabled: true, Test: connectors.TestResult{OK: true}},
	})
	d := testutil.DB(t)
	testutil.SeedConnector(t, d, "cliproxy", "model", testutil.SeedOptions{}, 1)
	testutil.SeedConnector(t, d, "notes", "tools", testutil.SeedOptions{}, 1)
	e, token := env(t, d, t.TempDir(), rt, 0, "")

	if status, body := e.Post(token, "testConnectorFn", `{"id":"notes"}`); status != 200 {
		t.Fatalf("test notes: %d %s", status, body)
	}
	if got := homeChecklist(t, e.Get, token); got.Model {
		t.Fatalf("a tools connector's test counted as the model: %+v", got)
	}
	if status, body := e.Post(token, "testConnectorFn", `{"id":"cliproxy"}`); status != 200 {
		t.Fatalf("test cliproxy: %d %s", status, body)
	}
	if got := homeChecklist(t, e.Get, token); !got.Model {
		t.Fatalf("after a passed model test: %+v, want model done", got)
	}
}
