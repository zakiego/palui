package chat_test

// Who the agent can @mention in a WhatsApp group (ADR 0002). Fake names and
// numbers only.

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/chat"
	"github.com/zakiego/palui/apps/server/internal/chats"
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/testutil"
)

const (
	lidAni  = "100000000000001@lid"
	lidBudi = "100000000000002@lid"
	lidCita = "100000000000004@lid"
)

func addSender(t *testing.T, q db.Q, chatID, id, senderID, name string, at int64) {
	t.Helper()
	_, err := q.Exec("INSERT INTO messages (id, chat_id, role, content, text, sender_id, sender_name, from_owner, status, created_at) VALUES (?, ?, 'user', '{}', 'hi', ?, ?, 0, 'handled', ?)", id, chatID, senderID, name, at)
	testutil.Must(t, err)
}

func TestMentionsFor(t *testing.T) {
	t.Run("lists people in the group by the name they last wrote under, newest writer first", func(t *testing.T) {
		w := audienceSetup(t, true)
		g := w.chat(t, "whatsapp", waGroup, "group")
		// A LID group: participants are LIDs, one also known by phone.
		w.wa.Participants = map[string][]connectors.Participant{waGroup: {
			{ExternalID: lidAni, AltID: waAni},
			{ExternalID: lidBudi},
			{ExternalID: lidCita},
		}}
		addSender(t, w.h.DB, g.ID, "m1", lidAni, "Ani Old", 1)
		addSender(t, w.h.DB, g.ID, "m2", lidBudi, "Budi [Owner]", 2)
		addSender(t, w.h.DB, g.ID, "m3", lidAni, "Ani", 3)
		// Wrote under the phone JID: still matched to the LID participant, once.
		addSender(t, w.h.DB, g.ID, "m4", waAni, "Ani Phone", 0)
		// Left the group: never listed.
		addSender(t, w.h.DB, g.ID, "m5", "100000000000003@lid", "Gone", 4)
		got, err := chat.MentionsFor(w.h.Engine.Ctx, g)
		testutil.Must(t, err)
		eq(t, fmt.Sprint(got.People), fmt.Sprint([]chat.MentionTarget{
			{Name: "Ani", Token: "100000000000001"},
			{Name: "Budi Owner", Token: "100000000000002"},
		}))
	})

	// rpt_0mx4s7fok05on608kgv: in a new group the owner asked the agent to
	// tag Eva, then tagged her himself, and the agent still said only the
	// owner was on its list, since Eva hadn't written there yet.
	t.Run("someone who hasn't written yet is listed by their DM title or contact name", func(t *testing.T) {
		w := audienceSetup(t, true)
		g := w.chat(t, "whatsapp", waGroup, "group")
		w.wa.Participants = map[string][]connectors.Participant{waGroup: {
			{ExternalID: lidAni, AltID: waAni},
			{ExternalID: lidBudi, Name: "Budi Contact"},
			{ExternalID: lidCita},
		}}
		need(chats.Ensure(w.h.DB, chats.EnsureInput{Channel: "whatsapp", ExternalID: waAni, Title: "Ani DM", Kind: "dm"}, 1))
		// A DM with someone outside the group never shows.
		need(chats.Ensure(w.h.DB, chats.EnsureInput{Channel: "whatsapp", ExternalID: "100000000000009@lid", Title: "Stranger", Kind: "dm"}, 1))
		got, err := chat.MentionsFor(w.h.Engine.Ctx, g)
		testutil.Must(t, err)
		eq(t, fmt.Sprint(got.People), fmt.Sprint([]chat.MentionTarget{
			{Name: "Ani DM", Token: "100000000000001"},
			{Name: "Budi Contact", Token: "100000000000002"},
		}))
	})

	t.Run("someone the owner mentioned is listed, even with no name", func(t *testing.T) {
		w := audienceSetup(t, true)
		g := w.chat(t, "whatsapp", waGroup, "group")
		w.wa.Participants = map[string][]connectors.Participant{waGroup: {
			{ExternalID: lidAni},
			{ExternalID: lidCita},
		}}
		mention := func(id string, fromOwner int, text string) {
			_, err := w.h.DB.Exec("INSERT INTO messages (id, chat_id, role, content, text, sender_id, sender_name, from_owner, status, created_at) VALUES (?, ?, 'user', '{}', ?, ?, 'X', ?, 'handled', 5)", id, g.ID, text, waOwnerLID, fromOwner)
			testutil.Must(t, err)
		}
		mention("o1", 1, "@100000000000004 ini nomornya")
		// Not in the group: never listed, even when the owner mentions them.
		mention("o2", 1, "@100000000000009 juga")
		got, err := chat.MentionsFor(w.h.Engine.Ctx, g)
		testutil.Must(t, err)
		eq(t, len(got.People), 1)
		eq(t, got.People[0].Token, "100000000000004")
		contains(t, got.People[0].Name, "the owner mentioned them")
	})

	t.Run("a member's mention of an unnamed id doesn't list them", func(t *testing.T) {
		w := audienceSetup(t, true)
		g := w.chat(t, "whatsapp", waGroup, "group")
		w.wa.Participants = map[string][]connectors.Participant{waGroup: {{ExternalID: lidCita}}}
		_, err := w.h.DB.Exec("INSERT INTO messages (id, chat_id, role, content, text, sender_id, sender_name, from_owner, status, created_at) VALUES ('m1', ?, 'user', '{}', '@100000000000004', ?, '', 0, 'handled', 5)", g.ID, lidAni)
		testutil.Must(t, err)
		got, err := chat.MentionsFor(w.h.Engine.Ctx, g)
		testutil.Must(t, err)
		eq(t, len(got.People), 0)
	})

	t.Run("someone who left is no longer listed", func(t *testing.T) {
		w := audienceSetup(t, true)
		g := w.chat(t, "whatsapp", waGroup, "group")
		w.wa.Participants = map[string][]connectors.Participant{waGroup: {{ExternalID: lidAni, Name: "Ani"}, {ExternalID: lidBudi, Name: "Budi"}}}
		addSender(t, w.h.DB, g.ID, "m1", lidBudi, "Budi", 1)
		got, err := chat.MentionsFor(w.h.Engine.Ctx, g)
		testutil.Must(t, err)
		eq(t, len(got.People), 2)
		w.wa.Participants = map[string][]connectors.Participant{waGroup: {{ExternalID: lidAni, Name: "Ani"}}}
		got, err = chat.MentionsFor(w.h.Engine.Ctx, g)
		testutil.Must(t, err)
		eq(t, fmt.Sprint(got.People), fmt.Sprint([]chat.MentionTarget{{Name: "Ani", Token: "100000000000001"}}))
	})

	t.Run("a group whose list can't be read gets nobody", func(t *testing.T) {
		w := audienceSetup(t, true)
		g := w.chat(t, "whatsapp", waGroup, "group")
		addSender(t, w.h.DB, g.ID, "m1", lidAni, "Ani", 1)
		w.wa.ParticipantsErr = errors.New("not connected")
		got, err := chat.MentionsFor(w.h.Engine.Ctx, g)
		testutil.Must(t, err)
		eq(t, got != nil && len(got.People) == 0, true)
	})

	t.Run("DMs and other channels have no mention list", func(t *testing.T) {
		w := audienceSetup(t, true)
		for _, c := range []db.Chat{w.chat(t, "whatsapp", waAni, "dm"), w.chat(t, "telegram", "-1001", "group")} {
			got, err := chat.MentionsFor(w.h.Engine.Ctx, c)
			testutil.Must(t, err)
			eq(t, got == nil, true)
		}
	})
}

func TestMentionTargetsCap(t *testing.T) {
	var people []connectors.Participant
	src := chat.MentionSources{Writers: map[string]string{}}
	for i := 0; i < chat.MaxMentionPeople+5; i++ {
		id := fmt.Sprintf("1000000000%05d@lid", i)
		people = append(people, connectors.Participant{ExternalID: id, Name: "Contact"})
		if i%2 == 0 {
			src.Writers[id] = "Person"
			src.WriterOrder = append(src.WriterOrder, id)
		}
	}
	got := chat.MentionTargets(people, src)
	eq(t, len(got), chat.MaxMentionPeople)
	// Writers come first.
	eq(t, got[0].Name, "Person")
	eq(t, got[len(src.WriterOrder)].Name, "Contact")
}

// rpt_0mwrwosczfzc3p58slq: asked whether it could tag people in a WhatsApp
// group, the agent said it could only write names as plain text. The prompt
// now says it can mention, how, and whom.
func TestSystemPromptMentions(t *testing.T) {
	base := chat.SystemInput{Persona: "p", Channel: "whatsapp", Chat: &chat.SystemChat{ID: "chat_1", ExternalID: waGroup, Kind: "group"}}

	people := &chat.MentionInfo{People: []chat.MentionTarget{{Name: "Ani", Token: "100000000000001"}, {Name: "Budi", Token: "100000000000002"}}}
	with := base
	with.Mentions = people
	got := chat.BuildSystem(with)
	for _, want := range []string{
		"You can @mention people in this group",
		"mention list in the [Palui context] block",
		"At most 10 people per message",
		"never make up an id",
		"haven't written here yet",
		"ask who they mean instead of guessing",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("system prompt lacks %q:\n%s", want, got)
		}
	}
	turn := chat.BuildTurnContext(chat.TurnContextInput{Now: testutil.NOW, TZ: "Asia/Makassar", Mentions: people})
	contains(t, turn, "Ani: @100000000000001; Budi: @100000000000002.")

	empty := chat.BuildTurnContext(chat.TurnContextInput{Now: testutil.NOW, TZ: "Asia/Makassar", Mentions: &chat.MentionInfo{}})
	contains(t, empty, "Right now nobody can be mentioned")

	if got := chat.BuildSystem(base); strings.Contains(got, "@mention people") {
		t.Fatalf("mention text outside a WhatsApp group:\n%s", got)
	}
	notContains(t, chat.BuildTurnContext(chat.TurnContextInput{Now: testutil.NOW, TZ: "Asia/Makassar"}), "mention")
}

// The list follows the latest writers and a member lookup that can time out,
// so it changes between turns. In the system prompt each change cost the
// whole cached history after it; there, only whether the chat can mention
// shows (prompt cache audit, 2026-12-01).
func TestMentionListLeavesTheSystemPromptStable(t *testing.T) {
	base := chat.SystemInput{Persona: "p", Channel: "whatsapp", Chat: &chat.SystemChat{ID: "chat_1", ExternalID: waGroup, Kind: "group"}}
	var systems []string
	for _, m := range []*chat.MentionInfo{
		{People: []chat.MentionTarget{{Name: "Ani", Token: "100000000000001"}, {Name: "Budi", Token: "100000000000002"}}},
		{People: []chat.MentionTarget{{Name: "Budi", Token: "100000000000002"}, {Name: "Ani", Token: "100000000000001"}}},
		{},
	} {
		in := base
		in.Mentions = m
		systems = append(systems, chat.BuildSystem(in))
	}
	eq(t, systems[1], systems[0])
	eq(t, systems[2], systems[0])
}
