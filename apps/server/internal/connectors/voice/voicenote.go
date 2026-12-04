package voice

// send_voice_note: the agent speaks text into the turn's chat as a real voice
// note (WhatsApp PTT, Telegram sendVoice). It uses the same ElevenLabs key,
// voice and model as call_owner's speech (Speak), asking for Ogg/Opus instead
// of PCM, and goes out through the outbox like send_media.
//
// ElevenLabs bills per character, so turns nobody but guests asked for share
// a daily cap per chat (GuestDailyChars). The owner is never capped.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/zakiego/palui/apps/server/internal/chats"
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/connectors/kit"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/outbox"
	"github.com/zakiego/palui/apps/server/internal/outmedia"
	"github.com/zakiego/palui/apps/server/internal/secret"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/zod"
	"github.com/zakiego/palui/apps/server/internal/zone"
)

const (
	// MaxVoiceNoteChars caps one voice note after cleanup, the same cap as a call's speech.
	MaxVoiceNoteChars = MaxSpeechChars
	// GuestDailyChars is what a chat may speak per local day in turns only
	// guests or members asked for (about a minute of speech).
	GuestDailyChars = 1500
	// VoiceNoteTTLMs is how long a voice note may wait for its channel (a reply's 24 h).
	VoiceNoteTTLMs = 24 * 3600_000
	// usageKeepMs is how long usage rows are kept: enough for any timezone's day.
	usageKeepMs = 48 * 3600_000
)

const voiceNoteDescription = "Say something out loud in this chat: the text is turned into speech (text to speech) and sent as a voice note, the same as a recorded voice message. Use it when someone asks for a voice note (\"vn\", \"pakai suara\", \"bacain\"). Write the text the way it should be spoken, in the chat's language (Indonesian or Banjar is fine): plain sentences, no markdown, lists, links or emoji (they are dropped anyway), numbers and abbreviations as you would say them. At most 1000 characters (about a minute); for more, summarize first. It is queued at once and arrives before your reply; don't repeat the same text as a message. If it fails, tell them the reason it returned, as it is. Never say you can't make voice notes while you have this tool."

var voiceNoteInput = zod.Object(
	zod.F("text", zod.String().Trim().Min(1).Max(4000).Describe("What to say, written to be spoken.")),
)

// ToolOptions are what the voice note tool needs besides the turn.
type ToolOptions struct {
	DB    *db.DB
	Clock func() int64
	Key   func() string
	// Renders Ogg/Opus speech; SpeakOpus with the connector's key in production.
	Speak func(ctx context.Context, text string) ([]byte, error)
}

// Tools is the voice connector's tool set: send_voice_note, when the turn has a chat.
func Tools(turn connectors.TurnInfo, o ToolOptions) *connectors.ToolSet {
	set := connectors.NewToolSet()
	if turn.ChatID == "" {
		return set
	}
	set.Set("send_voice_note", connectors.PaluiTool{
		Data:      connectors.DataChat,
		Class:     "write",
		GuestSafe: true,
		Title:     "Send a voice note",
		Preview:   voiceNotePreview,
		Tool: kit.Tool(voiceNoteDescription, voiceNoteInput, func(ctx context.Context, in kit.Input, call connectors.ToolCallInfo) (any, error) {
			return sendVoiceNote(ctx, turn, in.S("text"), o)
		}),
	})
	return set
}

func voiceNotePreview(raw json.RawMessage) string {
	var in struct {
		Text string `json:"text"`
	}
	_ = json.Unmarshal(raw, &in)
	return "Kirim voice note: " + SpeechText(in.Text)
}

// OwnerAsked says whether the owner stands behind this turn: their own chat,
// a batch with their message in it, or a run they set up (schedule, reminder,
// flow). Only turns from other people's messages are capped.
func OwnerAsked(turn connectors.TurnInfo) bool {
	if turn.Mode == "" || turn.Mode == "owner" || turn.OwnerText != nil {
		return true
	}
	return turn.Origin != "" && turn.Origin != "message"
}

var errCapped = errors.New("voice note cap reached")

func sendVoiceNote(ctx context.Context, turn connectors.TurnInfo, raw string, o ToolOptions) (any, error) {
	text := SpeechText(raw)
	if text == "" {
		return kit.Fail("Nggak ada yang bisa diucapkan: teksnya kosong setelah markdown, emoji dan link dibuang."), nil
	}
	n := len([]rune(text))
	if n > MaxVoiceNoteChars {
		return kit.Fail(fmt.Sprintf("Teksnya %d karakter, maksimal %d untuk satu voice note. Ringkas dulu, lalu panggil lagi (jangan dipotong di tengah).", n, MaxVoiceNoteChars)), nil
	}
	chat, ok, err := chats.Get(o.DB, turn.ChatID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return kit.Fail("This chat no longer exists."), nil
	}
	byOwner := OwnerAsked(turn)
	now := o.Clock()
	dayStart := zone.StartOfDay(now, location(turn.TZ))

	// Reserve the characters first, so two guest turns can't both slip under
	// the cap; the reservation is dropped when the speech fails.
	useID := secret.NewID("vnu")
	var used int64
	err = o.DB.Tx(func(tx db.Q) error {
		if _, err := tx.Exec("DELETE FROM voice_note_usage WHERE created_at < ?", now-usageKeepMs); err != nil {
			return err
		}
		if !byOwner {
			if err := tx.QueryRow("SELECT COALESCE(SUM(chars), 0) FROM voice_note_usage WHERE chat_id = ? AND by_owner = 0 AND created_at >= ?", chat.ID, dayStart).Scan(&used); err != nil {
				return err
			}
			if used+int64(n) > GuestDailyChars {
				return errCapped
			}
		}
		var agentID *string
		if turn.AgentID != "" {
			agentID = &turn.AgentID
		}
		_, err := tx.Exec("INSERT INTO voice_note_usage ("+db.VoiceNoteUseCols+") VALUES (?, ?, ?, ?, ?, ?)", useID, chat.ID, agentID, n, byOwner, now)
		return err
	})
	if errors.Is(err, errCapped) {
		left := max(GuestDailyChars-used, 0)
		return kit.Fail(fmt.Sprintf("Jatah voice note di chat ini untuk hari ini sudah habis: %d dari %d karakter terpakai, sisa %d, dan yang ini %d karakter. Bilang terus terang jatahnya habis (fiturnya ada), coba lagi besok, atau owner yang minta langsung. Teks yang lebih pendek masih bisa kalau muat di sisa jatah.", used, GuestDailyChars, left, n)), nil
	}
	if err != nil {
		return nil, err
	}
	release := func() { _, _ = o.DB.Exec("DELETE FROM voice_note_usage WHERE id = ?", useID) }

	if o.Speak == nil {
		release()
		return kit.Fail("Voice note gagal dibuat: connector Voice notes (ElevenLabs) belum jalan."), nil
	}
	audio, err := o.Speak(ctx, text)
	if err != nil {
		release()
		var ve *Error
		if errors.As(err, &ve) || errors.Is(err, context.DeadlineExceeded) {
			return kit.Fail("Voice note gagal dibuat: " + err.Error() + ". Sampaikan alasan ini apa adanya; fiturnya ada, cuma gagal kali ini."), nil
		}
		return kit.Fail("Voice note gagal dibuat: " + err.Error()), nil
	}
	p, err := outmedia.Prepare(outmedia.WantVoice, "audio/ogg", "voice-note.ogg", audio)
	if err != nil || p.Kind != db.MediaVoice {
		release()
		return kit.Fail("Voice note gagal dibuat: suara dari ElevenLabs bukan Ogg/Opus, jadi nggak bisa dikirim sebagai voice note."), nil
	}
	var row db.Outbox
	err = o.DB.Tx(func(tx db.Q) error {
		media, err := outmedia.Store(tx, outmedia.StoreInput{ChatID: chat.ID, Media: p, Source: "tts", SourceRef: useID}, o.Key(), now)
		if err != nil {
			return err
		}
		exp := now + VoiceNoteTTLMs
		row, err = outbox.Enqueue(tx, outbox.EnqueueInput{
			ChatID: chat.ID, Channel: chat.Channel, ConnectorID: chat.ConnectorID,
			Payload: db.OutboxPayload{Media: &media},
			Source:  "media:" + turn.RunID, ExpiresAt: &exp,
		}, now)
		return err
	})
	if err != nil {
		release()
		return nil, err
	}
	outbox.Notify()
	out := kit.O("ok", true, "queued", row.ID, "kind", db.MediaVoice, "chars", n)
	if !byOwner {
		out.Set("leftToday", max(GuestDailyChars-used-int64(n), 0))
	}
	return out, nil
}

func location(tz string) *time.Location {
	if tz != "" {
		if loc, ok := zone.Load(tz); ok {
			return loc
		}
	}
	return zone.MustLoad(settings.DefaultTimezone)
}

var (
	mdLink     = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	bareURL    = regexp.MustCompile(`(?i)\b(?:https?://|www\.)\S+`)
	fence      = regexp.MustCompile("(?m)^\\s*```[^\\n]*$")
	heading    = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s+`)
	quote      = regexp.MustCompile(`(?m)^\s*>\s?`)
	bullet     = regexp.MustCompile(`(?m)^\s*(?:[-*+•]|\d+[.)])\s+`)
	rule       = regexp.MustCompile(`(?m)^\s*(?:[-*_]\s*){3,}$`)
	emphasis   = regexp.MustCompile(`(\*\*|__|~~|\*|_|` + "`" + `)`)
	spaces     = regexp.MustCompile(`[ \t]+`)
	blankLines = regexp.MustCompile(`\n{2,}`)
)

// SpeechText is what a voice note says: markdown, links, URLs and emoji
// dropped, so the voice doesn't read out symbols. A list item becomes its own
// sentence.
func SpeechText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = fence.ReplaceAllString(s, "")
	s = mdLink.ReplaceAllString(s, "$1")
	s = bareURL.ReplaceAllString(s, "")
	s = rule.ReplaceAllString(s, "")
	s = heading.ReplaceAllString(s, "")
	s = quote.ReplaceAllString(s, "")
	s = bullet.ReplaceAllString(s, "")
	s = emphasis.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if isEmoji(r) {
			return -1
		}
		return r
	}, s)
	lines := strings.Split(s, "\n")
	out := lines[:0]
	for _, l := range lines {
		l = strings.TrimSpace(spaces.ReplaceAllString(l, " "))
		if l == "" {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			continue
		}
		// A line with no closing punctuation would run into the next one.
		if last := []rune(l)[len([]rune(l))-1]; !strings.ContainsRune(".!?…:;,", last) {
			l += "."
		}
		out = append(out, l)
	}
	s = strings.Join(out, "\n")
	s = blankLines.ReplaceAllString(s, "\n")
	return strings.TrimSpace(s)
}

// isEmoji: pictographs, dingbats, flags, skin tones and the joiners between
// them. Symbols below the arrows block (°, ©, %) are kept.
func isEmoji(r rune) bool {
	switch {
	case r == 0x200D || r == 0xFE0F || r == 0xFE0E || r == 0x20E3:
		return true
	case r >= 0x1F000 && r <= 0x1FAFF, r >= 0x2190 && r <= 0x2BFF, r >= 0xE0020 && r <= 0xE007F:
		return true
	}
	return false
}
