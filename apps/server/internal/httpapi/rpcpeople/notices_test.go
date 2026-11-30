package rpcpeople_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/chats"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/httpapi/rpcpeople"
	"github.com/zakiego/palui/apps/server/internal/outbox"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

func addMessage(t *testing.T, d *db.DB, c db.Chat, id, role, text string, at int64) {
	t.Helper()
	_, err := d.Exec("INSERT INTO messages (id, chat_id, session_id, role, content, text, status, created_at) VALUES (?, ?, ?, ?, '{}', ?, 'handled', ?)", id, c.ID, c.SessionID, role, text, at)
	testutil.Must(t, err)
}

func addNotice(t *testing.T, d *db.DB, c db.Chat, source, text, status string, at int64) {
	t.Helper()
	o, err := outbox.Enqueue(d, outbox.EnqueueInput{ChatID: c.ID, Channel: c.Channel, Payload: db.OutboxPayload{Text: text}, Source: source}, at)
	testutil.Must(t, err)
	_, err = d.Exec("UPDATE outbox SET status = ? WHERE id = ?", status, o.ID)
	testutil.Must(t, err)
}

func TestTranscriptShowsFixedNoticesInOrder(t *testing.T) {
	d := testutil.DB(t)
	web, err := chats.EnsureWebChat(d, 1)
	testutil.Must(t, err)
	other, err := chats.Ensure(d, chats.EnsureInput{Channel: "telegram", ExternalID: "42"}, 1)
	testutil.Must(t, err)
	addMessage(t, d, web, "msg_1", "user", "halo", 10)
	addNotice(t, d, web, "system", "Model lagi off. Nyalakan: `/connectors on cliproxy`", "sent", 10)
	addMessage(t, d, web, "msg_2", "user", "/status", 20)
	// The web channel announces the send before the worker marks it sent.
	addNotice(t, d, web, "system", "Status: oke", "sending", 21)
	addMessage(t, d, web, "msg_3", "assistant", "jawaban", 30)
	// A reply's outbox row is the assistant message above, not a second item.
	addNotice(t, d, web, "reply:run_1", "jawaban", "sent", 30)
	// Not out yet, given up, cancelled, empty, or another chat's.
	addNotice(t, d, web, "system", "nanti", "pending", 31)
	addNotice(t, d, web, "system", "gagal", "failed", 32)
	addNotice(t, d, web, "system", "batal", "cancelled", 33)
	addNotice(t, d, web, "system", "", "sent", 34)
	addNotice(t, d, other, "system", "punya chat lain", "sent", 35)
	got, err := rpcpeople.TranscriptLines(d, web.ID)
	testutil.Must(t, err)
	want := []string{"user halo", "system Model lagi off. Nyalakan: `/connectors on cliproxy`", "user /status", "system Status: oke", "assistant jawaban"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestTranscriptNoticesFollowTheSession(t *testing.T) {
	d := testutil.DB(t)
	web, err := chats.EnsureWebChat(d, 1)
	testutil.Must(t, err)
	addMessage(t, d, web, "msg_1", "user", "lama", 10)
	addNotice(t, d, web, "system", "notice lama", "sent", 11)
	_, err = chats.RotateSession(d, web.ID, 100)
	testutil.Must(t, err)
	web, _, err = chats.Get(d, web.ID)
	testutil.Must(t, err)
	// /new answers in the fresh session, before any message there.
	addNotice(t, d, web, "system", "Sesi baru", "sent", 100)
	got, err := rpcpeople.TranscriptLines(d, web.ID)
	testutil.Must(t, err)
	if want := []string{"system Sesi baru"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestTranscriptNoticesStayInsideTheShownWindow(t *testing.T) {
	d := testutil.DB(t)
	web, err := chats.EnsureWebChat(d, 1)
	testutil.Must(t, err)
	// Older than every message the limit keeps.
	addNotice(t, d, web, "system", "terlalu lama", "sent", 5)
	for i := 0; i < rpcpeople.TranscriptLimit; i++ {
		addMessage(t, d, web, fmt.Sprintf("msg_%03d", i), "user", fmt.Sprintf("m%d", i), int64(10+i))
	}
	addNotice(t, d, web, "system", "terbaru", "sent", 10_000)
	got, err := rpcpeople.TranscriptLines(d, web.ID)
	testutil.Must(t, err)
	if len(got) != rpcpeople.TranscriptLimit {
		t.Fatalf("%d items", len(got))
	}
	if got[0] != "user m1" || got[len(got)-1] != "system terbaru" {
		t.Fatalf("first %q, last %q", got[0], got[len(got)-1])
	}
	for _, line := range got {
		if line == "system terlalu lama" {
			t.Fatal("a notice older than the window showed")
		}
	}
}

func TestTranscriptShowsRemindersAndProactiveMessages(t *testing.T) {
	d := testutil.DB(t)
	web, err := chats.EnsureWebChat(d, 1)
	testutil.Must(t, err)
	addMessage(t, d, web, "msg_1", "user", "ingetin minum air 10 menit lagi", 10)
	addMessage(t, d, web, "msg_2", "assistant", "Oke, jam 10.10 ya.", 11)
	addNotice(t, d, web, "reminder:rem_1", "⏰ minum air", "sent", 20)
	o, err := outbox.Enqueue(d, outbox.EnqueueInput{ChatID: web.ID, Channel: web.Channel, Payload: db.OutboxPayload{Text: "Bu Ani nunggu balasan *besok*", Format: "plain"}, Source: "proactive:agt_1"}, 30)
	testutil.Must(t, err)
	_, err = d.Exec("UPDATE outbox SET status = 'sent' WHERE id = ?", o.ID)
	testutil.Must(t, err)
	addNotice(t, d, web, "system", "Model lagi off", "sent", 40)
	// Approval prompts have their own card; webhook forwards and messages to
	// contacts aren't Palui talking in this chat.
	addNotice(t, d, web, "approval:apr_1", "Boleh jalanin?", "sent", 50)
	addNotice(t, d, web, "hook:hk_1", "deploy selesai", "sent", 51)
	addNotice(t, d, web, "outbound:obm_1", "otw", "sent", 52)
	// A reminder that hasn't gone out yet.
	addNotice(t, d, web, "reminder:rem_2", "⏰ nanti", "pending", 53)
	got, err := rpcpeople.TranscriptNoticeKinds(d, web.ID)
	testutil.Must(t, err)
	want := []string{"reminder - ⏰ minum air", "proactive plain Bu Ani nunggu balasan *besok*", "- - Model lagi off"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}
