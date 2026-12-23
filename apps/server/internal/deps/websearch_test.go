package deps_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/budget"
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/deps"
	"github.com/zakiego/palui/apps/server/internal/models"
	"github.com/zakiego/palui/apps/server/internal/settings"
	tu "github.com/zakiego/palui/apps/server/internal/testutil"
)

type searcher struct {
	models.LanguageModel
	can   bool
	asked *[]string
	id    string
	err   error
}

func (s searcher) CanSearchWeb() bool { return s.can }
func (s searcher) SearchWeb(_ context.Context, q string) (models.WebSearch, error) {
	*s.asked = append(*s.asked, s.id+":"+q)
	n := int64(100)
	return models.WebSearch{Answer: "a", Usage: models.Usage{InputTokens: models.InputTokens{Total: &n}}}, s.err
}

type searchHost struct {
	asked []string
	err   error
}

func (h *searchHost) ConnectorModel(id, model, role string) (models.LanguageModel, bool, error) {
	if role != "fast" {
		return nil, false, errors.New("wrong role " + role)
	}
	if model == "openai" {
		return models.NewScripted(), true, nil
	}
	return searcher{can: strings.HasPrefix(model, "claude"), asked: &h.asked, id: model, err: h.err}, id != "paused", nil
}

func TestWebSearchUsesTheFastRolesClaudeModelAndMetersIt(t *testing.T) {
	d := tu.DB(t)
	now := int64(1_797_950_000_000)
	link := func(c, m string) settings.ModelChainLink { return settings.ModelChainLink{ConnectorID: c, Model: m} }
	roles := func(fast ...settings.ModelChainLink) {
		tu.Must(t, settings.Set(d, "modelRoles", settings.ModelRoles{Default: []settings.ModelChainLink{link("gw", "claude-big")}, Fast: fast, Vision: []settings.ModelChainLink{}}, now))
	}
	h := &searchHost{}
	search := deps.WebSearch(d, h, func() int64 { return now })
	tokens := func() (int64, int64) {
		all, err := budget.TokensToday(d, now)
		tu.Must(t, err)
		agent, err := budget.AgentTokensToday(d, "agt_1", now)
		tu.Must(t, err)
		return all, agent
	}

	roles(link("gw", "openai"), link("gw", "gemini"), link("paused", "claude-off"), link("gw", "claude-small"))
	res, err := search(context.Background(), "agt_1", "q")
	tu.Must(t, err)
	if all, agent := tokens(); res.Answer != "a" || strings.Join(h.asked, ",") != "claude-small:q" || all != 100 || agent != 100 {
		t.Fatal(res, h.asked, all, agent)
	}

	// A failed search still spent its tokens.
	h.err = errors.New("no")
	if _, err := search(context.Background(), "", "q"); err == nil {
		t.Fatal("no error")
	}
	if all, agent := tokens(); all != 200 || agent != 100 {
		t.Fatal(all, agent)
	}

	// Over the daily cap: no call.
	b, err := settings.Get[settings.Budgets](d, "budgets")
	tu.Must(t, err)
	b.DailyTokenCap = 200
	tu.Must(t, settings.Set(d, "budgets", b, now))
	if _, err := search(context.Background(), "", "q"); err == nil || !strings.Contains(err.Error(), "usage limit") || len(h.asked) != 2 {
		t.Fatal(err, h.asked)
	}

	roles(link("gw", "gemini"))
	if _, err := search(context.Background(), "", "q"); !errors.Is(err, connectors.ErrNoSearcher) {
		t.Fatal(err)
	}
}
