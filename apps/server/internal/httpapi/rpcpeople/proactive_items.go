package rpcpeople

// One proactive message's page (/app/proactive/<outboxId>), opened from the
// link under the message: what it said, and each item it carried with its own
// actions (done, pause, cancel, reopen) and the owner's note.

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/zakiego/palui/apps/server/internal/agents"
	"github.com/zakiego/palui/apps/server/internal/chats"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/httpapi"
	"github.com/zakiego/palui/apps/server/internal/proactive"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/zod"
)

type proactiveItem struct {
	ID        string  `json:"id"`
	Subject   string  `json:"subject"`
	Status    string  `json:"status"`
	Text      string  `json:"text"`
	Reason    *string `json:"reason"`
	OwnerNote *string `json:"ownerNote"`
	SentAt    *int64  `json:"sentAt"`
	WakeAt    *int64  `json:"wakeAt"`
	UpdatedAt int64   `json:"updatedAt"`
}

type proactiveMessageAgent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type proactiveMessage struct {
	ID        string                 `json:"id"`
	Text      string                 `json:"text"`
	Channel   string                 `json:"channel"`
	ChatTitle string                 `json:"chatTitle"`
	CreatedAt int64                  `json:"createdAt"`
	SentAt    *int64                 `json:"sentAt"`
	Agent     *proactiveMessageAgent `json:"agent"`
}

type proactiveMessageView struct {
	// Nil when the message is gone (pruned) or isn't a proactive one.
	Message  *proactiveMessage `json:"message"`
	Items    []proactiveItem   `json:"items"`
	Timezone string            `json:"timezone"`
}

var outboxIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,100}$`)

func init() {
	httpapi.Register(httpapi.Handler{
		Name: "getProactiveMessageFn", Method: http.MethodGet, Guard: httpapi.User,
		Input: zod.Object(zod.F("id", zod.String().Min(1).Max(100))),
		Fn: func(c *httpapi.Call) (any, error) {
			id, _ := c.Obj().Get("id")
			return proactiveMessageFor(c.DB(), id.(string))
		},
	})
	httpapi.Register(httpapi.Handler{
		Name: "updateProactiveItemFn", Method: http.MethodPost, Guard: httpapi.Writer,
		Input: zod.Object(
			zod.F("id", zod.String().Min(1).Max(100)),
			zod.F("action", zod.Enum(proactive.ItemDone, proactive.ItemPause, proactive.ItemCancel, proactive.ItemReopen).Optional()),
			zod.F("preset", zod.Enum("1h", "3h", "tomorrow").Optional()),
			zod.F("until", zod.Int().Min(0).Optional()),
			zod.F("note", zod.String().Max(4000).Optional()),
		),
		Fn: func(c *httpapi.Call) (any, error) {
			var in struct {
				ID     string  `json:"id"`
				Action string  `json:"action"`
				Preset string  `json:"preset"`
				Until  int64   `json:"until"`
				Note   *string `json:"note"`
			}
			if err := c.Decode(&in); err != nil {
				return nil, err
			}
			q := c.DB()
			n, err := proactive.UpdateItem(q, proactive.ItemInput{NudgeID: in.ID, Action: in.Action, Preset: in.Preset, Until: in.Until, Note: in.Note}, c.Now())
			if err != nil {
				return nil, failConfig(err)
			}
			if n.OutboxID == nil {
				return proactiveMessageView{Items: []proactiveItem{itemOf(n)}, Timezone: timezoneOf(q)}, nil
			}
			return proactiveMessageFor(q, *n.OutboxID)
		},
	})
}

func itemOf(n db.Nudge) proactiveItem {
	return proactiveItem{ID: n.ID, Subject: n.Subject, Status: n.Status, Text: proactive.ItemText(n), Reason: n.Reason, OwnerNote: n.OwnerNote, SentAt: n.SentAt, WakeAt: n.WakeAt, UpdatedAt: n.UpdatedAt}
}

func timezoneOf(q db.Q) string {
	tz, err := settings.Timezone(q)
	if err != nil || tz == "" {
		return "UTC"
	}
	return tz
}

func proactiveMessageFor(q db.Q, id string) (proactiveMessageView, error) {
	v := proactiveMessageView{Items: []proactiveItem{}, Timezone: timezoneOf(q)}
	if !outboxIDRe.MatchString(id) {
		return v, nil
	}
	row, ok, err := db.One(q.QueryRow("SELECT "+db.OutboxCols+" FROM outbox WHERE id = ? AND source LIKE ?", id, proactive.OutboxSourcePrefix+"%"), db.ScanOutbox)
	if err != nil {
		return v, err
	}
	list, err := proactive.MessageNudges(q, id)
	if err != nil {
		return v, err
	}
	for _, n := range list {
		v.Items = append(v.Items, itemOf(n))
	}
	if !ok {
		// The outbox row is pruned before its items: still show those.
		if len(list) == 0 {
			return v, nil
		}
		v.Message = &proactiveMessage{ID: id, CreatedAt: list[0].CreatedAt, SentAt: list[0].SentAt}
		return v, agentOf(q, list[0].AgentID, v.Message)
	}
	m := &proactiveMessage{ID: row.ID, Text: row.Payload.Text, Channel: row.Channel, CreatedAt: row.CreatedAt, SentAt: row.SentAt}
	if chat, found, err := chats.Get(q, row.ChatID); err != nil {
		return v, err
	} else if found {
		m.ChatTitle = chat.Title
	}
	v.Message = m
	return v, agentOf(q, strings.TrimPrefix(row.Source, proactive.OutboxSourcePrefix), m)
}

func agentOf(q db.Q, agentID string, m *proactiveMessage) error {
	a, found, err := agents.Get(q, agentID)
	if err != nil || !found {
		return err
	}
	m.Agent = &proactiveMessageAgent{ID: a.ID, Name: a.Name, Slug: a.Slug}
	return nil
}
