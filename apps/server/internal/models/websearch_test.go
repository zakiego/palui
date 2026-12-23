package models_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/models"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

const usagePart = `"usage":{"input_tokens":6,"cache_creation_input_tokens":100,"cache_read_input_tokens":50,"output_tokens":30}`

func searchServer(t *testing.T, status int, answer string, body *string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" || r.Header.Get("x-api-key") != "k" || r.Header.Get("anthropic-version") == "" {
			t.Errorf("%s %v", r.URL.Path, r.Header)
		}
		b, _ := io.ReadAll(r.Body)
		if body != nil {
			*body = string(b)
		}
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAnthropicSearchWeb(t *testing.T) {
	var body string
	srv := searchServer(t, 200, `{"stop_reason":"end_turn",`+usagePart+`,"content":[
{"type":"text","text":"I'll search for that."},
{"type":"server_tool_use","id":"s1","name":"web_search","input":{"query":"cpns"}},
{"type":"web_search_tool_result","tool_use_id":"s1","content":[
 {"type":"web_search_result","title":"A","url":"https://a.test/1","page_age":"December 21, 2026","encrypted_content":"x"},
 {"type":"web_search_result","title":"B","url":"https://b.test/","page_age":null,"encrypted_content":"y"}]},
{"type":"thinking","thinking":""},
{"type":"text","text":"Extended to 27 December","citations":[{"type":"web_search_result_location","url":"https://a.test/1","title":"A","cited_text":"sampai 27 Desember"}]},
{"type":"text","text":". Was 21 December.","citations":[{"url":"https://a.test/1","cited_text":"semula 21 Desember"},{"url":"https://a.test/1","cited_text":"sampai 27 Desember"}]}]}`, &body)
	m := models.NewAnthropic(models.AnthropicConfig{BaseURL: srv.URL + "/v1", APIKey: "k"}, "claude-haiku-5-5")
	got, err := m.SearchWeb(context.Background(), "cpns")
	testutil.Must(t, err)
	want := []models.WebSearchHit{{Title: "A", URL: "https://a.test/1", Age: "December 21, 2026", Snippet: "sampai 27 Desember\nsemula 21 Desember"}, {Title: "B", URL: "https://b.test/"}}
	if got.Answer != "Extended to 27 December. Was 21 December." || len(got.Results) != 2 || got.Results[0] != want[0] || got.Results[1] != want[1] {
		t.Fatalf("%+v", got)
	}
	// 6 fresh + 100 written + 5 (a tenth of the 50 read) + 30 out.
	if n := models.UsageTokens(&got.Usage); n != 141 {
		t.Fatal(n)
	}
	for _, part := range []string{`"model":"claude-haiku-5-5"`, `"output_config":{"effort":"low"}`, `"tools":[{"type":"web_search_20250305","name":"web_search","max_uses":1}]`, `Query: cpns`} {
		if !strings.Contains(body, part) {
			t.Fatalf("%s not in %s", part, body)
		}
	}

	// Haiku 4.5 refuses effort.
	_, err = models.NewAnthropic(models.AnthropicConfig{BaseURL: srv.URL + "/v1", APIKey: "k"}, "claude-haiku-4-5").SearchWeb(context.Background(), "cpns")
	testutil.Must(t, err)
	if strings.Contains(body, "output_config") {
		t.Fatal(body)
	}
}

func TestAnthropicSearchWebFailures(t *testing.T) {
	for _, c := range []struct {
		status       int
		answer, want string
		tokens       int64
	}{
		{400, `{"type":"error","error":{"type":"invalid_request_error","message":"unknown tool"}}`, "unknown tool", 0},
		{200, `{"stop_reason":"end_turn",` + usagePart + `,"content":[{"type":"web_search_tool_result","content":{"type":"web_search_tool_result_error","error_code":"too_many_requests"}}]}`, "the search tool failed (too_many_requests)", 141},
		{200, `{"stop_reason":"refusal",` + usagePart + `,"content":[{"type":"text","text":"From memory: 27 December."}]}`, "the model didn't search (stop reason refusal)", 141},
		{200, `<html>`, "the answer isn't readable JSON", 0},
	} {
		srv := searchServer(t, c.status, c.answer, nil)
		got, err := models.NewAnthropic(models.AnthropicConfig{BaseURL: srv.URL + "/v1", APIKey: "k"}, "claude-haiku-5-5").SearchWeb(context.Background(), "q")
		if err == nil || err.Error() != c.want || models.UsageTokens(&got.Usage) != c.tokens {
			t.Fatalf("%v, want %s; %+v", err, c.want, got)
		}
	}
}

func TestOnlyClaudeCanSearchWeb(t *testing.T) {
	for id, want := range map[string]bool{"claude-haiku-5-5": true, "anthropic/claude-sonnet-5-6": true, "gemini-3-flash": false} {
		if models.NewAnthropic(models.AnthropicConfig{}, id).CanSearchWeb() != want {
			t.Fatal(id)
		}
	}
}
