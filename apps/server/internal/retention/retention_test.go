package retention_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/retention"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

const day = int64(24 * 3600_000)

var NOW = testutil.NOW

func exec(t *testing.T, q db.Q, query string, args ...any) {
	t.Helper()
	_, err := q.Exec(query, args...)
	testutil.Must(t, err)
}

func count(t *testing.T, q db.Q, query string, args ...any) int {
	t.Helper()
	var n int
	testutil.Must(t, q.QueryRow(query, args...).Scan(&n))
	return n
}

func event(t *testing.T, q db.Q, at int64) {
	exec(t, q, "INSERT INTO events (at, level, kind, message) VALUES (?, 'info', 'test', 'x')", at)
}

func toolCall(t *testing.T, q db.Q, id, status string, at int64) {
	exec(t, q, "INSERT INTO tool_calls (id, run_id, tool, class, args, result_preview, status, created_at) VALUES (?, 'run_1', 'fetch_page', 'read', '{\"url\":\"https://example.com\"}', 'page text', ?, ?)", id, status, at)
}

const photo = `{"text":"look","media":[{"kind":"image","mimeType":"image/jpeg","data":"AAAA"}]}`

func message(t *testing.T, q db.Q, chatID, id, status, content string, at int64) {
	exec(t, q, "INSERT INTO messages (id, chat_id, role, content, status, created_at) VALUES (?, ?, 'user', ?, ?, ?)", id, chatID, content, status, at)
}

func content(t *testing.T, q db.Q, id string) string {
	t.Helper()
	var c string
	testutil.Must(t, q.QueryRow("SELECT content FROM messages WHERE id = ?", id).Scan(&c))
	return c
}

func TestPruneDropsEventsOlderThan90Days(t *testing.T) {
	d := testutil.DB(t)
	event(t, d, NOW-91*day)
	event(t, d, NOW-90*day-1)
	event(t, d, NOW-89*day)
	event(t, d, NOW)
	r, err := retention.Prune(d, NOW)
	testutil.Must(t, err)
	if r.Events != 2 || count(t, d, "SELECT count(*) FROM events") != 2 || count(t, d, "SELECT count(*) FROM events WHERE at < ?", NOW-90*day) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestPruneClearsToolCallArgsAndResultsAfter30Days(t *testing.T) {
	d := testutil.DB(t)
	toolCall(t, d, "old_ok", "ok", NOW-31*day)
	toolCall(t, d, "old_error", "error", NOW-31*day)
	toolCall(t, d, "old_pending", "pending", NOW-31*day)
	toolCall(t, d, "new_ok", "ok", NOW-29*day)
	r, err := retention.Prune(d, NOW)
	testutil.Must(t, err)
	if r.ToolCalls != 2 {
		t.Fatalf("%+v", r)
	}
	// The rows stay for the run history; only the arguments and results go.
	if count(t, d, "SELECT count(*) FROM tool_calls") != 4 {
		t.Fatal("a row was deleted")
	}
	cleared := count(t, d, "SELECT count(*) FROM tool_calls WHERE args IS NULL AND result_preview IS NULL AND status IN ('ok', 'error') AND tool = 'fetch_page'")
	kept := count(t, d, "SELECT count(*) FROM tool_calls WHERE id IN ('old_pending', 'new_ok') AND args IS NOT NULL AND result_preview IS NOT NULL")
	if cleared != 2 || kept != 2 {
		t.Fatal(cleared, kept)
	}
	// A second pass has nothing left to clear.
	if r, _ := retention.Prune(d, NOW); r.Total() != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestPruneClearsMediaBytesAfter14DaysButNotFromPendingMessages(t *testing.T) {
	d, chatID, _ := testutil.Setup(t)
	message(t, d, chatID, "old_handled", "handled", photo, NOW-15*day)
	message(t, d, chatID, "old_ignored", "ignored", photo, NOW-15*day)
	message(t, d, chatID, "old_pending", "pending", photo, NOW-15*day)
	message(t, d, chatID, "new_handled", "handled", photo, NOW-13*day)
	// Text that looks like media data but isn't: never rewritten, never looped on.
	message(t, d, chatID, "old_text", "handled", `{"text":"\"data\":\"x\""}`, NOW-15*day)
	r, err := retention.Prune(d, NOW)
	testutil.Must(t, err)
	if r.Media != 2 {
		t.Fatalf("%+v", r)
	}
	for _, id := range []string{"old_handled", "old_ignored"} {
		if c := content(t, d, id); !strings.Contains(c, `"data":""`) || !strings.Contains(c, `"note":"expired"`) || !strings.Contains(c, `"text":"look"`) {
			t.Fatal(id, c)
		}
	}
	for _, id := range []string{"old_pending", "new_handled"} {
		if c := content(t, d, id); c != photo {
			t.Fatal(id, c)
		}
	}
	if c := content(t, d, "old_text"); c != `{"text":"\"data\":\"x\""}` {
		t.Fatal(c)
	}
}

func TestPruneWorksInBatches(t *testing.T) {
	d, chatID, _ := testutil.Setup(t)
	for i := 0; i < 2500; i++ {
		event(t, d, NOW-100*day)
		toolCall(t, d, fmt.Sprintf("call_%d", i), "ok", NOW-40*day)
		message(t, d, chatID, fmt.Sprintf("msg_%d", i), "handled", photo, NOW-20*day)
	}
	r, err := retention.Prune(d, NOW)
	testutil.Must(t, err)
	if r.Events != 2500 || r.ToolCalls != 2500 || r.Media != 2500 {
		t.Fatalf("%+v", r)
	}
}

func TestPruneLeavesDeliveryRowsAlone(t *testing.T) {
	d, chatID, _ := testutil.Setup(t)
	old := NOW - 200*day
	exec(t, d, "INSERT INTO outbox (id, chat_id, channel, payload, status, attempts, next_attempt_at, source, created_at) VALUES ('ob_1', ?, 'telegram', '{\"text\":\"hi\"}', 'pending', 0, ?, 'test', ?)", chatID, old, old)
	exec(t, d, "INSERT INTO reminders (id, chat_id, text, tz, local_start, fire_at, scheduled_for, status, created_at, updated_at) VALUES ('rem_1', ?, 'minum', 'Asia/Makassar', '2026-05-01T09:00', ?, ?, 'firing', ?, ?)", chatID, old, old, old, old)
	_, err := retention.Prune(d, NOW)
	testutil.Must(t, err)
	if count(t, d, "SELECT count(*) FROM outbox WHERE id = 'ob_1' AND status = 'pending'") != 1 || count(t, d, "SELECT count(*) FROM reminders WHERE id = 'rem_1' AND status = 'firing'") != 1 {
		t.Fatal("a delivery row changed")
	}
}

func TestExtensionPrunesAtMostOnceADay(t *testing.T) {
	d := testutil.DB(t)
	e := retention.New(d, nil)
	if _, ok, err := e.NextDue(); ok || err != nil {
		t.Fatal(ok, err)
	}
	event(t, d, NOW-91*day)
	_, err := e.Sweep(NOW)
	testutil.Must(t, err)
	if count(t, d, "SELECT count(*) FROM events") != 0 {
		t.Fatal("the first sweep didn't prune")
	}
	// Within the day: nothing runs, even with rows past retention.
	event(t, d, NOW-91*day)
	_, err = e.Sweep(NOW + day - 1)
	testutil.Must(t, err)
	if count(t, d, "SELECT count(*) FROM events") != 1 {
		t.Fatal("pruned twice in a day")
	}
	_, err = e.Sweep(NOW + day)
	testutil.Must(t, err)
	if count(t, d, "SELECT count(*) FROM events") != 0 {
		t.Fatal("the next day's sweep didn't prune")
	}
}
