// Package retention prunes history by age (PLAN 9): tool call arguments and
// results after 30 days, media bytes after 14 days, events after 90 days. It
// runs as a scheduler extension, at most once a day.
//
// It never touches what delivery still needs: outbox rows, reminders, pending
// messages (their turn hasn't read their media yet) and pending tool calls
// (an approval may still run them with their arguments).
package retention

import (
	"github.com/zakiego/palui/apps/server/internal/chat"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/events"
	"github.com/zakiego/palui/apps/server/internal/logx"
)

const (
	dayMs = 24 * 3600_000
	// ToolCallKeepMs: tool call arguments and results.
	ToolCallKeepMs = 30 * dayMs
	// MediaKeepMs: photo, voice note and file bytes in messages.
	MediaKeepMs = 14 * dayMs
	// EventKeepMs: the event log.
	EventKeepMs = events.DefaultRetentionMs
	// EveryMs: how often the prune runs.
	EveryMs = dayMs
	// Rows per statement, so a first prune of a big database doesn't hold
	// the write lock for long.
	batch = 1000
)

// Result is what one prune removed or cleared.
type Result struct {
	Events    int64
	ToolCalls int64
	Media     int64
}

// Total is the sum of the counts.
func (r Result) Total() int64 { return r.Events + r.ToolCalls + r.Media }

// Prune is one pass: events older than EventKeepMs go, tool calls older than
// ToolCallKeepMs lose their arguments and result, and messages older than
// MediaKeepMs lose their media bytes. It stops at the first error and returns
// what it did until then.
func Prune(q db.Q, now int64) (Result, error) {
	var r Result
	var err error
	if r.Events, err = pruneEvents(q, now-EventKeepMs); err != nil {
		return r, err
	}
	if r.ToolCalls, err = clearToolCalls(q, now-ToolCallKeepMs); err != nil {
		return r, err
	}
	n, err := chat.ClearMediaBefore(q, now-MediaKeepMs, batch)
	r.Media = int64(n)
	return r, err
}

func pruneEvents(q db.Q, cutoff int64) (int64, error) {
	return inBatches(func() (int64, error) {
		return db.Changes(q.Exec("DELETE FROM events WHERE id IN (SELECT id FROM events WHERE at < ? ORDER BY id LIMIT ?)", cutoff, batch))
	})
}

// clearToolCalls keeps each row (tool, class, status, timing) for the run
// history and drops its arguments and result. Pending calls keep theirs.
func clearToolCalls(q db.Q, cutoff int64) (int64, error) {
	return inBatches(func() (int64, error) {
		return db.Changes(q.Exec("UPDATE tool_calls SET args = NULL, result_preview = NULL WHERE rowid IN (SELECT rowid FROM tool_calls WHERE created_at < ? AND status <> 'pending' AND (args IS NOT NULL OR result_preview IS NOT NULL) LIMIT ?)", cutoff, batch))
	})
}

// inBatches runs one batch until it changes fewer than batch rows.
func inBatches(one func() (int64, error)) (int64, error) {
	var total int64
	for {
		n, err := one()
		total += n
		if err != nil || n < batch {
			return total, err
		}
	}
}

// Extension runs Prune from the scheduler's sweep, at most once per EveryMs.
type Extension struct {
	q    db.Q
	log  *logx.Logger
	last int64
}

func New(q db.Q, log *logx.Logger) *Extension {
	if log == nil {
		log = logx.Silent
	}
	return &Extension{q: q, log: log}
}

// Sweep prunes when the last prune is EveryMs old, and on the first sweep.
// A failed prune is logged and tried again on the next day's sweep.
func (e *Extension) Sweep(now int64) (int, error) {
	if e.last != 0 && now-e.last < EveryMs {
		return 0, nil
	}
	e.last = now
	r, err := Prune(e.q, now)
	if r.Total() > 0 {
		e.log.Info("pruned history past retention", logx.Fields{"events": r.Events, "tool_calls": r.ToolCalls, "media": r.Media})
	}
	if err != nil {
		e.log.Error("retention prune failed", logx.Fields{"error": err})
	}
	return 0, nil
}

// NextDue is never due: the scheduler's safety interval sweeps often enough.
func (e *Extension) NextDue() (int64, bool, error) { return 0, false, nil }
