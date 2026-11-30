package chat_test

import (
	"testing"

	"github.com/zakiego/palui/apps/server/internal/chat"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

func TestModelOffNotice(t *testing.T) {
	const app = "https://palui.example.com"
	notice := func(t *testing.T, q db.Q, appURL string) string {
		t.Helper()
		text, err := chat.ModelOffNotice(q, appURL, db.AgentModels{}, "default")
		testutil.Must(t, err)
		return text
	}

	t.Run("a gateway-only install on the shipped roles is pointed at Settings, not at cliproxy", func(t *testing.T) {
		d := testutil.DB(t)
		testutil.SeedConnector(t, d, "gateway-openrouter", "model", testutil.SeedOptions{Type: "gateway", Status: "error"}, 1)
		eq(t, notice(t, d, app), "Belum ada model yang nyala. Pilih model di Settings > Models: https://palui.example.com/app/settings?tab=models")
		eq(t, notice(t, d, ""), "Belum ada model yang nyala. Pilih model di Settings > Models.")
	})

	t.Run("names the paused connector the chain uses", func(t *testing.T) {
		d := testutil.DB(t)
		testutil.SeedConnector(t, d, "gateway-litellm", "model", testutil.SeedOptions{Type: "gateway", Enabled: testutil.Ptr(false)}, 1)
		testutil.Must(t, settings.Set(d, "modelRoles", settings.ModelRoles{Default: []settings.ModelChainLink{{ConnectorID: "gone", Model: "m"}, {ConnectorID: "gateway-litellm", Model: "m"}}}, 1))
		eq(t, notice(t, d, app), "Model lagi off. Nyalakan: `/connectors on gateway-litellm`")
	})

	t.Run("a paused link wins over one that is on but down", func(t *testing.T) {
		d := testutil.DB(t)
		testutil.SeedConnector(t, d, "cliproxy", "model", testutil.SeedOptions{Status: "error"}, 1)
		testutil.SeedConnector(t, d, "gateway-a", "model", testutil.SeedOptions{Type: "gateway", Enabled: testutil.Ptr(false)}, 1)
		testutil.Must(t, settings.Set(d, "modelRoles", settings.ModelRoles{Default: []settings.ModelChainLink{{ConnectorID: "cliproxy", Model: "m"}, {ConnectorID: "gateway-a", Model: "m"}}}, 1))
		eq(t, notice(t, d, app), "Model lagi off. Nyalakan: `/connectors on gateway-a`")
	})

	t.Run("a connector that is on but won't connect points to Connectors", func(t *testing.T) {
		d := testutil.DB(t)
		testutil.SeedConnector(t, d, "cliproxy", "model", testutil.SeedOptions{Status: "error"}, 1)
		eq(t, notice(t, d, app), "Model `cliproxy` lagi gak nyambung. Cek di Connectors: https://palui.example.com/app/connectors")
	})

	t.Run("an agent's own chain decides", func(t *testing.T) {
		d := testutil.DB(t)
		testutil.SeedConnector(t, d, "gateway-b", "model", testutil.SeedOptions{Type: "gateway", Enabled: testutil.Ptr(false)}, 1)
		own := db.AgentModels{Default: []settings.ModelChainLink{{ConnectorID: "gateway-b", Model: "m"}}}
		text, err := chat.ModelOffNotice(d, app, own, "default")
		testutil.Must(t, err)
		eq(t, text, "Model lagi off. Nyalakan: `/connectors on gateway-b`")
	})
}
