package chat

// The inbox (inbox.ts, PLAN 8.1): every inbound message is written to
// `messages` with status `pending` before the channel handler returns. Media is
// turned into something the model can read later, at dispatch time, so a slow
// transcription never holds up the channel.

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/zakiego/palui/apps/server/internal/chats"
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/logx"
	"github.com/zakiego/palui/apps/server/internal/models"
	"github.com/zakiego/palui/apps/server/internal/secret"
	"github.com/zakiego/palui/apps/server/internal/strx"
)

// MaxInlineDocBytes is MAX_INLINE_DOC_BYTES.
const MaxInlineDocBytes = 64 * 1024

var (
	textMime = regexp.MustCompile(`(?i)^(text/|application/(json|xml|x-yaml|yaml|csv|x-ndjson|javascript|typescript|x-sh|sql))`)
	textExt  = regexp.MustCompile(`(?i)\.(txt|md|markdown|csv|tsv|json|ya?ml|xml|log|ini|toml|ts|js|py|sql|sh|html?)$`)
	spaceRun = regexp.MustCompile(`[` + strx.SpaceClass + `]+`)
)

func ptrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ErrDuplicateInbound: the channel already delivered this message (same chat,
// same channel message id). WriteInbound returns it with the stored row; the
// caller must not route that row again.
var ErrDuplicateInbound = errors.New("inbound message already stored")

// inboundCopy finds the stored row for a channel message delivered again. When
// the first copy's media came without bytes and this one has them (the photo
// downloaded this time), the row takes this copy's content, as long as the
// row wasn't prepared for the model yet.
func inboundCopy(q db.Q, chatID, channelMsgID string, raw db.RawJSON, media []connectors.InboundMedia) (db.Message, bool, error) {
	row, ok, err := db.One(q.WQueryRow("SELECT "+db.MessageCols+" FROM messages WHERE chat_id = ? AND role = 'user' AND channel_msg_id = ?", chatID, channelMsgID), db.ScanMessage)
	if err != nil || !ok {
		return row, ok, err
	}
	hasBytes := false
	for _, m := range media {
		if m.Data != "" {
			hasBytes = true
		}
	}
	if !hasBytes {
		return row, true, nil
	}
	stored := ParseContent(row.Content)
	if stored.Prepared || len(stored.Media) == 0 {
		return row, true, nil
	}
	for _, m := range stored.Media {
		if m.Data != nil && *m.Data != "" {
			return row, true, nil
		}
	}
	row, err = db.ScanMessage(q.WQueryRow("UPDATE messages SET content = ? WHERE id = ? RETURNING "+db.MessageCols, raw, row.ID))
	return row, err == nil, err
}

// WriteInbound is writeInbound. A message the channel delivers again (same
// channel message id in the same chat) is stored once: the second call returns
// the first row and ErrDuplicateInbound. fromOwner comes from the sender check (PLAN
// 19.3); guests only get here in chats that exist, are allowed and have an agent.
func WriteInbound(q db.Q, msg connectors.InboundMessage, now int64, fromOwner bool) (db.Chat, db.Message, error) {
	// WhatsApp (PLAN 5.1, 19.2): a new group chat starts outside the
	// allowlist. The owner's DM is always in it.
	ownerWaDm := msg.Channel == "whatsapp" && msg.ChatKind == "dm" && fromOwner
	scope := ChatScope(msg.Channel, msg.ConnectorID)
	agentID, err := ScopeAgentID(q, scope)
	if err != nil {
		return db.Chat{}, db.Message{}, err
	}
	allowed := true
	if msg.Channel == "whatsapp" {
		allowed = ownerWaDm
	}
	chat, err := chats.Ensure(q, chats.EnsureInput{Channel: msg.Channel, ExternalID: msg.ChatExternalID, Title: msg.ChatTitle, Kind: msg.ChatKind, Allowed: &allowed, ConnectorID: scope, AgentID: agentID}, now)
	if err != nil {
		return db.Chat{}, db.Message{}, err
	}
	// A DM left out by an older chat split opens again on its next message.
	if ownerWaDm && !chat.Allowed {
		if chat, err = db.ScanChat(q.WQueryRow("UPDATE chats SET allowed = 1 WHERE id = ? RETURNING "+db.ChatCols, chat.ID)); err != nil {
			return db.Chat{}, db.Message{}, err
		}
	}
	content := jsonx.NewMap[any]()
	content.Set("text", msg.Text)
	quoted, err := ResolveQuote(q, chat.ID, msg)
	if err != nil {
		return db.Chat{}, db.Message{}, err
	}
	if quoted != nil {
		content.Set("quoted", quoted)
	}
	if len(msg.Media) > 0 {
		media := make([]any, len(msg.Media))
		for i, m := range msg.Media {
			o := jsonx.NewMap[any]()
			o.Set("kind", m.Kind)
			o.Set("mimeType", m.MimeType)
			o.Set("data", m.Data)
			if m.Kind != "image" && m.Filename != "" {
				o.Set("filename", m.Filename)
			}
			media[i] = o
		}
		content.Set("media", media)
	}
	if msg.Callback != nil {
		content.Set("callback", msg.Callback)
	}
	if msg.AlbumID != "" {
		content.Set("album", msg.AlbumID)
	}
	raw, err := db.Raw(content)
	if err != nil {
		return db.Chat{}, db.Message{}, err
	}
	var senderName *string
	if msg.SenderName != "" {
		senderName = ptrOrNil(strx.Slice16(strx.Trim(spaceRun.ReplaceAllString(msg.SenderName, " ")), 80))
	}
	createdAt := msg.At
	if createdAt == 0 {
		createdAt = now
	}
	if msg.ChannelMsgID != "" {
		if row, ok, err := inboundCopy(q, chat.ID, msg.ChannelMsgID, raw, msg.Media); err != nil || ok {
			if err != nil {
				return db.Chat{}, db.Message{}, err
			}
			return chat, row, ErrDuplicateInbound
		}
	}
	// ON CONFLICT: a copy that raced past the check above (two arriving in the
	// same tick) meets the unique index and comes back with no row.
	row, ok, err := db.One(q.WQueryRow("INSERT INTO messages (id, chat_id, session_id, role, content, text, channel_msg_id, reply_to_channel_msg_id, sender_id, sender_name, from_owner, status, created_at) VALUES (?, ?, ?, 'user', ?, ?, ?, ?, ?, ?, ?, 'pending', ?) ON CONFLICT DO NOTHING RETURNING "+db.MessageCols,
		secret.NewID("msg"), chat.ID, chat.SessionID, raw, msg.Text, ptrOrNil(msg.ChannelMsgID), ptrOrNil(msg.ReplyToChannelMsgID), msg.SenderExternalID, senderName, db.Bool(fromOwner), createdAt), db.ScanMessage)
	if err != nil {
		return db.Chat{}, db.Message{}, err
	}
	if !ok {
		row, ok, err := inboundCopy(q, chat.ID, msg.ChannelMsgID, raw, msg.Media)
		if err != nil {
			return db.Chat{}, db.Message{}, err
		}
		if !ok {
			return db.Chat{}, db.Message{}, fmt.Errorf("inbound message %q: insert conflicted but no row matches", msg.ChannelMsgID)
		}
		return chat, row, ErrDuplicateInbound
	}
	if _, err := q.Exec("UPDATE chats SET last_message_at = ? WHERE id = ?", now, chat.ID); err != nil {
		return db.Chat{}, db.Message{}, err
	}
	return chat, row, nil
}

var quoteFrom = map[string]string{"self": "assistant", "sender": "user", "other": "other", "unknown": "unknown"}

func trimEnd(s string) string { return strings.TrimRightFunc(s, strx.IsSpace) }

func capQuote(text string) string {
	t := strx.Trim(text)
	if strx.Len16(t) > QuoteMaxChars {
		return trimEnd(strx.Slice16(t, QuoteMaxChars)) + "... (truncated)"
	}
	return t
}

// ResolveQuote is resolveQuote: what the new message quotes. Our own copy wins
// (a reply Palui sent, from messages or the outbox, or an earlier owner
// message); otherwise what the channel sent.
func ResolveQuote(q db.Q, chatID string, msg connectors.InboundMessage) (*StoredQuote, error) {
	if id := msg.ReplyToChannelMsgID; id != "" {
		var role, text string
		var content db.RawJSON
		var senderID *string
		err := q.QueryRow("SELECT role, text, content, sender_id FROM messages WHERE chat_id = ? AND channel_msg_id = ? ORDER BY created_at DESC LIMIT 1", chatID, id).Scan(&role, &text, &content, &senderID)
		if err != nil && !isNoRows(err) {
			return nil, err
		}
		if err == nil && (role == "assistant" || role == "user") {
			c := ParseContent(content)
			t := text
			if t == "" {
				t = c.Text
			}
			t = capQuote(t)
			media := ""
			if c.hasImage() {
				media = "[image]"
			}
			if t != "" || media != "" {
				return &StoredQuote{From: storedQuoteFrom(role, senderID, msg), Text: t, Media: media}, nil
			}
		}
		// A reply to a WhatsApp album quotes the album message, which has
		// no text or media and isn't stored; its photos point back at it.
		if q, err := albumQuote(q, chatID, id, msg); err != nil || q != nil {
			return q, err
		}
		var payload db.JSON[db.OutboxPayload]
		err = q.QueryRow("SELECT payload FROM outbox WHERE chat_id = ? AND channel_msg_id = ? ORDER BY created_at DESC LIMIT 1", chatID, id).Scan(&payload)
		if err != nil && !isNoRows(err) {
			return nil, err
		}
		if err == nil && payload.V.Text != "" {
			return &StoredQuote{From: "assistant", Text: capQuote(payload.V.Text)}, nil
		}
	}
	qt := msg.Quoted
	if qt == nil {
		return nil, nil
	}
	from, ok := quoteFrom[qt.From]
	if !ok {
		from = "unknown"
	}
	return &StoredQuote{From: from, Text: capQuote(qt.Text), Media: qt.Media}, nil
}

// storedQuoteFrom: who wrote a quoted row we stored. A "user" row is the
// sender's own only when they sent it; in a group it can be anyone's, and
// calling it theirs hid who the model was really reading
// (rpt_0mwm8tx7y3elwuzgdhl) and skipped the outsider taint. When the stored
// sender doesn't match either form of the new sender's id, the channel's own
// verdict decides (it maps LIDs and phone JIDs), and without one it's "other".
func storedQuoteFrom(role string, senderID *string, msg connectors.InboundMessage) string {
	if role != "user" || senderID == nil || *senderID == "" {
		return role
	}
	for _, id := range []string{msg.SenderExternalID, msg.SenderAltID} {
		if id != "" && id == *senderID {
			return "user"
		}
	}
	if msg.Quoted != nil && msg.Quoted.From == "sender" {
		return "user"
	}
	return "other"
}

func decodedSize(b64 string) int { return len(b64) * 3 / 4 }

func isTextDoc(mimeType, filename string) bool {
	return textMime.MatchString(mimeType) || (filename != "" && textExt.MatchString(filename))
}

// DecodeBase64 is Buffer.from(s, "base64"): lenient about padding, URL-safe
// characters and anything outside the alphabet.
func DecodeBase64(s string) []byte {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '+', r == '/':
			b.WriteRune(r)
		case r == '-':
			b.WriteByte('+')
		case r == '_':
			b.WriteByte('/')
		case r == '=':
			// Node stops at the first padding character.
			goto done
		}
	}
done:
	clean := b.String()
	if len(clean)%4 == 1 {
		clean = clean[:len(clean)-1]
	}
	out, err := base64.RawStdEncoding.DecodeString(clean)
	if err != nil {
		return nil
	}
	return out
}

func mediaEntry(pairs ...any) *jsonx.Object {
	o := jsonx.NewMap[any]()
	for i := 0; i+1 < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

// VoiceSetup is what PrepareMedia knows about voice notes for the chat's agent.
type VoiceSetup struct {
	// On: the agent has voice notes on (agents.transcribe_voice).
	On bool
	// AppURL and AgentSlug build the dashboard links the note gives the owner
	// ("" leaves them out).
	AppURL    string
	AgentSlug string
	// Final: retries are used up, so a temporary failure is reported in the
	// note instead of asking for another try.
	Final bool
}

// TranscribeLaterError: an owner's voice note couldn't be transcribed for a
// temporary reason (the provider down or rate limited, the voice connector
// still starting). The row is left untouched, audio included, so dispatch
// can try again.
type TranscribeLaterError struct{ Cause string }

func (e *TranscribeLaterError) Error() string {
	return "voice note transcription failed for a temporary reason: " + e.Cause
}

// voiceNote is the text the model sees for a voice note that wasn't
// transcribed: why, and what the owner can do about it.
func voiceNote(why string) string { return "[voice] (pesan suara, gak ditranskrip: " + why + ")" }

func (v VoiceSetup) link(path string) string {
	if v.AppURL == "" {
		return ""
	}
	return strings.TrimRight(v.AppURL, "/") + path
}

// statusCoder is an error that carries the provider's HTTP status
// (voice.Error).
type statusCoder interface{ HTTPStatus() int }

// transcriberRow is the enabled-or-not transcriber connector, when one is set
// up but isn't running.
func transcriberRow(q db.Q) (db.Connector, bool, error) {
	args := make([]any, len(connectors.TranscriberTypes))
	for i, t := range connectors.TranscriberTypes {
		args[i] = t
	}
	return db.One(q.QueryRow("SELECT "+db.ConnectorCols+" FROM connectors WHERE type IN ("+placeholders(len(args))+") ORDER BY enabled DESC, sort_order ASC, created_at ASC LIMIT 1", args...), db.ScanConnector)
}

// PrepareMedia is prepareMedia: audio becomes "[voice] ..." text through the
// first running connector with Transcribe when the chat's agent has voice
// notes on, small text documents are inlined. Images stay as base64 parts for
// the vision role. Updates the row.
//
// An owner's voice note that isn't transcribed says why (switched off for the
// agent, no transcriber, the provider failed) with the dashboard link that
// fixes it, and keeps its audio on the row so it can be transcribed later. A
// temporary failure returns *TranscribeLaterError without touching the row,
// unless voice.Final.
func PrepareMedia(ctx context.Context, q db.Q, row db.Message, running []connectors.RunningEntry, voice VoiceSetup, log *logx.Logger) (db.Message, error) {
	c := ParseContent(row.Content)
	needs := false
	for _, m := range c.Media {
		if m.Kind != "image" {
			needs = true
		}
	}
	if c.Prepared || !needs {
		return row, nil
	}
	var texts []string
	if row.Text != "" {
		texts = append(texts, row.Text)
	}
	var kept []any
	var transcriber *connectors.RunningEntry
	for i := range running {
		if running[i].Handle.Transcribe != nil {
			transcriber = &running[i]
			break
		}
	}
	for _, m := range c.Media {
		data := ""
		if m.Data != nil {
			data = *m.Data
		}
		if m.Kind == "image" {
			kept = append(kept, mediaEntry("kind", "image", "mimeType", m.MimeType, "data", data))
			continue
		}
		if m.Kind == "audio" {
			if !row.FromOwner {
				// Transcribing costs money per note, so only the owner's are.
				texts = append(texts, "[voice] (pesan suara dari tamu, gak ditranskrip)")
				kept = append(kept, mediaEntry("kind", "audio", "mimeType", m.MimeType, "note", "guest, not transcribed"))
				continue
			}
			// skip: not transcribed; the audio stays so it can be later.
			skip := func(why, note string) {
				texts = append(texts, voiceNote(why))
				e := mediaEntry("kind", "audio", "mimeType", m.MimeType, "note", note)
				if data != "" {
					e.Set("data", data)
				}
				kept = append(kept, e)
			}
			if data == "" {
				skip("audionya gagal diambil dari channel, jadi gak ada yang bisa ditranskrip. Minta kirim ulang", "audio missing")
				continue
			}
			if !voice.On {
				why := "transkripsi voice note dimatiin buat agent ini"
				if l := voice.link("/app/agents/" + voice.AgentSlug + "?tab=settings"); l != "" && voice.AgentSlug != "" {
					why += ". Nyalain lewat switch Voice notes di " + l
				}
				skip(why, "transcription off for this agent")
				continue
			}
			if transcriber == nil {
				conn, found, err := transcriberRow(q)
				if err != nil {
					return row, err
				}
				switch {
				case !found:
					why := "belum ada connector transkripsi suara (Voice)"
					if l := voice.link("/app/connectors/new"); l != "" {
						why += ". Tambahin di " + l
					}
					skip(why, "no transcriber set up")
				case !conn.Enabled:
					why := fmt.Sprintf("connector transkripsi suara (%s) lagi dimatiin", conn.Label)
					if l := voice.link("/app/connectors/" + conn.ID); l != "" {
						why += ". Nyalain di " + l
					}
					skip(why, "transcriber off")
				case !voice.Final:
					// On but not up yet (starting, restarting after an error).
					return row, &TranscribeLaterError{Cause: fmt.Sprintf("%s is %s", conn.ID, conn.Status)}
				default:
					why := fmt.Sprintf("connector transkripsi suara (%s) lagi gak jalan (%s)", conn.Label, conn.Status)
					if conn.StatusDetail != nil && *conn.StatusDetail != "" {
						why += ": " + shortError(*conn.StatusDetail)
					}
					why += ". Audionya disimpan"
					if l := voice.link("/app/connectors/" + conn.ID); l != "" {
						why += ". Cek di " + l
					}
					skip(why, "transcriber not running")
				}
				continue
			}
			said, err := safeTranscribe(ctx, transcriber.Handle, connectors.InboundMedia{Kind: "audio", MimeType: m.MimeType, Data: data})
			if err != nil {
				log.Warn("transcription failed", logx.Fields{"connector_id": transcriber.ID, "message_id": row.ID, "error": err})
				transient := models.IsTransient(err)
				if transient && !voice.Final {
					return row, &TranscribeLaterError{Cause: shortError(err.Error())}
				}
				var sc statusCoder
				switch {
				case errors.As(err, &sc) && sc.HTTPStatus() == 413:
					skip("voice note-nya kepanjangan buat ditranskrip. Minta diketik atau dipecah jadi beberapa voice note", "too long")
				case transient:
					skip(fmt.Sprintf("transkripsinya gagal karena gangguan sementara (%s), udah dicoba ulang beberapa kali. Audionya disimpan", shortError(err.Error())), "transcription failed after retries")
				default:
					why := fmt.Sprintf("transkripsinya gagal (%s). Audionya disimpan", shortError(err.Error()))
					if l := voice.link("/app/connectors/" + transcriber.ID); l != "" {
						why += ". Cek connector-nya di " + l
					}
					skip(why, "transcription failed")
				}
				continue
			}
			texts = append(texts, "[voice] "+strx.Trim(said))
			kept = append(kept, mediaEntry("kind", "audio", "mimeType", m.MimeType, "note", "transcribed by "+transcriber.ID))
			continue
		}
		// Documents: small text files are inlined, a PDF's text is extracted
		// (readPDF), the rest is named only. The bytes stay on the row so the
		// attachments tools can save the file.
		name := "dokumen"
		if m.Filename != nil {
			name = *m.Filename
		}
		filename := ""
		if m.Filename != nil {
			filename = *m.Filename
		}
		var entry *jsonx.Object
		if data != "" && connectors.IsPDF(m.MimeType, filename) {
			text, note := readPDF(name, DecodeBase64(data))
			texts = append(texts, text)
			entry = mediaEntry("kind", "document", "mimeType", "application/pdf", "filename", name, "note", note)
		} else if data != "" && isTextDoc(m.MimeType, filename) && decodedSize(data) <= MaxInlineDocBytes {
			texts = append(texts, fmt.Sprintf("[file: %s]\n%s", name, strx.DecodeUTF8(DecodeBase64(data))))
			entry = mediaEntry("kind", "document", "mimeType", m.MimeType, "filename", name, "note", "inlined")
		} else {
			texts = append(texts, fmt.Sprintf("[file: %s (%s), gak bisa dibaca langsung]", name, m.MimeType))
			entry = mediaEntry("kind", "document", "mimeType", m.MimeType, "filename", name, "note", "not readable")
		}
		if data != "" {
			entry.Set("data", data)
		}
		kept = append(kept, entry)
	}
	text := strings.Join(texts, "\n\n")
	content, err := jsonx.ParseObject(row.Content)
	if err != nil {
		content = jsonx.NewMap[any]()
	}
	content.Set("text", text)
	content.Set("media", kept)
	content.Set("prepared", true)
	raw, err := db.Raw(content)
	if err != nil {
		return row, err
	}
	return db.ScanMessage(q.WQueryRow("UPDATE messages SET content = ?, text = ? WHERE id = ? RETURNING "+db.MessageCols, raw, text, row.ID))
}

func safeTranscribe(ctx context.Context, h *connectors.RunningConnector, m connectors.InboundMedia) (s string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("transcribe panicked: %v", r)
		}
	}()
	return h.Transcribe(ctx, m)
}
