package chat_test

import (
	"encoding/json"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/models"
)

// promptParts flattens a prompt into one JSON string per message part, in
// order, without providerOptions (where the cache breakpoints live, which
// aren't part of what the cache compares). It also returns the index of the
// last user part with a 1h breakpoint (the newest user message's).
func promptParts(t *testing.T, msgs []models.Message) ([]string, int) {
	t.Helper()
	b, err := json.Marshal(msgs)
	if err != nil {
		t.Fatal(err)
	}
	var raw []map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	var out []string
	marked := -1
	for _, m := range raw {
		var parts []map[string]json.RawMessage
		if json.Unmarshal(m["content"], &parts) != nil {
			out = append(out, string(m["role"])+string(m["content"]))
			continue
		}
		for _, p := range parts {
			if po, ok := p["providerOptions"]; ok {
				var opts struct {
					Anthropic struct {
						CacheControl struct {
							TTL string `json:"ttl"`
						} `json:"cacheControl"`
					} `json:"anthropic"`
				}
				_ = json.Unmarshal(po, &opts)
				if opts.Anthropic.CacheControl.TTL == "1h" && string(m["role"]) == `"user"` {
					marked = len(out)
				}
				delete(p, "providerOptions")
			}
			pb, _ := json.Marshal(p)
			out = append(out, string(m["role"])+string(pb))
		}
	}
	return out, marked
}

func TestGroupTurnsReuseTheCachedHistory(t *testing.T) {
	// In a mention-mode group only the batch was labeled "to you", so the row
	// under the cache mark changed on the next turn and no group turn ever
	// read its history back from the cache (INFO PANJARATAN, 2026-11-30).
	h := setUpGroup(t, models.Say("halo Budi"), models.Say("sama-sama"))
	h.m.WithProvider("anthropic.messages")
	h.guest("ngobrol biasa", notAddressed)
	h.guest("@bot halo", addressed)
	h.Engine.Idle()
	h.guest("wkwk", notAddressed, anotherGuest)
	h.guest("@bot makasih", addressed)
	h.Engine.Idle()

	seen := h.m.PromptsSeen()
	first, mark := promptParts(t, seen[len(seen)-2])
	second, _ := promptParts(t, seen[len(seen)-1])
	if mark < 0 {
		t.Fatal("the first turn set no cache mark")
	}
	contains(t, first[mark], "[Budi, to you]: @bot halo")
	if len(second) <= mark {
		t.Fatalf("second prompt is shorter than the cached prefix: %d <= %d", len(second), mark)
	}
	for i := 0; i <= mark; i++ {
		if first[i] != second[i] {
			t.Fatalf("part %d changed between turns, so the cache misses:\n first  %s\n second %s", i, first[i], second[i])
		}
	}
	contains(t, prompt(h.m, -1), "[Budi, to you]: @bot makasih")
	contains(t, prompt(h.m, -1), "[Sari]: wkwk")
	contains(t, prompt(h.m, -1), "the ones before your last reply were already answered")
}
