package connectors_test

import (
	"context"
	"testing"
	"time"

	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/connectors/conntest"
	"github.com/zakiego/palui/apps/server/internal/events"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/models"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

// gatewayFake is a model connector whose listModels action offers list.
func gatewayFake(list ...string) *fake {
	rt := conntest.ModelRuntime("gateway", func() models.LanguageModel { return models.NewScripted() }, func(h *connectors.RunningConnector) {
		h.Action = func(_ context.Context, name string, _ *jsonx.Object) (*jsonx.Object, error) {
			items := make([]any, len(list))
			for i, m := range list {
				items[i] = m
			}
			o := jsonx.NewMap[any]()
			o.Set("models", items)
			return o, nil
		}
	})
	return &fake{runtime: rt, manifest: rt.Manifest}
}

// online starts the supervisor and waits for OnOnline, which runs after role
// adoption. It returns the roles OnOnline saw.
func online(t *testing.T, registry map[string]*fake, seedRows func(h *harness)) (*harness, settings.ModelRoles) {
	t.Helper()
	seen := make(chan settings.ModelRoles, 4)
	var h *harness
	h = setup(t, registry, func(o *connectors.SupervisorOptions) {
		o.OnOnline = func(string) {
			roles, err := settings.Get[settings.ModelRoles](h.db, "modelRoles")
			testutil.Must(t, err)
			seen <- roles
		}
	})
	seedRows(h)
	h.sup.Reconcile()
	select {
	case roles := <-seen:
		return h, roles
	case <-time.After(5 * time.Second):
		t.Fatal("OnOnline never ran")
	}
	return h, settings.ModelRoles{}
}

func TestSupervisorModelRoleAdoption(t *testing.T) {
	t.Run("a gateway-only install points the roles at the gateway before turns retry", func(t *testing.T) {
		reg := map[string]*fake{"gateway": gatewayFake("openai/gpt-5", "anthropic/claude-sonnet-4.6", "anthropic/claude-haiku-4.5")}
		h, roles := online(t, reg, func(h *harness) {
			seed(t, h.db, "gateway-openrouter", "model", testutil.SeedOptions{Type: "gateway"})
		})
		if len(roles.Default) != 1 || roles.Default[0].ConnectorID != "gateway-openrouter" || roles.Default[0].Model != "anthropic/claude-sonnet-4.6" {
			t.Fatalf("default %+v", roles.Default)
		}
		if roles.Fast[0].Model != "anthropic/claude-haiku-4.5" || roles.Vision[0].Model != "anthropic/claude-sonnet-4.6" {
			t.Fatalf("%+v", roles)
		}
		list, err := events.List(h.db, events.ListOptions{})
		testutil.Must(t, err)
		found := false
		for _, e := range list {
			if e.Kind == "model_roles" {
				found = true
				if e.Message != "Model roles now use gateway-openrouter: default anthropic/claude-sonnet-4.6, fast anthropic/claude-haiku-4.5, vision anthropic/claude-sonnet-4.6. Change them in Settings > Models." {
					t.Fatal(e.Message)
				}
			}
		}
		if !found {
			t.Fatal("no model_roles event")
		}
		chain, err := models.ResolveChain(h.db, h.sup, "default")
		testutil.Must(t, err)
		if len(chain) != 1 || chain[0].ConnectorID != "gateway-openrouter" {
			t.Fatalf("chain %+v", chain)
		}
	})

	t.Run("roles the owner saved stay as they are", func(t *testing.T) {
		saved := settings.ModelRoles{Default: []settings.ModelChainLink{{ConnectorID: "cliproxy", Model: "x"}}}
		_, roles := online(t, map[string]*fake{"gateway": gatewayFake("gpt-5")}, func(h *harness) {
			testutil.Must(t, settings.Set(h.db, "modelRoles", saved, 1))
			seed(t, h.db, "gateway-a", "model", testutil.SeedOptions{Type: "gateway"})
		})
		if len(roles.Default) != 1 || roles.Default[0].ConnectorID != "cliproxy" || roles.Default[0].Model != "x" {
			t.Fatalf("%+v", roles)
		}
	})

	t.Run("a paused cliproxy keeps the shipped roles", func(t *testing.T) {
		reg := map[string]*fake{"gateway": gatewayFake("gpt-5"), "cliproxy": fakeRuntime("cliproxy", "model", behavior{})}
		h, roles := online(t, reg, func(h *harness) {
			seed(t, h.db, "cliproxy", "model", testutil.SeedOptions{Enabled: testutil.Ptr(false)})
			seed(t, h.db, "gateway-a", "model", testutil.SeedOptions{Type: "gateway"})
		})
		if roles.Default[0].ConnectorID != "cliproxy" {
			t.Fatalf("%+v", roles)
		}
		set, err := settings.IsSet(h.db, "modelRoles")
		testutil.Must(t, err)
		if set {
			t.Fatal("wrote roles")
		}
	})
}
