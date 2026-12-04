package whatsapp

// call_owner: the agent rings the owner's own WhatsApp number and speaks a
// message (text to speech from a connector that can Speak, today the voice
// connector). Calls go through github.com/zakiego/go-whatsapp-call, which is
// unofficial: WhatsApp has no calling API, so a WhatsApp update can break it.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	wacall "github.com/zakiego/go-whatsapp-call/call"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"

	"github.com/zakiego/palui/apps/server/internal/connectors"
	"github.com/zakiego/palui/apps/server/internal/connectors/kit"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/owner"
	"github.com/zakiego/palui/apps/server/internal/zod"
)

// MaxCallText caps what one call says, so a call stays short.
const MaxCallText = 600

// callLeadIn is the pause after the owner answers, filled with a soft
// loading sound, so the phone is at their ear before the message starts.
const callLeadIn = 3 * time.Second

// clientSocket is a Socket that can hand out its whatsmeow client (the real
// one can; test fakes can't, and then calling is unavailable).
type clientSocket interface {
	Client() *whatsmeow.Client
}

// Client is the whatsmeow client, for features the Socket interface doesn't
// cover (voice calls).
func (s *meowSocket) Client() *whatsmeow.Client { return s.cli }

var callInput = zod.Object(
	zod.F("text", zod.String().Trim().Min(1).Max(MaxCallText).Describe("What to say when the owner picks up, in the language they use with you. Short and spoken, not markdown.")),
)

const callDescription = "Call the owner on WhatsApp and say a short message out loud (text to speech). Use it only when the owner asks you to call them, or when something they asked to be called about happens. It rings only the owner's own number. When they answer they hear a soft tone for about 3 seconds, then the message, then a closing chime, and the call hangs up by itself. It returns right away while the phone rings; don't send the same message as text too. Don't call for routine replies."

// tools is the WhatsApp connector's tool set: call_owner, in turns the owner
// stands behind. A turn only guests or members started never gets it, so
// nobody else can make the agent ring the owner's phone.
func (w *wa) tools(ctx context.Context, turn connectors.TurnInfo) (*connectors.ToolSet, error) {
	set := connectors.NewToolSet()
	if w.o.ReadOnly || !turn.OwnerAsked() {
		return set, nil
	}
	set.Set("call_owner", connectors.PaluiTool{
		Class: "write",
		Data:  connectors.DataNone,
		Title: "Call the owner",
		Tool: kit.Tool(callDescription, callInput, func(ctx context.Context, in kit.Input, call connectors.ToolCallInfo) (any, error) {
			return w.callOwner(ctx, in.S("text"))
		}),
	})
	return set, nil
}

// callOwner checks everything a call needs, renders the speech, then rings
// in the background so the turn isn't held up while the phone rings.
func (w *wa) callOwner(ctx context.Context, text string) (any, error) {
	text = strings.TrimSpace(text)
	sock := w.openSocket()
	if sock == nil {
		return kit.Fail("WhatsApp lagi nggak tersambung, jadi belum bisa nelpon."), nil
	}
	cs, ok := sock.(clientSocket)
	if !ok || cs.Client() == nil {
		return kit.Fail("Koneksi WhatsApp ini nggak bisa dipakai buat nelpon."), nil
	}
	id, found, err := owner.GetOwner(w.c.DB, "whatsapp")
	if err != nil {
		return nil, err
	}
	if !found || id.ExternalID == "" {
		return kit.Fail("Nomor owner WhatsApp belum diatur, jadi aku nggak tahu harus nelpon ke mana."), nil
	}
	peer, err := types.ParseJID(id.ExternalID)
	if err != nil {
		return nil, fmt.Errorf("owner JID %q: %w", id.ExternalID, err)
	}
	if !w.beginCall() {
		return kit.Fail("Aku lagi nelpon kamu, tunggu telepon yang ini selesai dulu."), nil
	}
	speak := func(ctx context.Context, text string) ([]float32, error) {
		if w.c.Services == nil || w.c.Services.Speak == nil {
			return nil, connectors.ErrNoSpeaker
		}
		return w.c.Services.Speak(ctx, text)
	}
	pcm, err := speak(ctx, text)
	if err != nil {
		w.endCall()
		if errors.Is(err, connectors.ErrNoSpeaker) {
			return kit.Fail("Buat nelpon aku butuh suara: nyalakan connector Voice notes (ElevenLabs) dulu."), nil
		}
		return kit.Fail("Suaranya gagal dibuat: " + err.Error()), nil
	}

	cli := cs.Client()
	go func() {
		defer w.endCall()
		ctx, cancel := context.WithTimeout(w.ctx(), 3*time.Minute)
		defer cancel()
		res, err := wacall.Play(ctx, cli, peer, pcm, wacall.Options{
			LeadIn:      callLeadIn,
			LeadInSound: loadingSound(callLeadIn.Seconds()),
			OutroSound:  closingSound(),
			Tail:        500 * time.Millisecond,
		})
		if err != nil {
			w.log.Warn("owner call failed", map[string]any{"err": err.Error()})
			w.c.Event("wa_call_failed", "Call to the owner failed: "+err.Error(), "warn", nil)
			return
		}
		msg := "Called the owner: no answer"
		if res.Answered {
			msg = fmt.Sprintf("Called the owner: answered, played %s, ended by %s", res.Played.Round(100*time.Millisecond), res.EndedBy)
		}
		w.c.Event("wa_call", msg, "info", kit.O("callId", res.CallID, "answered", res.Answered, "endedBy", res.EndedBy))
	}()
	return kit.O("ok", true, "seconds", math.Round(float64(len(pcm))/16000*10)/10,
		"message", "Oke, aku telepon kamu sekarang."), nil
}

// callOwnerAction is call_owner as a connector action, so the owner can ring
// themselves without a model turn: the dashboard RPC connectorActionFn and the
// MCP tool run_connector_action reach it with input {"text": "..."}.
func (w *wa) callOwnerAction(ctx context.Context, input *jsonx.Object) (*jsonx.Object, error) {
	if w.o.ReadOnly {
		return kit.Fail("A read-only WhatsApp link can't place calls."), nil
	}
	text := ""
	if input != nil {
		if v, ok := input.Get("text"); ok {
			text, _ = v.(string)
		}
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return kit.Fail("Add the text to say: input {\"text\": \"...\"}."), nil
	}
	if n := len([]rune(text)); n > MaxCallText {
		return kit.Fail(fmt.Sprintf("The text is %d characters; the limit is %d.", n, MaxCallText)), nil
	}
	res, err := w.callOwner(ctx, text)
	if err != nil {
		return nil, err
	}
	if o, ok := res.(*jsonx.Object); ok {
		return o, nil
	}
	return kit.O("ok", true), nil
}

func (w *wa) beginCall() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.calling {
		return false
	}
	w.calling = true
	return true
}

func (w *wa) endCall() {
	w.mu.Lock()
	w.calling = false
	w.mu.Unlock()
}

// loadingSound is a soft two-note blip every 0.75 s, 16 kHz mono: quiet
// enough to read as "hold on" rather than an alert.
func loadingSound(seconds float64) []float32 {
	out := make([]float32, int(seconds*16000))
	const period = 0.75
	for i := range out {
		t := float64(i) / 16000
		k := int(t / period)
		local := t - float64(k)*period
		freq := 587.33 // D5
		if k%2 == 1 {
			freq = 783.99 // G5
		}
		gain := math.Exp(-7*local) * math.Min(1, local*200)
		out[i] = float32(0.18 * gain * (math.Sin(2*math.Pi*freq*t) + 0.25*math.Sin(4*math.Pi*freq*t)))
	}
	return out
}

// closingSound is a descending two-note chime (G5 then D5), about 1.3 s, that
// says "we're done" before the hang-up.
func closingSound() []float32 {
	notes := []struct{ freq, start, length float64 }{{783.99, 0.15, 0.45}, {587.33, 0.55, 0.75}}
	out := make([]float32, int(1.3*16000))
	for i := range out {
		t := float64(i) / 16000
		var v float64
		for _, n := range notes {
			if lt := t - n.start; lt >= 0 && lt < n.length {
				gain := math.Exp(-4*lt) * math.Min(1, lt*200)
				v += gain * (math.Sin(2*math.Pi*n.freq*t) + 0.3*math.Sin(4*math.Pi*n.freq*t))
			}
		}
		out[i] = float32(0.2 * v)
	}
	return out
}
