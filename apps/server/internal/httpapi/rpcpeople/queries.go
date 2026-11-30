package rpcpeople

import (
	"sort"
	"strings"

	"github.com/rivo/uniseg"

	"github.com/zakiego/palui/apps/server/internal/attachments"
	"github.com/zakiego/palui/apps/server/internal/chats"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/strx"
	"github.com/zakiego/palui/apps/server/internal/zod"
)

// The read-side queries of apps/app/src/server/queries.ts these pages use.

// clip is lib/format.ts clip: at most max UTF-16 units, never cutting a
// grapheme (Intl.Segmenter).
func clip(text string, max int) string {
	if strx.Len16(text) <= max {
		return text
	}
	var out strings.Builder
	n := 0
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		seg := g.Str()
		w := strx.Len16(seg)
		if n+w > max {
			break
		}
		out.WriteString(seg)
		n += w
	}
	return out.String()
}

func titleOf(title, externalID string) string {
	if title != "" {
		return title
	}
	return externalID
}

// chatTitles: a chat's display name, its title or the channel id.
func chatTitles(q db.Q) (map[string]string, error) {
	rows, err := q.Query(`select "id", "title", "external_id" from "chats"`)
	type row struct{ id, title, ext string }
	all, err := db.All(rows, err, func(s db.Scanner) (row, error) {
		var r row
		return r, s.Scan(&r.id, &r.title, &r.ext)
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(all))
	for _, r := range all {
		out[r.id] = titleOf(r.title, r.ext)
	}
	return out, nil
}

type chatItem struct {
	ID          string  `json:"id"`
	Channel     string  `json:"channel"`
	Title       string  `json:"title"`
	Kind        string  `json:"kind"`
	Allowed     bool    `json:"allowed"`
	ReplyMode   string  `json:"replyMode"`
	Ack         bool    `json:"ack"`
	AckEmoji    string  `json:"ackEmoji"`
	LastAt      int64   `json:"lastAt"`
	Preview     string  `json:"preview"`
	PreviewRole *string `json:"previewRole"`
}

// chatList is every chat, or the ones where picks (an agent's), newest first.
func chatList(q db.Q, where string, args ...any) ([]chatItem, error) {
	query := "select " + db.ChatCols + ` from "chats"`
	if where != "" {
		query += " where " + where
	}
	rows, err := q.Query(query+` order by coalesce("chats"."last_message_at", "chats"."created_at") desc`, args...)
	list, err := db.All(rows, err, db.ScanChat)
	if err != nil {
		return nil, err
	}
	out := make([]chatItem, 0, len(list))
	for _, c := range list {
		type last struct {
			text, role string
			at         int64
		}
		l, ok, err := db.One(q.QueryRow(`select "text", "role", "created_at" from "messages" where ("messages"."chat_id" = ? and "messages"."role" in (?, ?)) order by "messages"."created_at" desc limit ?`, c.ID, "user", "assistant", 1), func(s db.Scanner) (last, error) {
			var r last
			return r, s.Scan(&r.text, &r.role, &r.at)
		})
		if err != nil {
			return nil, err
		}
		item := chatItem{ID: c.ID, Channel: c.Channel, Title: titleOf(c.Title, c.ExternalID), Kind: c.Kind, Allowed: c.Allowed, ReplyMode: c.ReplyMode, Ack: c.Ack, AckEmoji: c.AckEmoji}
		switch {
		case ok:
			item.LastAt = l.at
			item.Preview = clip(l.text, 140)
			role := l.role
			item.PreviewRole = &role
		case c.LastMessageAt != nil:
			item.LastAt = *c.LastMessageAt
		default:
			item.LastAt = c.CreatedAt
		}
		out = append(out, item)
	}
	// Sorted by the time the list shows, so it never reads out of order when
	// lastMessageAt lags the newest message.
	sort.SliceStable(out, func(i, j int) bool { return out[i].LastAt > out[j].LastAt })
	return out, nil
}

type toolCallView struct {
	ID          string  `json:"id"`
	Tool        string  `json:"tool"`
	ConnectorID *string `json:"connectorId"`
	Class       string  `json:"class"`
	Status      string  `json:"status"`
	Ms          *int64  `json:"ms"`
	Args        string  `json:"args"`
	Result      *string `json:"result"`
}

// argsText is JSON.stringify(args, null, 2).slice(0, 2000), "" for null.
func argsText(raw db.RawJSON) string {
	if len(raw) == 0 {
		return ""
	}
	v, err := jsonx.Parse(raw)
	if err != nil || v == nil {
		return ""
	}
	return strx.Slice16(zod.Indent(v), 2000)
}

type transcriptChat struct {
	ID          string  `json:"id"`
	Channel     string  `json:"channel"`
	Title       string  `json:"title"`
	Kind        string  `json:"kind"`
	AgentID     *string `json:"agentId"`
	Allowed     bool    `json:"allowed"`
	ReplyMode   string  `json:"replyMode"`
	Ack         bool    `json:"ack"`
	AckEmoji    string  `json:"ackEmoji"`
	ConnectorID string  `json:"connectorId"`
	// Auto-save: on or off, retention in days (0 keeps), and what it holds now.
	SaveMedia     bool  `json:"saveMedia"`
	SaveMediaDays int64 `json:"saveMediaDays"`
	AutoSaved     int64 `json:"autoSaved"`
	AutoSavedSize int64 `json:"autoSavedSize"`
}

type transcriptMessage struct {
	ID        string         `json:"id"`
	Role      string         `json:"role"`
	Source    *string        `json:"source"`
	Sender    *string        `json:"sender"`
	Text      string         `json:"text"`
	Status    string         `json:"status"`
	CreatedAt int64          `json:"createdAt"`
	Tools     []toolCallView `json:"tools"`
	// Photos and files the run sent with send_media (assistant rows only).
	Media []sentMediaView `json:"media"`
	// "plain" on a notice sent as plain text; absent on messages.
	Format string `json:"format,omitempty"`
}

// sentMediaView is one media outbox row: what was sent, never the bytes.
type sentMediaView struct {
	ID       string  `json:"id"`
	Kind     string  `json:"kind"`
	MimeType string  `json:"mimeType"`
	Filename string  `json:"filename"`
	Size     int64   `json:"size"`
	Caption  string  `json:"caption"`
	Status   string  `json:"status"`
	Error    *string `json:"error"`
}

type transcriptApproval struct {
	ID          string  `json:"id"`
	Tool        string  `json:"tool"`
	Class       string  `json:"class"`
	ArgsPreview *string `json:"argsPreview"`
	ExpiresAt   int64   `json:"expiresAt"`
	// Why it asks: a tools.Reason* code, null on old rows.
	Reason *string `json:"reason"`
}

type transcriptView struct {
	Chat      transcriptChat       `json:"chat"`
	Messages  []transcriptMessage  `json:"messages"`
	Approvals []transcriptApproval `json:"approvals"`
}

const transcriptLimit = 150

// Outbox sources whose text reaches the chat with no messages row behind it:
// Palui's fixed texts ("Model lagi off", command replies, retry holds), plain
// reminders firing (reminders/scheduler.go) and proactive messages
// (proactive.OutboxSourcePrefix). The transcript shows them as notices.
const (
	noticeSource          = "system"
	reminderSourcePrefix  = "reminder:"
	proactiveSourcePrefix = "proactive:"
)

// noticeKind is a notice's transcript source: null for a fixed text,
// "reminder" or "proactive" for the others.
func noticeKind(source string) *string {
	var kind string
	switch {
	case strings.HasPrefix(source, reminderSourcePrefix):
		kind = "reminder"
	case strings.HasPrefix(source, proactiveSourcePrefix):
		kind = "proactive"
	default:
		return nil
	}
	return &kind
}

// transcriptNotices is the notices the chat got in the same span as msgs
// (oldest first): from the session's start, or from the oldest message shown
// when the limit cut the list or a message predates the session. Only rows on
// their way out or delivered: the web channel announces a send while the row
// is still `sending`, so a refresh then already finds it.
func transcriptNotices(q db.Q, chat db.Chat, msgs []db.Message) ([]transcriptMessage, error) {
	since := int64(0)
	if chat.SessionID != nil && *chat.SessionID != "" {
		s, ok, err := chats.GetSession(q, *chat.SessionID)
		if err != nil {
			return nil, err
		}
		if ok {
			since = s.CreatedAt
		}
	}
	if len(msgs) > 0 && (len(msgs) == transcriptLimit || msgs[0].CreatedAt < since) {
		since = msgs[0].CreatedAt
	}
	rows, err := q.Query("select "+db.OutboxCols+` from "outbox" where "outbox"."chat_id" = ? and ("outbox"."source" = ? or "outbox"."source" like ? or "outbox"."source" like ?) and "outbox"."status" in (?, ?) and "outbox"."created_at" >= ? order by "outbox"."created_at" desc, "outbox"."id" desc limit ?`,
		chat.ID, noticeSource, reminderSourcePrefix+"%", proactiveSourcePrefix+"%", "sending", "sent", since, transcriptLimit)
	sent, err := db.All(rows, err, db.ScanOutbox)
	if err != nil {
		return nil, err
	}
	out := make([]transcriptMessage, 0, len(sent))
	for i := len(sent) - 1; i >= 0; i-- {
		o := sent[i]
		if o.Payload.Text == "" {
			continue
		}
		// Delivered, so "handled" like a sent reply.
		format := ""
		if o.Payload.Format == "plain" {
			format = "plain"
		}
		out = append(out, transcriptMessage{ID: o.ID, Role: "system", Source: noticeKind(o.Source), Text: o.Payload.Text, Status: "handled", CreatedAt: o.CreatedAt, Tools: []toolCallView{}, Media: []sentMediaView{}, Format: format})
	}
	return out, nil
}

// mergeNotices puts the notices between the messages by time (a notice after
// the message it answers at the same millisecond), keeping the newest
// transcriptLimit items.
func mergeNotices(items, notices []transcriptMessage) []transcriptMessage {
	if len(notices) == 0 {
		return items
	}
	out := make([]transcriptMessage, 0, len(items)+len(notices))
	i, j := 0, 0
	for i < len(items) || j < len(notices) {
		if j == len(notices) || (i < len(items) && items[i].CreatedAt <= notices[j].CreatedAt) {
			out = append(out, items[i])
			i++
		} else {
			out = append(out, notices[j])
			j++
		}
	}
	if len(out) > transcriptLimit {
		out = out[len(out)-transcriptLimit:]
	}
	return out
}

// transcript is the chat's current session (or all of it when it has none),
// at most 150 messages and fixed notices, oldest first. nil when the chat doesn't exist.
func transcript(q db.Q, chatID string) (*transcriptView, error) {
	chat, ok, err := db.One(q.QueryRow("select "+db.ChatCols+` from "chats" where "chats"."id" = ?`, chatID), db.ScanChat)
	if err != nil || !ok {
		return nil, err
	}
	where := `"messages"."chat_id" = ?`
	args := []any{chatID}
	if chat.SessionID != nil && *chat.SessionID != "" {
		where = `("messages"."chat_id" = ? and "messages"."session_id" = ?)`
		args = append(args, *chat.SessionID)
	}
	args = append(args, "user", "assistant", transcriptLimit)
	rows, err := q.Query("select "+db.MessageCols+` from "messages" where (`+where+` and "messages"."role" in (?, ?)) order by "messages"."created_at" desc limit ?`, args...)
	msgs, err := db.All(rows, err, db.ScanMessage)
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	var runIDs []any
	seen := map[string]bool{}
	for _, m := range msgs {
		if m.RunID != nil && *m.RunID != "" && !seen[*m.RunID] {
			seen[*m.RunID] = true
			runIDs = append(runIDs, *m.RunID)
		}
	}
	byRun := map[string][]toolCallView{}
	if len(runIDs) > 0 {
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(runIDs)), ", ")
		rows, err := q.Query("select "+db.ToolCallCols+` from "tool_calls" where "tool_calls"."run_id" in (`+marks+`) order by "tool_calls"."created_at" asc`, runIDs...)
		calls, err := db.All(rows, err, db.ScanToolCall)
		if err != nil {
			return nil, err
		}
		for _, c := range calls {
			byRun[c.RunID] = append(byRun[c.RunID], toolCallView{ID: c.ID, Tool: c.Tool, ConnectorID: c.ConnectorID, Class: c.Class, Status: c.Status, Ms: c.Ms, Args: argsText(c.Args), Result: c.ResultPreview})
		}
	}
	mediaByRun := map[string][]sentMediaView{}
	if len(runIDs) > 0 {
		sources := make([]any, len(runIDs))
		for i, id := range runIDs {
			sources[i] = "media:" + id.(string)
		}
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(sources)), ", ")
		rows, err := q.Query("select "+db.OutboxCols+` from "outbox" where "outbox"."chat_id" = ? and "outbox"."source" in (`+marks+`) order by "outbox"."created_at" asc, "outbox"."id" asc`, append([]any{chatID}, sources...)...)
		sent, err := db.All(rows, err, db.ScanOutbox)
		if err != nil {
			return nil, err
		}
		for _, o := range sent {
			m := o.Payload.Media
			if m == nil {
				continue
			}
			run := strings.TrimPrefix(o.Source, "media:")
			mediaByRun[run] = append(mediaByRun[run], sentMediaView{ID: o.ID, Kind: m.Kind, MimeType: m.MimeType, Filename: m.Filename, Size: m.Size, Caption: o.Payload.Text, Status: o.Status, Error: o.Error})
		}
	}
	shown := map[string]bool{}
	items := make([]transcriptMessage, 0, len(msgs))
	for _, m := range msgs {
		tools := []toolCallView{}
		media := []sentMediaView{}
		if m.Role == "assistant" && m.RunID != nil && *m.RunID != "" && !shown[*m.RunID] {
			shown[*m.RunID] = true
			if list := byRun[*m.RunID]; list != nil {
				tools = list
			}
			if list := mediaByRun[*m.RunID]; list != nil {
				media = list
			}
		}
		// Inbound webhook events are stored as user messages; the UI shows them as events.
		var source *string
		if m.SenderID != nil && strings.HasPrefix(*m.SenderID, "hook:") {
			s := "hook"
			source = &s
		}
		// Someone other than the owner in a shared chat.
		var sender *string
		if m.Role == "user" && !m.FromOwner {
			s := "?"
			if m.SenderName != nil {
				s = *m.SenderName
			} else if m.SenderID != nil {
				s = *m.SenderID
			}
			sender = &s
		}
		items = append(items, transcriptMessage{ID: m.ID, Role: m.Role, Source: source, Sender: sender, Text: m.Text, Status: m.Status, CreatedAt: m.CreatedAt, Tools: tools, Media: media})
	}
	notices, err := transcriptNotices(q, chat, msgs)
	if err != nil {
		return nil, err
	}
	items = mergeNotices(items, notices)
	rows, err = q.Query("select "+db.ApprovalCols+` from "pending_approvals" where ("pending_approvals"."chat_id" = ? and "pending_approvals"."status" = ?) order by "pending_approvals"."created_at" asc`, chatID, "pending")
	pending, err := db.All(rows, err, db.ScanApproval)
	if err != nil {
		return nil, err
	}
	approvals := make([]transcriptApproval, 0, len(pending))
	for _, a := range pending {
		approvals = append(approvals, transcriptApproval{ID: a.ID, Tool: a.Tool, Class: a.ToolClass, ArgsPreview: a.ArgsPreview, ExpiresAt: a.ExpiresAt, Reason: a.Reason})
	}
	autoSaved, autoSize, err := attachments.AutoCount(q, chat.ID)
	if err != nil {
		return nil, err
	}
	return &transcriptView{
		Chat: transcriptChat{ID: chat.ID, Channel: chat.Channel, Title: titleOf(chat.Title, chat.ExternalID), Kind: chat.Kind, AgentID: chat.AgentID, Allowed: chat.Allowed, ReplyMode: chat.ReplyMode, Ack: chat.Ack, AckEmoji: chat.AckEmoji, ConnectorID: chat.ConnectorID,
			SaveMedia: chat.SaveMedia, SaveMediaDays: chat.SaveMediaDays, AutoSaved: autoSaved, AutoSavedSize: autoSize},
		Messages:  items,
		Approvals: approvals,
	}, nil
}
