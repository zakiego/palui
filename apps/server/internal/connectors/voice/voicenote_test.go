package voice_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/chats"
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/connectors/conntest"
	"github.com/zakiego/palui/apps/server/internal/connectors/voice"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/outmedia"
	"github.com/zakiego/palui/apps/server/internal/testutil"
	"github.com/zakiego/palui/apps/server/internal/tools"
)

const vnNow = int64(1796364000000) // 2026-12-04T04:00:00Z, 12:00 WITA

var oggOpus = append([]byte("OggS\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x01\x13OpusHead\x01\x02"), make([]byte, 64)...)

type vnEnv struct {
	db      *db.DB
	dm      db.Chat
	group   db.Chat
	spoken  []string
	speakFn func(ctx context.Context, text string) ([]byte, error)
	now     int64
}

func newVN(t *testing.T) *vnEnv {
	d := testutil.DB(t)
	dm, err := chats.Ensure(d, chats.EnsureInput{Channel: "whatsapp", ConnectorID: "whatsapp", ExternalID: "628111@s.whatsapp.net"}, vnNow)
	testutil.Must(t, err)
	group, err := chats.Ensure(d, chats.EnsureInput{Channel: "whatsapp", ConnectorID: "whatsapp", ExternalID: "120363427975016082@g.us", Kind: "group", Title: "INFO PANJARATAN"}, vnNow)
	testutil.Must(t, err)
	e := &vnEnv{db: d, dm: dm, group: group, now: vnNow}
	e.speakFn = func(_ context.Context, text string) ([]byte, error) {
		e.spoken = append(e.spoken, text)
		return oggOpus, nil
	}
	return e
}

func (e *vnEnv) set(turn connectors.TurnInfo) *connectors.ToolSet {
	return voice.Tools(turn, voice.ToolOptions{
		DB:    e.db,
		Clock: func() int64 { return e.now },
		Key:   func() string { return testutil.TestKey },
		Speak: func(ctx context.Context, text string) ([]byte, error) { return e.speakFn(ctx, text) },
	})
}

func ownerDM(e *vnEnv) connectors.TurnInfo {
	return connectors.TurnInfo{RunID: "run_1", ChatID: e.dm.ID, Channel: "whatsapp", Origin: "message", Mode: "owner", TZ: "Asia/Makassar", AgentID: "agt_1"}
}

func guestGroup(e *vnEnv) connectors.TurnInfo {
	return connectors.TurnInfo{RunID: "run_2", ChatID: e.group.ID, Channel: "whatsapp", Origin: "message", Mode: "outside", TZ: "Asia/Makassar", AgentID: "agt_1"}
}

func ownerGroup(e *vnEnv) connectors.TurnInfo {
	t := guestGroup(e)
	text := "Jelasin pakai vn"
	t.OwnerText = &text
	return t
}

func outboxRows(t *testing.T, d *db.DB) []db.Outbox {
	rows, err := d.Query("SELECT " + db.OutboxCols + " FROM outbox ORDER BY created_at, id")
	list, err := db.All(rows, err, db.ScanOutbox)
	testutil.Must(t, err)
	return list
}

func sayVN(t *testing.T, set *connectors.ToolSet, text string) conntest.Value {
	t.Helper()
	return conntest.Call(t, set, "send_voice_note", jsonx.Stringify(objText(text)))
}

func objText(text string) *jsonx.Object {
	o := jsonx.NewMap[any]()
	o.Set("text", text)
	return o
}

func TestVoiceNoteGoesOutAsPTTInAGroupAndADM(t *testing.T) {
	e := newVN(t)
	for _, c := range []struct {
		name string
		turn connectors.TurnInfo
		chat db.Chat
	}{{"group", ownerGroup(e), e.group}, {"dm", ownerDM(e), e.dm}} {
		r := sayVN(t, e.set(c.turn), "Halo semua, ini rangkumannya.")
		if !r.B("ok") || r.S("kind") != db.MediaVoice {
			t.Fatal(c.name, r)
		}
		rows := outboxRows(t, e.db)
		o := rows[len(rows)-1]
		m := o.Payload.Media
		if o.ChatID != c.chat.ID || o.Channel != "whatsapp" || o.ConnectorID == nil || *o.ConnectorID != "whatsapp" || o.Status != "pending" || o.Payload.Text != "" || m == nil || m.Kind != db.MediaVoice || m.MimeType != "audio/ogg" {
			t.Fatalf("%s: %+v %+v", c.name, o, m)
		}
		got, err := outmedia.Load(e.db, m.ID, testutil.TestKey)
		testutil.Must(t, err)
		if string(got) != string(oggOpus) || r.S("queued") != o.ID {
			t.Fatal(c.name, "stored bytes")
		}
	}
}

func TestVoiceNoteSpeaksPlainText(t *testing.T) {
	e := newVN(t)
	r := sayVN(t, e.set(ownerDM(e)), "## Ringkasan 📋\n\n- **Panen** naik 10% 🎉\n- Cek [jadwal](https://example.com/jadwal) di https://palui.zakiego.com\n\n> `kode` _miring_")
	if !r.B("ok") || len(e.spoken) != 1 {
		t.Fatal(r, e.spoken)
	}
	want := "Ringkasan.\nPanen naik 10%.\nCek jadwal di.\nkode miring."
	if e.spoken[0] != want {
		t.Fatalf("spoke %q, want %q", e.spoken[0], want)
	}
	if got := voice.SpeechText("Halo! 👋🏽 Apa kabar? 🇮🇩"); got != "Halo! Apa kabar?" {
		t.Fatalf("%q", got)
	}
}

func TestVoiceNoteRejectsTooLongText(t *testing.T) {
	e := newVN(t)
	r := sayVN(t, e.set(ownerDM(e)), strings.Repeat("kata ", voice.MaxVoiceNoteChars/5+10))
	if r.B("ok") || !strings.Contains(r.S("error"), "maksimal 1000") || !strings.Contains(r.S("error"), "Ringkas") {
		t.Fatal(r)
	}
	if len(e.spoken) != 0 || len(outboxRows(t, e.db)) != 0 {
		t.Fatal("spoke or sent anyway")
	}
}

func TestVoiceNotePassesOnTheRealTTSError(t *testing.T) {
	e := newVN(t)
	srv := &rawServer{status: 401, body: []byte(`{"detail":{"status":"missing_permissions","message":"The API key you used is missing the permission text_to_speech to execute this operation."}}`)}
	e.speakFn = func(ctx context.Context, text string) ([]byte, error) {
		return voice.SpeakOpus(ctx, text, "key-123456", &http.Client{Transport: srv})
	}
	r := sayVN(t, e.set(ownerGroup(e)), "Halo")
	msg := r.S("error")
	if r.B("ok") || !strings.Contains(msg, "ElevenLabs rejected the API key (401)") || !strings.Contains(msg, "missing the permission text_to_speech") {
		t.Fatal(r)
	}
	if strings.Contains(msg, "tidak ada") || len(outboxRows(t, e.db)) != 0 {
		t.Fatal(r)
	}
	if !strings.Contains(srv.url, "output_format="+voice.VoiceNoteFormat) {
		t.Fatal(srv.url)
	}
	// A failed note doesn't use up the guests' cap.
	var n int
	testutil.Must(t, e.db.QueryRow("SELECT count(*) FROM voice_note_usage").Scan(&n))
	if n != 0 {
		t.Fatal(n)
	}
}

func TestVoiceNoteGuestCapNeverBlocksTheOwner(t *testing.T) {
	e := newVN(t)
	chunk := strings.Repeat("a", 699) + "."
	guest := e.set(guestGroup(e))
	if r := sayVN(t, guest, chunk); !r.B("ok") || r.N("leftToday") != voice.GuestDailyChars-700 {
		t.Fatal(r)
	}
	if r := sayVN(t, guest, chunk); !r.B("ok") || r.N("leftToday") != 100 {
		t.Fatal(r)
	}
	r := sayVN(t, guest, chunk)
	if r.B("ok") || !strings.Contains(r.S("error"), "Jatah voice note") || !strings.Contains(r.S("error"), "fiturnya ada") {
		t.Fatal(r)
	}
	if len(e.spoken) != 2 {
		t.Fatal(len(e.spoken))
	}
	// The owner in the same group, past the cap.
	if r := sayVN(t, e.set(ownerGroup(e)), chunk); !r.B("ok") || r.Has("leftToday") {
		t.Fatal(r)
	}
	// A scheduled run the owner set up isn't capped either.
	sched := guestGroup(e)
	sched.Origin = "schedule"
	if r := sayVN(t, e.set(sched), chunk); !r.B("ok") {
		t.Fatal(r)
	}
	// A shorter note still fits in what's left, the DM has its own cap, and
	// the next local day starts fresh.
	if r := sayVN(t, guest, "Pendek."); !r.B("ok") || r.N("leftToday") != 93 {
		t.Fatal(r)
	}
	dmGuest := guestGroup(e)
	dmGuest.ChatID = e.dm.ID
	if r := sayVN(t, e.set(dmGuest), chunk); !r.B("ok") {
		t.Fatal(r)
	}
	e.now += 24 * 3600_000
	if r := sayVN(t, guest, chunk); !r.B("ok") {
		t.Fatal(r)
	}
}

func TestVoiceNoteToolFollowsTheAgentsPermissions(t *testing.T) {
	e := newVN(t)
	entry := connectors.RunningEntry{ID: "voice", Row: db.Connector{ID: "voice", Kind: "skill", Label: "Voice notes", Trust: "own", Type: "voice"}, Handle: &connectors.RunningConnector{
		Tools: func(_ context.Context, turn connectors.TurnInfo) (*connectors.ToolSet, error) {
			return e.set(turn), nil
		},
	}}
	names := func(p *db.ToolPermissions, audience string) string {
		c := tools.Collect(context.Background(), []connectors.RunningEntry{entry}, tools.CollectOptions{Turn: ownerDM(e), MaxTools: 64, Permissions: p, Audience: audience, OnUntrustedResult: func(*tools.ToolMeta) {}})
		return strings.Join(c.Names(), ",")
	}
	on := &db.ToolPermissions{Tools: jsonx.NewMap[string]()}
	on.Tools.Set("voice__send_voice_note", "allow")
	off := &db.ToolPermissions{AllowAll: true, Tools: jsonx.NewMap[string]()}
	off.Tools.Set("voice__send_voice_note", "deny")
	connectorOff := &db.ToolPermissions{AllowAll: true, Tools: jsonx.NewMap[string](), Connectors: jsonx.NewMap[string]()}
	connectorOff.Connectors.Set("voice", "deny")
	if got := names(on, tools.AudienceOutside); !strings.Contains(got, "voice__send_voice_note") {
		t.Fatal("on, guests:", got)
	}
	if got := names(on, tools.AudienceOwner); !strings.Contains(got, "voice__send_voice_note") {
		t.Fatal("on:", got)
	}
	if got := names(off, tools.AudienceOwner); strings.Contains(got, "voice__send_voice_note") {
		t.Fatal("off:", got)
	}
	if got := names(connectorOff, tools.AudienceOutside); strings.Contains(got, "voice__send_voice_note") {
		t.Fatal("connector off:", got)
	}
}

func TestSpeakOpusAsksForOggOpus(t *testing.T) {
	srv := &rawServer{status: 200, body: oggOpus}
	b, err := voice.SpeakOpus(context.Background(), "Halo", "key-123456", &http.Client{Transport: srv})
	testutil.Must(t, err)
	if string(b) != string(oggOpus) || !strings.Contains(srv.url, "output_format=opus_48000_64") || srv.sent["model_id"] != voice.SpeechModel {
		t.Fatal(srv.url, srv.sent)
	}
	srv.body = []byte("ID3 not ogg")
	if _, err := voice.SpeakOpus(context.Background(), "Halo", "key-123456", &http.Client{Transport: srv}); err == nil || !strings.Contains(err.Error(), "Ogg/Opus") {
		t.Fatal(err)
	}
}
