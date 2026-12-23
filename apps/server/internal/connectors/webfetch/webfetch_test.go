package webfetch_test

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/connectors/conntest"
	"github.com/zakiego/palui/apps/server/internal/connectors/webfetch"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/models"
	"github.com/zakiego/palui/apps/server/internal/safenet"
	"github.com/zakiego/palui/apps/server/internal/strx"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

func response(body, contentType string, status int, truncated bool) *safenet.Response {
	if status == 0 {
		status = 200
	}
	return &safenet.Response{URL: "https://example.com/post", Status: status, OK: status < 300, ContentType: contentType, Charset: "utf-8", Bytes: []byte(body), Truncated: truncated}
}

func fake(r *safenet.Response, err error) webfetch.Fetcher {
	return func(context.Context, string, safenet.Options) (*safenet.Response, error) { return r, err }
}

var article = `<!doctype html><html><head><title>Kopi Banjar | Blog</title><script>var x = 1</script></head>
<body><nav>Home About Contact</nav>
<article><h1>Kopi Banjar</h1>
<p>` + strings.Repeat("Kopi dari Kalimantan Selatan punya rasa yang khas dan aromanya kuat sekali. ", 8) + `</p>
<p>` + strings.Repeat("Banyak warung di Banjarmasin menyajikannya dengan susu kental manis. ", 8) + `</p>
</article><footer>Copyright</footer></body></html>`

func TestExtractReadableKeepsTheArticleTextAndTitle(t *testing.T) {
	title, text := webfetch.ExtractReadable(article)
	if !strings.Contains(title, "Kopi Banjar") || !strings.Contains(text, "Kalimantan Selatan") || !strings.Contains(text, "susu kental manis") || strings.Contains(text, "var x") {
		t.Fatal(title, text)
	}
}

func TestExtractReadableFallsBackToBodyTextForTinyPages(t *testing.T) {
	title, text := webfetch.ExtractReadable("<html><head><title>Hi</title><style>p{}</style></head><body><p>Just a line</p></body></html>")
	if title != "Hi" || text != "Just a line" {
		t.Fatal(title, text)
	}
}

func TestFetchPageReturnsTitleAndReadableTextForHTML(t *testing.T) {
	out := conntest.Of(webfetch.FetchPage(context.Background(), "https://example.com/post", fake(response(article, "text/html", 0, false), nil)))
	if !out.B("ok") || out.S("url") != "https://example.com/post" || out.S("contentType") != "text/html" || out.B("truncated") || !strings.Contains(out.S("text"), "Kalimantan Selatan") {
		t.Fatal(out)
	}
}

func TestFetchPagePassesJSONAndPlainTextThrough(t *testing.T) {
	j := conntest.Of(webfetch.FetchPage(context.Background(), "https://api.example.com/x", fake(response(`{"a":1,"b":[1,2]}`, "application/json", 0, false), nil)))
	if !j.B("ok") || j.S("text") != "{\n  \"a\": 1,\n  \"b\": [\n    1,\n    2\n  ]\n}" {
		t.Fatal(j)
	}
	txt := conntest.Of(webfetch.FetchPage(context.Background(), "https://example.com/robots.txt", fake(response("  User-agent: *\n", "text/plain", 0, false), nil)))
	if !txt.B("ok") || txt.S("title") != "" || txt.S("text") != "User-agent: *" {
		t.Fatal(txt)
	}
}

func TestFetchPageTruncatesLongTextToAbout12kCharacters(t *testing.T) {
	out := conntest.Of(webfetch.FetchPage(context.Background(), "https://example.com/big", fake(response(strings.Repeat("a", 50_000), "text/plain", 0, false), nil)))
	if !out.B("truncated") || strx.Len16(out.S("text")) > webfetch.MaxTextChars+20 {
		t.Fatal(len(out.S("text")))
	}
}

func TestFetchPageReportsGuardRefusalsAndHTTPErrorsAsResultsNotThrows(t *testing.T) {
	blocked := conntest.Of(webfetch.FetchPage(context.Background(), "http://169.254.169.254/", fake(nil, &safenet.Error{Code: "blocked_address", Message: "Address 169.254.169.254 is link-local"})))
	if blocked.B("ok") || !regexp.MustCompile(`SSRF guard`).MatchString(blocked.S("error")) {
		t.Fatal(blocked)
	}
	notFound := conntest.Of(webfetch.FetchPage(context.Background(), "https://example.com/404", fake(response("nope", "text/html", 404, false), nil)))
	if notFound.String() != `{"ok":false,"url":"https://example.com/post","error":"The server answered 404"}` {
		t.Fatal(notFound)
	}
}

func TestFetchPageUsesTheRealGuardByDefaultLoopbackIsRefusedWithoutARequest(t *testing.T) {
	out := conntest.Of(webfetch.FetchPage(context.Background(), "http://127.0.0.1:4891/control", nil))
	if out.B("ok") || !strings.Contains(out.S("error"), "SSRF guard") {
		t.Fatal(out)
	}
}

func TestRuntimeExposesFetchPageAsAnUntrustedReadTool(t *testing.T) {
	c := conntest.Ctx(t, nil, "webfetch", nil, nil)
	running, err := webfetch.Runtime.Start(c)
	testutil.Must(t, err)
	set, err := running.Tools(context.Background(), connectors.TurnInfo{RunID: "r", ChatID: "c", Channel: "web", Trigger: "message", TZ: "Asia/Makassar"})
	testutil.Must(t, err)
	if strings.Join(set.Keys(), ",") != "fetch_page,search_web" {
		t.Fatal(set.Keys())
	}
	for _, name := range set.Keys() {
		// Both stay guest-safe: a group agent's guests get these and nothing else.
		pt, _ := set.Get(name)
		if pt.Class != "read" || !pt.Untrusted || !pt.GuestSafe || pt.Data != connectors.DataNone {
			t.Fatalf("%s: %+v", name, pt)
		}
	}
	res, err := webfetch.Runtime.Test(c)
	testutil.Must(t, err)
	if !res.OK {
		t.Fatal(res)
	}
}

const ddgPage = `<!doctype html><html><body><div id="links">
<div class="result results_links result--ad"><h2><a class="result__a" href="https://ads.example.com/buy">Beli sawit murah</a></h2><a class="result__snippet">Iklan</a></div>
<div class="result results_links results_links_deep web-result"><h2 class="result__title"><a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.go.id%2Fid%2Fstatistics%2Dtable%2F2%2Fproduksi.html&amp;rut=abc">Produksi Tanaman <b>Perkebunan</b> menurut Kecamatan</a></h2>
<a class="result__snippet" href="//duckduckgo.com/l/?uddg=x">Produksi tanaman perkebunan  menurut kecamatan dan jenis tanaman.</a></div>
<div class="result results_links web-result"><h2><a class="result__a" href="https://example.org/direct">Direct link</a></h2></div>
<div class="result results_links web-result"><h2><a class="result__a" href="javascript:alert(1)">Bad scheme</a></h2></div>
</div></body></html>`

func TestParseSearchResultsSkipsAdsAndUnwrapsRedirects(t *testing.T) {
	got := webfetch.ParseSearchResults(ddgPage)
	want := []webfetch.SearchResult{
		{Title: "Produksi Tanaman Perkebunan menurut Kecamatan", URL: "https://example.go.id/id/statistics-table/2/produksi.html", Snippet: "Produksi tanaman perkebunan menurut kecamatan dan jenis tanaman."},
		{Title: "Direct link", URL: "https://example.org/direct"},
	}
	if len(got) != len(want) {
		t.Fatalf("%+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%d: %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestSearchWebQueriesDuckDuckGoAndReturnsResults(t *testing.T) {
	var asked string
	fetcher := func(_ context.Context, u string, opts safenet.Options) (*safenet.Response, error) {
		asked = u
		return response(ddgPage, "text/html", 0, false), nil
	}
	out := conntest.Of(webfetch.SearchWeb(context.Background(), "produksi sawit tanah laut", nil, fetcher))
	if asked != "https://html.duckduckgo.com/html/?q=produksi+sawit+tanah+laut" {
		t.Fatal(asked)
	}
	if !out.B("ok") || out.S("provider") != "DuckDuckGo" || out.S("query") != "produksi sawit tanah laut" || !strings.Contains(out.String(), `"url":"https://example.go.id/id/statistics-table/2/produksi.html"`) || strings.Contains(out.String(), "ads.example.com") {
		t.Fatal(out)
	}
}

const parallelPage = `{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{}"}],"isError":false,"structuredContent":{"results":[
{"url":"https://example.go.id/cpns","title":"CPNS diperpanjang","publish_date":"2026-12-21","excerpts":["Sampai 27 Desember.","Lihat  jadwal."]},
{"url":"javascript:alert(1)","title":"Bad scheme","excerpts":[]},
{"url":"https://example.org/untitled","title":null,"excerpts":["LONG"]}]}}}`

type step func() (*safenet.Response, error)

func answers(body, contentType string, status int) step {
	return func() (*safenet.Response, error) { return response(body, contentType, status, false), nil }
}

func fails(code, message string) step {
	return func() (*safenet.Response, error) { return nil, &safenet.Error{Code: code, Message: message} }
}

// backends answers by provider and records the order they were asked in.
func backends(t *testing.T, asked *[]string, ddg, parallel step) webfetch.Fetcher {
	return func(_ context.Context, u string, opts safenet.Options) (*safenet.Response, error) {
		if u != webfetch.FallbackEndpoint {
			*asked = append(*asked, "ddg")
			return ddg()
		}
		*asked = append(*asked, "parallel")
		if opts.Method != "POST" || opts.Body == nil || *opts.Body != `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"web_search","arguments":{"objective":"q \"x\"","search_queries":["q \"x\""]}}}` {
			t.Fatalf("%+v", opts)
		}
		return parallel()
	}
}

const challenge = `<html><body><form id="challenge-form"></form></body></html>`

func TestSearchWebFallsBackWhenDuckDuckGoFails(t *testing.T) {
	long := strings.Replace(parallelPage, "LONG", strings.Repeat("a", 2000), 1)
	for name, ddg := range map[string]step{
		"cut connection": fails(safenet.CodeNetwork, "EOF"),
		"hung":           fails(safenet.CodeTimeout, "Timed out after 4000 ms"),
		"no DNS":         fails(safenet.CodeDNS, "no such host"),
		"captcha":        answers(challenge, "text/html", 202),
		"5xx":            answers("busy", "text/html", 503),
	} {
		var asked []string
		out := conntest.Of(webfetch.SearchWeb(context.Background(), `q "x"`, nil, backends(t, &asked, ddg, answers(long, "application/json", 200))))
		want := `{"ok":true,"query":"q \"x\"","provider":"Parallel","results":[{"title":"CPNS diperpanjang","url":"https://example.go.id/cpns","snippet":"Sampai 27 Desember.\nLihat jadwal."},{"title":"https://example.org/untitled","url":"https://example.org/untitled","snippet":"` + strings.Repeat("a", webfetch.MaxSnippetChars) + `…"}]}`
		if out.String() != want || strings.Join(asked, ",") != "ddg,parallel" {
			t.Fatalf("%s: %v %s", name, asked, out)
		}
	}
}

func TestSearchWebKeepsAnEmptyDuckDuckGoAnswer(t *testing.T) {
	var asked []string
	out := conntest.Of(webfetch.SearchWeb(context.Background(), "zzqx", nil, backends(t, &asked, answers(`<html><body><div class="no-results">No results.</div></body></html>`, "text/html", 200), nil)))
	if out.String() != `{"ok":true,"query":"zzqx","provider":"DuckDuckGo","results":[]}` || len(asked) != 1 {
		t.Fatal(asked, out)
	}
}

func TestSearchWebNamesEveryProviderAndCauseWhenAllFail(t *testing.T) {
	for _, c := range []struct {
		ddg, parallel step
		want          string
	}{
		{fails(safenet.CodeNetwork, "The connection to html.duckduckgo.com was closed before the full answer arrived (EOF)"), answers("{}", "application/json", 429),
			"DuckDuckGo: The connection to html.duckduckgo.com was closed before the full answer arrived (EOF). Parallel: HTTP 429, too many searches right now."},
		{answers(challenge, "text/html", 202), fails(safenet.CodeTimeout, "x"),
			"DuckDuckGo: HTTP 202, but a page without results (probably a captcha). Parallel: no answer in time."},
		{answers("busy", "text/html", 503), answers(`{"error":{"code":-32000,"message":"quota used up"}}`, "application/json", 200),
			"DuckDuckGo: HTTP 503. Parallel: refused: quota used up."},
		{answers("busy", "text/html", 503), answers(`{"result":{"isError":true,"content":[{"text":"bad input"}]}}`, "application/json", 200),
			"Parallel: refused: bad input."},
		{answers("busy", "text/html", 503), answers("<html>", "text/html", 200), "Parallel: HTTP 200, but the answer isn't readable JSON."},
		{answers("busy", "text/html", 503), answers(`{"result":{}}`, "application/json", 200), "Parallel: HTTP 200, but an answer without results."},
	} {
		var asked []string
		out := conntest.Of(webfetch.SearchWeb(context.Background(), `q "x"`, nil, backends(t, &asked, c.ddg, c.parallel)))
		if out.B("ok") || !strings.HasPrefix(out.S("error"), "Web search failed") || !strings.Contains(out.S("error"), c.want) {
			t.Fatalf("%s, want %s", out, c.want)
		}
	}
}

func TestSearchWebDoesNotFallBackOnACancelledTurn(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var asked []string
	out := conntest.Of(webfetch.SearchWeb(ctx, "q", nil, backends(t, &asked, fails(safenet.CodeAborted, "Request was aborted"), nil)))
	if out.B("ok") || len(asked) != 1 {
		t.Fatal(asked, out)
	}
	asked = nil
	out = conntest.Of(webfetch.SearchWeb(ctx, "q", func(ctx context.Context, _ string) (models.WebSearch, error) { return models.WebSearch{}, ctx.Err() }, backends(t, &asked, nil, nil)))
	if out.B("ok") || len(asked) != 0 {
		t.Fatal(asked, out)
	}
}

func TestSearchWebAsksClaudeFirst(t *testing.T) {
	var hits []models.WebSearchHit
	for i := 0; i < 9; i++ {
		hits = append(hits, models.WebSearchHit{Title: "Page", URL: "https://example.com/" + strconv.Itoa(i)})
	}
	hits = append(hits, models.WebSearchHit{Title: "Bad", URL: "javascript:alert(1)"}, models.WebSearchHit{Title: "CPNS", URL: "https://example.go.id/cpns", Age: "December 21, 2026", Snippet: "Sampai 27 Desember."})
	claude := func(ctx context.Context, query string) (models.WebSearch, error) {
		if _, ok := ctx.Deadline(); !ok || query != "cpns" {
			t.Fatal("no deadline or wrong query", query)
		}
		return models.WebSearch{Answer: "Diperpanjang sampai 27 Desember.", Results: hits}, nil
	}
	out := conntest.Of(webfetch.SearchWeb(context.Background(), "cpns", claude, func(context.Context, string, safenet.Options) (*safenet.Response, error) {
		t.Fatal("asked a fallback")
		return nil, nil
	}))
	// The cited page comes first and survives the cap.
	if !strings.HasPrefix(out.String(), `{"ok":true,"query":"cpns","provider":"Claude","answer":"Diperpanjang sampai 27 Desember.","results":[{"title":"CPNS","url":"https://example.go.id/cpns","age":"December 21, 2026","snippet":"Sampai 27 Desember."},{"title":"Page","url":"https://example.com/0","snippet":""}`) || out.Len("results") != webfetch.MaxSearchResults || strings.Contains(out.String(), "javascript") {
		t.Fatal(out)
	}
}

func TestSearchWebFallsBackWhenClaudeFails(t *testing.T) {
	for cause, err := range map[string]error{
		"Claude: HTTP 400, unknown tool. DuckDuckGo: ": &models.APICallError{StatusCode: 400, Message: "unknown tool."},
		"Claude: no answer in time. DuckDuckGo: ":      context.DeadlineExceeded,
		"looked up. DuckDuckGo: ":                      connectors.ErrNoSearcher,
	} {
		claude := func(context.Context, string) (models.WebSearch, error) { return models.WebSearch{}, err }
		out := conntest.Of(webfetch.SearchWeb(context.Background(), "q", claude, fake(response(ddgPage, "text/html", 200, false), nil)))
		if !out.B("ok") || out.S("provider") != "DuckDuckGo" || out.Has("answer") {
			t.Fatal(cause, out)
		}
		out = conntest.Of(webfetch.SearchWeb(context.Background(), "q", claude, fake(response("busy", "text/html", 503, false), nil)))
		if out.B("ok") || !strings.Contains(out.S("error"), cause) {
			t.Fatalf("%s, want %s", out, cause)
		}
	}
}

func TestSearchWebToolCountsForTheTurnsAgent(t *testing.T) {
	c := conntest.Ctx(t, nil, "webfetch", nil, nil)
	agent := ""
	c.Services = &connectors.Services{SearchWeb: func(_ context.Context, agentID, _ string) (models.WebSearch, error) {
		agent = agentID
		return models.WebSearch{Answer: "yes"}, nil
	}}
	running, err := webfetch.Runtime.Start(c)
	testutil.Must(t, err)
	set, err := running.Tools(context.Background(), connectors.TurnInfo{AgentID: "agt_1"})
	testutil.Must(t, err)
	if out := conntest.Call(t, set, "search_web", `{"query":"q"}`); out.S("provider") != "Claude" || agent != "agt_1" {
		t.Fatal(out, agent)
	}
}

func TestFind(t *testing.T) {
	t.Run("splits terms on |, lowercased, without blanks or repeats", func(t *testing.T) {
		got := webfetch.FindTerms(" Banjarbaru | | kalimantan  SELATAN|banjarbaru")
		if strings.Join(got, ",") != "banjarbaru,kalimantan selatan" {
			t.Fatalf("%q", got)
		}
		if n := len(webfetch.FindTerms("a|b|c|d|e|f|g|h|i|j")); n != webfetch.MaxFindTerms {
			t.Fatal(n)
		}
	})
	t.Run("keeps matching lines with one line around them, gaps as …", func(t *testing.T) {
		text := "Formasi 2026\nAnalis Pertanian\nBPLIP Banjarbaru, 44 orang\nSyarat S1\nPenyuluh\nBalai Medan\nDokumentalis\nBalai Kalimantan Selatan, 12 orang\nSyarat D3"
		got, n := webfetch.Find(text, webfetch.FindTerms("banjarbaru|KALIMANTAN SELATAN"))
		want := "Analis Pertanian\nBPLIP Banjarbaru, 44 orang\nSyarat S1\n…\nDokumentalis\nBalai Kalimantan Selatan, 12 orang\nSyarat D3"
		if got != want || n != 2 {
			t.Fatalf("%d %q", n, got)
		}
		if got, n := webfetch.Find(text, []string{"papua"}); got != "" || n != 0 {
			t.Fatalf("%d %q", n, got)
		}
	})
}

func TestFetchPageFind(t *testing.T) {
	// The CPNS formation list (2026-11-30): 43 pages read whole cost one turn
	// 1.49M input tokens. With find, each page comes back as a few lines.
	rows := make([]string, 0, 400)
	for i := 0; i < 400; i++ {
		unit := "Balai Besar Medan"
		if i == 350 {
			unit = "BPLIP Banjarbaru"
		}
		rows = append(rows, "<p>"+unit+" formasi nomor "+strings.Repeat("x", 30)+"</p>")
	}
	page := "<!doctype html><html><head><title>Formasi 2026</title></head><body><main>" + strings.Join(rows, "\n") + `<img src="/foto.jpg" alt="foto"></main></body></html>`
	t.Run("searches the whole page, past the 12k cap, and leaves out pictures", func(t *testing.T) {
		r := webfetch.FetchPageFind(context.Background(), "https://example.com/formasi", "banjarbaru", fake(response(page, "text/html", 200, false), nil))
		text, _ := r.Get("text")
		if s, _ := text.(string); !strings.Contains(s, "BPLIP Banjarbaru") || strx.Len16(s) > 500 {
			t.Fatalf("%q", s)
		}
		if m, _ := r.Get("matches"); m != 1 {
			t.Fatalf("matches %v", m)
		}
		if v, _ := r.Get("images"); v != nil {
			t.Fatal("images", v)
		}
		if v, _ := r.Get("note"); v != nil {
			t.Fatal("note", v)
		}
		full := webfetch.FetchPage(context.Background(), "https://example.com/formasi", fake(response(page, "text/html", 200, false), nil))
		if s, _ := full.Get("text"); strings.Contains(s.(string), "Banjarbaru") {
			t.Fatal("expected the match to be past the 12k cap without find")
		}
	})
	t.Run("says so when nothing matches", func(t *testing.T) {
		r := webfetch.FetchPageFind(context.Background(), "https://example.com/formasi", "papua", fake(response(page, "text/html", 200, false), nil))
		note, _ := r.Get("note")
		if s, _ := note.(string); !strings.Contains(s, "No line on this page") {
			t.Fatal(r)
		}
	})
	t.Run("an empty find reads the page as before", func(t *testing.T) {
		a := webfetch.FetchPageFind(context.Background(), "https://example.com/post", " | ", fake(response(article, "text/html", 200, false), nil))
		b := webfetch.FetchPage(context.Background(), "https://example.com/post", fake(response(article, "text/html", 200, false), nil))
		if jsonx.Stringify(a) != jsonx.Stringify(b) {
			t.Fatalf("%s\n%s", jsonx.Stringify(a), jsonx.Stringify(b))
		}
	})
}
