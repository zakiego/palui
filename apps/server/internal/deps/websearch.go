package deps

import (
	"context"
	"errors"

	"github.com/zakiego/palui/apps/server/internal/budget"
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/models"
)

// WebSearch is connectors.Services.SearchWeb: one search on the first running
// model of the fast role that can search the web. Its tokens count toward the
// global and the agent's daily totals like a turn's. Once the global cap is
// hit it refuses, so the caller moves on to a free search.
func WebSearch(q db.Q, host models.ModelHost, clock func() int64) func(ctx context.Context, agentID, query string) (models.WebSearch, error) {
	return func(ctx context.Context, agentID, query string) (models.WebSearch, error) {
		chain, err := models.ResolveChain(q, host, "fast")
		if err != nil {
			return models.WebSearch{}, err
		}
		for _, link := range chain {
			s, ok := link.LM.(models.WebSearcher)
			if !ok || !s.CanSearchWeb() {
				continue
			}
			if pause, err := budget.ActivePause(q, clock()); err != nil {
				return models.WebSearch{}, err
			} else if pause != nil {
				return models.WebSearch{}, errors.New("skipped, the usage limit is reached")
			}
			res, err := s.SearchWeb(ctx, query)
			if n := models.UsageTokens(&res.Usage); n > 0 {
				at := clock()
				_ = budget.RecordRunTokens(q, n, at)
				if agentID != "" {
					_ = budget.RecordAgentTokens(q, agentID, n, at)
				}
			}
			return res, err
		}
		return models.WebSearch{}, connectors.ErrNoSearcher
	}
}
