package models_test

import (
	"reflect"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/models"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

func chainOf(id, model string) []settings.ModelChainLink {
	return []settings.ModelChainLink{{ConnectorID: id, Model: model}}
}

func TestAdoptConnector(t *testing.T) {
	t.Run("a gateway keeps the default models under a vendor prefix and dotted versions", func(t *testing.T) {
		d := testutil.DB(t)
		testutil.SeedConnector(t, d, "gateway-openrouter", "model", testutil.SeedOptions{Type: "gateway"}, 1)
		roles, changed, err := models.AdoptConnector(d, "gateway-openrouter", []string{"openai/gpt-5", "anthropic/claude-sonnet-4.6", "anthropic/claude-haiku-4.5"}, 5)
		testutil.Must(t, err)
		if !changed {
			t.Fatal("not adopted")
		}
		want := settings.ModelRoles{
			Default: chainOf("gateway-openrouter", "anthropic/claude-sonnet-4.6"),
			Fast:    chainOf("gateway-openrouter", "anthropic/claude-haiku-4.5"),
			Vision:  chainOf("gateway-openrouter", "anthropic/claude-sonnet-4.6"),
		}
		if !reflect.DeepEqual(roles, want) {
			t.Fatalf("%+v", roles)
		}
		got, err := settings.Get[settings.ModelRoles](d, "modelRoles")
		testutil.Must(t, err)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("stored %+v", got)
		}
	})

	t.Run("a gateway without the default models gets its first model on every role", func(t *testing.T) {
		d := testutil.DB(t)
		roles, changed, err := models.AdoptConnector(d, "gateway-litellm", []string{"gpt-5", "gpt-5-mini"}, 5)
		testutil.Must(t, err)
		if !changed || roles.Default[0].Model != "gpt-5" || roles.Fast[0].Model != "gpt-5" || roles.Vision[0].Model != "gpt-5" {
			t.Fatalf("%v %+v", changed, roles)
		}
	})

	t.Run("a CLIProxyAPI under another id keeps the exact default models", func(t *testing.T) {
		d := testutil.DB(t)
		roles, changed, err := models.AdoptConnector(d, "cliproxy-host", []string{"gemini-2.5-pro", "claude-haiku-4-5-20251001", "claude-sonnet-4-6"}, 5)
		testutil.Must(t, err)
		want := settings.ModelRoles{
			Default: chainOf("cliproxy-host", "claude-sonnet-4-6"),
			Fast:    chainOf("cliproxy-host", "claude-haiku-4-5-20251001"),
			Vision:  chainOf("cliproxy-host", "claude-sonnet-4-6"),
		}
		if !changed || !reflect.DeepEqual(roles, want) {
			t.Fatalf("%v %+v", changed, roles)
		}
	})

	t.Run("a shorter alias counts as the dated default", func(t *testing.T) {
		d := testutil.DB(t)
		roles, _, err := models.AdoptConnector(d, "gateway-a", []string{"claude-sonnet-4-6", "claude-haiku-4-5"}, 5)
		testutil.Must(t, err)
		if roles.Fast[0].Model != "claude-haiku-4-5" {
			t.Fatalf("%+v", roles)
		}
	})

	t.Run("roles the owner saved are never touched", func(t *testing.T) {
		d := testutil.DB(t)
		saved := settings.ModelRoles{Default: chainOf("cliproxy", "claude-sonnet-4-6"), Fast: chainOf("cliproxy", "claude-sonnet-4-6"), Vision: chainOf("cliproxy", "claude-sonnet-4-6")}
		testutil.Must(t, settings.Set(d, "modelRoles", saved, 1))
		_, changed, err := models.AdoptConnector(d, "gateway-a", []string{"gpt-5"}, 5)
		testutil.Must(t, err)
		if changed {
			t.Fatal("overwrote saved roles")
		}
		got, err := settings.Get[settings.ModelRoles](d, "modelRoles")
		testutil.Must(t, err)
		if !reflect.DeepEqual(got, saved) {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("a cliproxy the owner added, even paused, keeps the shipped roles", func(t *testing.T) {
		d := testutil.DB(t)
		testutil.SeedConnector(t, d, "cliproxy", "model", testutil.SeedOptions{Enabled: testutil.Ptr(false)}, 1)
		_, changed, err := models.AdoptConnector(d, "gateway-a", []string{"gpt-5"}, 5)
		testutil.Must(t, err)
		set, err := settings.IsSet(d, "modelRoles")
		testutil.Must(t, err)
		if changed || set {
			t.Fatal("adopted next to an existing cliproxy")
		}
	})

	t.Run("cliproxy itself turning on changes nothing", func(t *testing.T) {
		d := testutil.DB(t)
		_, changed, err := models.AdoptConnector(d, "cliproxy", []string{"claude-sonnet-4-6"}, 5)
		testutil.Must(t, err)
		if changed {
			t.Fatal("cliproxy wrote roles")
		}
	})

	t.Run("an empty model list writes nothing", func(t *testing.T) {
		d := testutil.DB(t)
		_, changed, err := models.AdoptConnector(d, "gateway-a", nil, 5)
		testutil.Must(t, err)
		if changed {
			t.Fatal("adopted with no models")
		}
	})

	t.Run("the first model connector wins; the second finds the roles set", func(t *testing.T) {
		d := testutil.DB(t)
		_, first, err := models.AdoptConnector(d, "gateway-a", []string{"gpt-5"}, 5)
		testutil.Must(t, err)
		_, second, err := models.AdoptConnector(d, "gateway-b", []string{"llama-4"}, 6)
		testutil.Must(t, err)
		if !first || second {
			t.Fatal(first, second)
		}
	})
}
