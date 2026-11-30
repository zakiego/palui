package proactive_test

import (
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/proactive"
	tu "github.com/zakiego/palui/apps/server/internal/testutil"
)

func withAppURL(w *world) *world {
	w.e = proactive.New(proactive.Options{DB: w.d, Clock: func() int64 { return w.now }, Tools: w.tools, Models: host{w.model}, Serial: true, AppURL: "https://palui.example.com/"})
	return w
}

func TestTheMessageLinksToItsPage(t *testing.T) {
	w := withAppURL(newWorld(t, nil))
	w.answer(`{"items":[{"key":"wa:1:a","text":"Bu Diana belum dibalas."}],"message":"1. Bu Diana belum dibalas."}`)
	w.sweep()
	out := w.outbox()
	if len(out) != 1 {
		t.Fatalf("%+v", out)
	}
	want := "1. Bu Diana belum dibalas.\n\nTandai selesai, tunda, batal, atau kasih catatan: https://palui.example.com/app/proactive/" + out[0].ID
	if out[0].Payload.Text != want {
		t.Fatalf("%q", out[0].Payload.Text)
	}
	if n := w.nudge("wa:1:a"); n.OutboxID == nil || *n.OutboxID != out[0].ID {
		t.Fatalf("%+v", n)
	}
	list, err := proactive.MessageNudges(w.d, out[0].ID)
	tu.Must(t, err)
	if len(list) != 1 || list[0].Key != "wa:1:a" {
		t.Fatalf("%+v", list)
	}
}

func TestALongMessageKeepsItsLink(t *testing.T) {
	w := withAppURL(newWorld(t, nil))
	w.answer(`{"items":[{"key":"wa:1:a","text":"x"}],"message":"` + strings.Repeat("y", 2000) + `"}`)
	w.sweep()
	text := w.outbox()[0].Payload.Text
	if !strings.HasSuffix(text, "/app/proactive/"+w.outbox()[0].ID) {
		t.Fatalf("%q", text[len(text)-80:])
	}
}

func TestEachItemIsActedOnByItself(t *testing.T) {
	w := newWorld(t, nil)
	w.answer(`{"items":[{"key":"wa:1:a","text":"Bu Diana belum dibalas."},{"key":"wa:2:b","text":"Pak Budi nanya harga."},{"key":"wa:3:c","text":"Lim nanya helm."}]}`)
	w.sweep()
	a, b, c := w.nudge("wa:1:a"), w.nudge("wa:2:b"), w.nudge("wa:3:c")

	n, err := proactive.UpdateItem(w.d, proactive.ItemInput{NudgeID: a.ID, Action: proactive.ItemDone}, w.now)
	tu.Must(t, err)
	if n.Status != proactive.StatusDone || w.nudge("wa:2:b").Status != proactive.StatusSent {
		t.Fatal("done closes only that item")
	}
	n, err = proactive.UpdateItem(w.d, proactive.ItemInput{NudgeID: b.ID, Action: proactive.ItemPause, Preset: "3h"}, w.now)
	tu.Must(t, err)
	if n.Status != proactive.StatusSnoozed || *n.WakeAt != w.now+3*HOUR {
		t.Fatalf("%+v", n)
	}
	note := "Udah aku telpon, dia mau survei Sabtu."
	n, err = proactive.UpdateItem(w.d, proactive.ItemInput{NudgeID: c.ID, Action: proactive.ItemCancel, Note: &note}, w.now)
	tu.Must(t, err)
	if n.Status != proactive.StatusDropped || n.OwnerNote == nil || *n.OwnerNote != note {
		t.Fatalf("%+v", n)
	}
	notes, err := proactive.Notes(w.d, w.agent.ID, w.now)
	tu.Must(t, err)
	if len(notes) != 1 || notes[0].Source != proactive.NoteSourceReply || !strings.Contains(notes[0].Text, note) || !strings.Contains(notes[0].Text, "Lim nanya helm.") {
		t.Fatalf("the note reaches the next runs: %+v", notes)
	}
	// A cancelled key is never raised again.
	w.answer(`{"items":[{"key":"wa:3:c","text":"Lim nanya helm lagi."}]}`)
	w.at(w.now + 2*HOUR).sweep()
	if w.nudge("wa:3:c").Status != proactive.StatusDropped || len(w.outbox()) != 1 {
		t.Fatal("cancelled stays cancelled")
	}
	// Closed items refuse another action but can be reopened.
	if _, err := proactive.UpdateItem(w.d, proactive.ItemInput{NudgeID: a.ID, Action: proactive.ItemCancel}, w.now); err == nil {
		t.Fatal("done is closed")
	}
	n, err = proactive.UpdateItem(w.d, proactive.ItemInput{NudgeID: a.ID, Action: proactive.ItemReopen}, w.now)
	tu.Must(t, err)
	if n.Status != proactive.StatusSent {
		t.Fatalf("%+v", n)
	}
	// Clearing the note.
	empty := ""
	n, err = proactive.UpdateItem(w.d, proactive.ItemInput{NudgeID: c.ID, Note: &empty}, w.now)
	tu.Must(t, err)
	if n.OwnerNote != nil {
		t.Fatalf("%+v", n)
	}
}

func TestPauseNeedsAFutureTime(t *testing.T) {
	w := newWorld(t, nil)
	w.answer(`{"items":[{"key":"wa:1:a","text":"x"}]}`)
	w.sweep()
	id := w.nudge("wa:1:a").ID
	for _, in := range []proactive.ItemInput{
		{NudgeID: id, Action: proactive.ItemPause},
		{NudgeID: id, Action: proactive.ItemPause, Until: w.now - MIN},
		{NudgeID: id, Action: proactive.ItemPause, Until: w.now + 31*24*HOUR},
		{NudgeID: "ndg_nope", Action: proactive.ItemDone},
	} {
		if _, err := proactive.UpdateItem(w.d, in, w.now); err == nil {
			t.Fatalf("%+v passed", in)
		}
	}
	n, err := proactive.UpdateItem(w.d, proactive.ItemInput{NudgeID: id, Action: proactive.ItemPause, Until: w.now + 5*HOUR}, w.now)
	tu.Must(t, err)
	if *n.WakeAt != w.now+5*HOUR {
		t.Fatalf("%+v", n)
	}
	// The pause ends: it comes back and goes out again.
	w.at(w.now + 5*HOUR + MIN).sweep()
	if s := w.nudge("wa:1:a").Status; s != proactive.StatusSent || len(w.outbox()) != 2 {
		t.Fatalf("status %s, %d messages", s, len(w.outbox()))
	}
}
