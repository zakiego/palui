package chat

import (
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/models"
	"github.com/zakiego/palui/apps/server/internal/settings"
)

// The notice for a turn whose role has no running model names what to do
// about the chain it would have used: turn a paused connector back on, check
// one that won't connect, or pick a model when the chain names no connector
// that exists (a gateway-only install still on the shipped roles).

// ModelOffText is the notice for a chain whose connector is paused.
func ModelOffText(connectorID string) string {
	return "Model lagi off. Nyalakan: `/connectors on " + connectorID + "`"
}

// ModelDownText is the notice for a chain whose connector is on but not
// connected.
func ModelDownText(connectorID, appURL string) string {
	return withLink("Model `"+connectorID+"` lagi gak nyambung. Cek di Connectors", appURL, "/app/connectors")
}

// ModelUnsetText is the notice for a chain that names no connector that
// exists.
func ModelUnsetText(appURL string) string {
	return withLink("Belum ada model yang nyala. Pilih model di Settings > Models", appURL, "/app/settings?tab=models")
}

func withLink(text, appURL, path string) string {
	if appURL == "" {
		return text + "."
	}
	return text + ": " + appURL + path
}

// ModelOffNotice is the notice for a role of an agent (own may be empty)
// that has no running link.
func ModelOffNotice(q db.Q, appURL string, own db.AgentModels, role string) (string, error) {
	roles, err := settings.Get[settings.ModelRoles](q, "modelRoles")
	if err != nil {
		return "", err
	}
	return ChainNotice(q, appURL, models.EffectiveChain(roles, own, role))
}

// ChainNotice is ModelOffNotice for a chain already picked: the first paused
// connector it names, else the first one on but down, else Settings.
func ChainNotice(q db.Q, appURL string, chain []settings.ModelChainLink) (string, error) {
	down := ""
	for _, link := range chain {
		row, found, err := connectors.Get(q, link.ConnectorID)
		if err != nil {
			return "", err
		}
		if !found {
			continue
		}
		if !row.Enabled {
			return ModelOffText(row.ID), nil
		}
		if down == "" {
			down = row.ID
		}
	}
	if down != "" {
		return ModelDownText(down, appURL), nil
	}
	return ModelUnsetText(appURL), nil
}
