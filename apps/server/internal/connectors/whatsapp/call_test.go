package whatsapp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/connectors/whatsapp"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

func callOwner(t *testing.T, r *connectors.RunningConnector, text string) map[string]any {
	t.Helper()
	set, err := r.Tools(context.Background(), connectors.TurnInfo{})
	testutil.Must(t, err)
	tool, ok := set.Get("call_owner")
	if !ok {
		t.Fatal("no call_owner tool")
	}
	raw, _ := json.Marshal(map[string]any{"text": text})
	out, err := tool.Tool.Execute(context.Background(), raw, connectors.ToolCallInfo{})
	testutil.Must(t, err)
	var m map[string]any
	_ = json.Unmarshal([]byte(jsonx.Stringify(out)), &m)
	return m
}

func TestCallOwnerTool(t *testing.T) {
	_, r := openRunning(t, opts{})
	set, err := r.Tools(context.Background(), connectors.TurnInfo{})
	testutil.Must(t, err)
	tool, ok := set.Get("call_owner")
	if !ok {
		t.Fatal("no call_owner tool")
	}
	if tool.Class != "write" || tool.GuestSafe {
		t.Fatalf("class %q guestSafe %v", tool.Class, tool.GuestSafe)
	}
	if v := tool.Tool.Validate(json.RawMessage(`{"text":""}`)); v == nil {
		t.Fatal("empty text should not validate")
	}
}

// Only turns the owner stands behind get call_owner: a group turn that guests
// or members started can't make the agent ring the owner.
func TestCallOwnerOnlyInTurnsTheOwnerAsked(t *testing.T) {
	_, r := openRunning(t, opts{})
	owner := "telpon aku"
	for _, tc := range []struct {
		name string
		turn connectors.TurnInfo
		want bool
	}{
		{"owner chat", connectors.TurnInfo{Mode: "owner", Origin: "message"}, true},
		{"owner in a group", connectors.TurnInfo{Mode: "outside", Origin: "message", OwnerText: &owner}, true},
		{"job in a group", connectors.TurnInfo{Mode: "members", Origin: "schedule"}, true},
		{"guest in a group", connectors.TurnInfo{Mode: "outside", Origin: "message"}, false},
		{"member in a group", connectors.TurnInfo{Mode: "members", Origin: "message"}, false},
	} {
		set, err := r.Tools(context.Background(), tc.turn)
		testutil.Must(t, err)
		if _, ok := set.Get("call_owner"); ok != tc.want {
			t.Fatalf("%s: call_owner offered %v, want %v", tc.name, ok, tc.want)
		}
	}
}

// The fake socket can't place calls, so the tool refuses in plain words and
// never asks for speech.
func TestCallOwnerNeedsACallingSocket(t *testing.T) {
	e, r := openRunning(t, opts{})
	spoke := false
	e.ctx.Services.Speak = func(context.Context, string) ([]float32, error) {
		spoke = true
		return []float32{0}, nil
	}
	m := callOwner(t, r, "Halo")
	if m["ok"] != false || spoke {
		t.Fatalf("got %v (spoke %v)", m, spoke)
	}
}

func TestCallOwnerNotConnected(t *testing.T) {
	e := setup(t, opts{registered: testutil.Ptr(true)})
	r := e.mustStart(t) // socket created, never opened
	m := callOwner(t, r, "Halo")
	if m["ok"] != false {
		t.Fatalf("got %v", m)
	}
}

func TestReadOnlyHasNoTools(t *testing.T) {
	e := setup(t, opts{mod: func(o *whatsapp.Options) { o.ReadOnly = true }})
	r := e.mustStart(t)
	if r.Tools != nil {
		t.Fatal("a read-only link must not offer tools")
	}
}

// call_owner is also a connector action (dashboard RPC and MCP
// run_connector_action). It checks its input, then refuses the same way the
// tool does when the socket can't place calls.
func TestCallOwnerAction(t *testing.T) {
	_, r := openRunning(t, opts{})
	for _, tc := range []struct {
		name  string
		input *jsonx.Object
	}{
		{"no input", nil},
		{"empty text", cfg("text", "  ")},
		{"too long", cfg("text", strings.Repeat("a", whatsapp.MaxCallText+1))},
		{"socket can't call", cfg("text", "Halo")},
	} {
		out, err := r.Action(context.Background(), "call_owner", tc.input)
		testutil.Must(t, err)
		if ok, _ := out.Get("ok"); ok != false {
			t.Fatalf("%s: got %s", tc.name, jsonx.Stringify(out))
		}
	}
}
