package chat_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/chat"
	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/models"
)

// rpt_0mx7hxk7lsiqw1324y9 (INFO PANJARATAN, 2026-12-03): WhatsApp handed one
// photo with a mention to the client three times under the same key id (at
// :02, then twice at :18). Each copy became its own row and its own turn, so
// the group got three answers.

func userRows(t *testing.T, h *agentWorld, channelMsgID string) int {
	t.Helper()
	return count(t, h.DB, "messages WHERE role = 'user' AND channel_msg_id = ?", channelMsgID)
}

func messageRuns(t *testing.T, h *agentWorld) int {
	t.Helper()
	return count(t, h.DB, "runs WHERE trigger = 'message'")
}

func TestDuplicateInbound(t *testing.T) {
	mention := func(id string) []func(*connectors.InboundMessage) {
		return []func(*connectors.InboundMessage){withID(id), withMedia(photo(photoA))}
	}

	t.Run("the same group message twice in the same tick is stored and answered once", func(t *testing.T) {
		h := setUpGroup(t, models.Say("rupiah melemah"), models.Say("dua kali"))
		runs, replies := messageRuns(t, h), len(outboxRows(t, h.DB))
		var wg sync.WaitGroup
		for range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				h.guest("@bot artinya apa", mention("ACA386")...)
			}()
		}
		wg.Wait()
		h.Engine.Idle()
		eq(t, userRows(t, h, "ACA386"), 1)
		eq(t, messageRuns(t, h)-runs, 1)
		eq(t, len(outboxRows(t, h.DB))-replies, 1)
	})

	t.Run("the same message again seconds later, while its turn runs, is dropped", func(t *testing.T) {
		h := setUpGroup(t, models.Say("rupiah melemah"), models.Say("dua kali"), models.Say("tiga kali"))
		runs, replies := messageRuns(t, h), len(outboxRows(t, h.DB))
		first := h.guest("@bot artinya apa", mention("ACA386")...)
		if first == nil {
			t.Fatal("the first copy was not routed")
		}
		// The re-sent copies (16 s later in the report) come before the reply.
		h.Clock.Set(h.Clock.Now() + 16_000)
		if r := h.guest("@bot artinya apa", mention("ACA386")...); r != nil {
			t.Fatalf("second copy routed: %+v", r)
		}
		if r := h.guest("@bot artinya apa", mention("ACA386")...); r != nil {
			t.Fatalf("third copy routed: %+v", r)
		}
		h.Engine.Idle()
		eq(t, userRows(t, h, "ACA386"), 1)
		eq(t, messageRuns(t, h)-runs, 1)
		eq(t, len(outboxRows(t, h.DB))-replies, 1)
	})

	t.Run("a replay after the reply went out (reconnect, restart) is dropped", func(t *testing.T) {
		h := setUpGroup(t, models.Say("rupiah melemah"), models.Say("lagi"))
		runs, replies := messageRuns(t, h), len(outboxRows(t, h.DB))
		h.guest("@bot artinya apa", mention("ACA386")...)
		h.Engine.Idle()
		h.Clock.Set(h.Clock.Now() + 12*60_000)
		if r := h.guest("@bot artinya apa", mention("ACA386")...); r != nil {
			t.Fatalf("replay routed: %+v", r)
		}
		h.Engine.Idle()
		if n := need(h.Engine.ReplayPending()); n != 0 {
			t.Fatalf("%d rows pending after the replay", n)
		}
		eq(t, userRows(t, h, "ACA386"), 1)
		eq(t, messageRuns(t, h)-runs, 1)
		eq(t, len(outboxRows(t, h.DB))-replies, 1)
	})

	t.Run("a second message with the same text but its own id gets its own reply", func(t *testing.T) {
		h := setUpGroup(t, models.Say("satu"), models.Say("dua"))
		runs, replies := messageRuns(t, h), len(outboxRows(t, h.DB))
		h.guest("@bot artinya apa", mention("ID-1")...)
		h.Engine.Idle()
		h.guest("@bot artinya apa", mention("ID-2")...)
		h.Engine.Idle()
		eq(t, userRows(t, h, "ID-1"), 1)
		eq(t, userRows(t, h, "ID-2"), 1)
		eq(t, messageRuns(t, h)-runs, 2)
		eq(t, len(outboxRows(t, h.DB))-replies, 2)
	})

	t.Run("the same id in another chat is another message", func(t *testing.T) {
		h := setUpGroup(t, models.Say("grup"), models.Say("dm"))
		h.guest("@bot halo", withID("SAME"))
		h.Engine.Idle()
		h.send("halo", withID("SAME"))
		h.Engine.Idle()
		eq(t, userRows(t, h, "SAME"), 2)
	})

	t.Run("a DM delivered twice is answered once", func(t *testing.T) {
		h := basic(t, []models.Step{models.Say("halo juga"), models.Say("lagi")}, extra{})
		h.send("halo", withID("DM-1"))
		h.Engine.Idle()
		if r := h.send("halo", withID("DM-1")); r != nil {
			t.Fatalf("duplicate routed: %+v", r)
		}
		h.Engine.Idle()
		eq(t, count(t, h.DB, "messages WHERE role = 'user' AND channel_msg_id = 'DM-1'"), 1)
		eq(t, len(allRuns(t, h.DB)), 1)
		eq(t, len(outboxTexts(t, h.DB)), 1)
	})
}

func TestWriteInboundDuplicate(t *testing.T) {
	stub := connectors.InboundMedia{Kind: "image", MimeType: "image/jpeg"}
	msg := func(media connectors.InboundMedia) connectors.InboundMessage {
		return tgMsg("@bot ini apa", withID("IMG-1"), withMedia(media))
	}

	t.Run("a copy that has the photo's bytes fills in a first copy that didn't", func(t *testing.T) {
		h := basic(t, nil, extra{})
		_, first, err := chat.WriteInbound(h.DB, msg(stub), 1, true)
		if err != nil {
			t.Fatal(err)
		}
		_, again, err := chat.WriteInbound(h.DB, msg(photo(photoA)), 2, true)
		if !errors.Is(err, chat.ErrDuplicateInbound) {
			t.Fatalf("err = %v", err)
		}
		eq(t, again.ID, first.ID)
		got := chat.ParseContent(messageByID(t, h.DB, first.ID).Content)
		if len(got.Media) != 1 || got.Media[0].Data == nil || *got.Media[0].Data != photoA {
			t.Fatalf("media %+v", got.Media)
		}
	})

	t.Run("a copy never overwrites bytes the row already has", func(t *testing.T) {
		h := basic(t, nil, extra{})
		_, first, _ := chat.WriteInbound(h.DB, msg(photo(photoA)), 1, true)
		_, _, err := chat.WriteInbound(h.DB, msg(photo(photoB)), 2, true)
		if !errors.Is(err, chat.ErrDuplicateInbound) {
			t.Fatalf("err = %v", err)
		}
		got := chat.ParseContent(messageByID(t, h.DB, first.ID).Content)
		eq(t, *got.Media[0].Data, photoA)
	})

	t.Run("a message without a channel id is never treated as a copy", func(t *testing.T) {
		h := basic(t, nil, extra{})
		for i := range 2 {
			m := tgMsg("tombol", withID(""))
			if _, _, err := chat.WriteInbound(h.DB, m, int64(i+1), true); err != nil {
				t.Fatal(err)
			}
		}
		eq(t, count(t, h.DB, "messages WHERE role = 'user' AND channel_msg_id IS NULL"), 2)
	})
}
