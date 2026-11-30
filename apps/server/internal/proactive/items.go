package proactive

// One proactive message's own page (/app/proactive/<outboxId>): the owner
// opens it from the link at the bottom of the message and acts on each item
// on its own (done, pause, cancel, reopen) or leaves a note on it. The
// WhatsApp reply and Telegram button actions still act on the whole message
// (actions.go).

import (
	"errors"
	"strings"

	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/strx"
)

// MaxOwnerNoteChars caps the owner's note on one item (UTF-16 units).
const MaxOwnerNoteChars = 1000

// Item actions from the message page.
const (
	ItemDone   = "done"
	ItemPause  = "pause"
	ItemCancel = "cancel"
	ItemReopen = "reopen"
)

// MessageURL is the page for one proactive message, "" without an app URL.
func MessageURL(appURL, outboxID string) string {
	appURL = strings.TrimRight(strings.TrimSpace(appURL), "/")
	if appURL == "" || outboxID == "" {
		return ""
	}
	return appURL + "/app/proactive/" + outboxID
}

// withLink adds the message page's link under the text when the message
// carries an item. The text is cleaned and capped first, so the link is never
// cut off.
func withLink(text, url, lang string, list []db.Nudge) string {
	if url == "" {
		return text
	}
	items := false
	for _, n := range list {
		if n.Kind != KindSumMorning && n.Kind != KindSumEvening {
			items = true
			break
		}
	}
	if !items {
		return text
	}
	label := "Tandai selesai, tunda, batal, atau kasih catatan: "
	if lang == "en" {
		label = "Mark done, pause, cancel or add a note: "
	}
	return text + "\n\n" + label + url
}

// ItemText is an item's whole text for its page, where Label is short.
func ItemText(n db.Nudge) string {
	if t := MessageText(snapshotOf(n).Text); t != "" {
		return t
	}
	return Label(n)
}

// MessageNudges is the items one proactive message carried, summaries left
// out, in the order they were made.
func MessageNudges(q db.Q, outboxID string) ([]db.Nudge, error) {
	rows, err := q.Query("SELECT "+db.NudgeCols+" FROM nudges WHERE outbox_id = ? AND kind NOT IN (?, ?) ORDER BY created_at, id", outboxID, KindSumMorning, KindSumEvening)
	return db.All(rows, err, db.ScanNudge)
}

// ItemInput is one change to one item. Action "" changes only the note; Note
// nil leaves it, "" clears it.
type ItemInput struct {
	NudgeID string
	Action  string
	// Pause: "1h", "3h", "tomorrow", or Until (Unix ms).
	Preset string
	Until  int64
	Note   *string
}

// ErrItemGone is the refusal for an item that was pruned or never existed.
var ErrItemGone = bad("That item doesn't exist anymore")

// UpdateItem applies an item change at now and returns the item after it.
func UpdateItem(q db.Q, in ItemInput, now int64) (db.Nudge, error) {
	var out db.Nudge
	var noteAdded string
	err := q.Tx(func(tx db.Q) error {
		n, ok, err := GetNudge(tx, in.NudgeID)
		if err != nil {
			return err
		}
		if !ok || n.Kind == KindSumMorning || n.Kind == KindSumEvening {
			return ErrItemGone
		}
		switch in.Action {
		case "":
		case ItemDone, ItemCancel, ItemPause:
			switch n.Status {
			case StatusSent, StatusPending, StatusScheduled, StatusSnoozed:
			case StatusFiring:
				return bad("That item is being sent right now. Try again in a minute.")
			default:
				return bad("That item is already closed")
			}
			switch in.Action {
			case ItemDone:
				err = setStatus(tx, n.ID, StatusDone, "owner: done", now)
			case ItemCancel:
				err = setStatus(tx, n.ID, StatusDropped, "owner: cancelled", now)
			case ItemPause:
				var wake int64
				wake, err = pauseUntil(tx, in, now)
				if err == nil {
					_, err = tx.Exec("UPDATE nudges SET status = ?, wake_at = ?, reason = 'owner: snoozed', updated_at = ? WHERE id = ?", StatusSnoozed, wake, now, n.ID)
				}
			}
			if err != nil {
				return err
			}
		case ItemReopen:
			// Back to open: the next run sees it again and may close it.
			status := StatusPending
			if n.SentAt != nil {
				status = StatusSent
			}
			if n.Status == StatusFiring || n.Status == status {
				break
			}
			if _, err := tx.Exec("UPDATE nudges SET status = ?, wake_at = NULL, reason = 'owner: reopened', updated_at = ? WHERE id = ?", status, now, n.ID); err != nil {
				return err
			}
		default:
			return bad("Unknown action")
		}
		if in.Note != nil {
			note := strx.Trim(*in.Note)
			if strx.Len16(note) > MaxOwnerNoteChars {
				return bad("A note can be at most 1000 characters")
			}
			var cur string
			if n.OwnerNote != nil {
				cur = *n.OwnerNote
			}
			if note != cur {
				var v *string
				if note != "" {
					v = &note
					noteAdded = note
				}
				if _, err := tx.Exec("UPDATE nudges SET owner_note = ?, updated_at = ? WHERE id = ?", v, now, n.ID); err != nil {
					return err
				}
			}
		}
		out, _, err = GetNudge(tx, n.ID)
		if err != nil {
			return err
		}
		if noteAdded != "" {
			// The next runs read it as the owner's reply about this item.
			body := "About \"" + clip(Label(out), 80) + "\": " + noteAdded
			if _, err := AddNote(tx, out.AgentID, body, NoteSourceReply, 0, now); err != nil {
				var ce *ConfigError
				if !errors.As(err, &ce) {
					return err
				}
			}
		}
		if in.Action != "" || noteAdded != "" {
			if _, err := tx.Exec("UPDATE agent_proactive SET next_tick_at = ? WHERE agent_id = ? AND enabled = 1 AND paused_reason IS NULL", now, out.AgentID); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

func pauseUntil(q db.Q, in ItemInput, now int64) (int64, error) {
	if in.Until > 0 {
		if in.Until <= now {
			return 0, bad("Pick a time in the future")
		}
		if in.Until > now+30*dayMs {
			return 0, bad("Pause for at most 30 days")
		}
		return in.Until, nil
	}
	switch in.Preset {
	case "1h", "3h", "tomorrow":
	default:
		return 0, bad("Pick how long to pause")
	}
	tz, err := settings.Timezone(q)
	if err != nil || tz == "" {
		tz = "UTC"
	}
	return snoozeUntil(in.Preset, tz, now), nil
}
