package models

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/settings"
)

// Model roles start on the shipped defaults, which name `cliproxy`. An install
// whose only model connector is something else (a Model gateway, or a
// CLIProxyAPI under another id) would have no model at all, so the first
// model connector to turn on takes the roles over, as long as the owner never
// saved them and they name no connector that exists.

// CanAdopt says whether a model connector that just turned on may take the
// roles over: the roles were never saved, and none of the connectors they
// name exists (a paused one is the owner's to turn back on).
func CanAdopt(q db.Q, connectorID string) (bool, error) {
	set, err := settings.IsSet(q, "modelRoles")
	if err != nil || set {
		return false, err
	}
	roles := settings.Defaults().ModelRoles
	seen := map[string]bool{}
	for _, chain := range [][]settings.ModelChainLink{roles.Default, roles.Fast, roles.Vision} {
		for _, link := range chain {
			if link.ConnectorID == connectorID {
				return false, nil
			}
			if seen[link.ConnectorID] {
				continue
			}
			seen[link.ConnectorID] = true
			var one int
			err := q.QueryRow("SELECT 1 FROM connectors WHERE id = ?", link.ConnectorID).Scan(&one)
			if err == nil {
				return false, nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return false, err
			}
		}
	}
	return true, nil
}

// AdoptConnector points every role at connectorID when CanAdopt allows it.
// available is what the connector offers, in its own order. Each role keeps
// its default model when the connector serves it (by id, or under a vendor
// prefix like anthropic/claude-sonnet-4.6); otherwise default takes the first
// model offered, and fast and vision follow default. changed is false when
// nothing was written.
func AdoptConnector(q db.Q, connectorID string, available []string, now int64) (roles settings.ModelRoles, changed bool, err error) {
	if len(available) == 0 {
		return roles, false, nil
	}
	ok, err := CanAdopt(q, connectorID)
	if err != nil || !ok {
		return roles, false, err
	}
	defs := settings.Defaults().ModelRoles
	first := func(chain []settings.ModelChainLink) string {
		if len(chain) == 0 {
			return ""
		}
		return chain[0].Model
	}
	def := matchModel(first(defs.Default), available)
	if def == "" {
		def = available[0]
	}
	pick := func(model string) string {
		if m := matchModel(model, available); m != "" {
			return m
		}
		return def
	}
	link := func(model string) []settings.ModelChainLink {
		return []settings.ModelChainLink{{ConnectorID: connectorID, Model: model}}
	}
	roles = settings.ModelRoles{
		Default: link(def),
		Fast:    link(pick(first(defs.Fast))),
		Vision:  link(pick(first(defs.Vision))),
	}
	if err := settings.Set(q, "modelRoles", roles, now); err != nil {
		return settings.ModelRoles{}, false, err
	}
	return roles, true, nil
}

// matchModel finds model in available: the same id first, then the same
// model under a vendor prefix or with dots for dashes, then a shorter alias
// (claude-haiku-4-5 for claude-haiku-4-5-20251001). "" when none fits.
func matchModel(model string, available []string) string {
	if model == "" {
		return ""
	}
	for _, id := range available {
		if id == model {
			return id
		}
	}
	want := normalizeModel(model)
	for _, id := range available {
		if normalizeModel(id) == want {
			return id
		}
	}
	for _, id := range available {
		if n := normalizeModel(id); n != "" && strings.HasPrefix(want, n+"-") {
			return id
		}
	}
	return ""
}

func normalizeModel(id string) string {
	if i := strings.LastIndex(id, "/"); i >= 0 {
		id = id[i+1:]
	}
	return strings.ReplaceAll(strings.ToLower(id), ".", "-")
}
