package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Speech defaults. Premade voices work on every ElevenLabs plan; library
// voices need a paid one over the API. The multilingual model speaks
// Indonesian with any voice.
const (
	SpeechVoice = "EXAVITQu4vr4xnSDxMaL" // Sarah
	SpeechModel = "eleven_multilingual_v2"
	// SpeechRate is the sample rate Speak returns, the one WhatsApp calls take.
	SpeechRate = 16000
	// MaxSpeechChars caps one request, to keep a call short and the quota safe.
	MaxSpeechChars = 1000
)

// Speak renders text with ElevenLabs Text to Speech as 16 kHz mono PCM. It
// asks for raw pcm_16000 so no decoder (ffmpeg) is needed.
func Speak(ctx context.Context, text, apiKey string, hc *http.Client) ([]float32, error) {
	raw, err := synthesize(ctx, text, apiKey, "pcm_16000", hc)
	if err != nil {
		return nil, err
	}
	if len(raw) < 2 {
		return nil, &Error{502, "ElevenLabs returned no audio"}
	}
	pcm := make([]float32, len(raw)/2)
	for i := range pcm {
		pcm[i] = float32(int16(binary.LittleEndian.Uint16(raw[i*2:]))) / 32768
	}
	return pcm, nil
}

// VoiceNoteFormat is the Ogg/Opus output a WhatsApp voice note (PTT) and a
// Telegram sendVoice take as is: 48 kHz, 64 kbps, plenty for speech.
const VoiceNoteFormat = "opus_48000_64"

// SpeakOpus renders text with the same voice, model and limits as Speak, as
// an Ogg/Opus file ready to go out as a voice note.
func SpeakOpus(ctx context.Context, text, apiKey string, hc *http.Client) ([]byte, error) {
	raw, err := synthesize(ctx, text, apiKey, VoiceNoteFormat, hc)
	if err != nil {
		return nil, err
	}
	if len(raw) < 4 || string(raw[:4]) != "OggS" {
		return nil, &Error{502, "ElevenLabs returned audio that isn't Ogg/Opus"}
	}
	return raw, nil
}

// synthesize is one ElevenLabs Text to Speech request in the given
// output_format. Errors carry the provider's own reason.
func synthesize(ctx context.Context, text, apiKey, format string, hc *http.Client) ([]byte, error) {
	if text == "" {
		return nil, &Error{400, "Nothing to say"}
	}
	if n := len([]rune(text)); n > MaxSpeechChars {
		return nil, &Error{400, fmt.Sprintf("The text is %d characters; the limit is %d", n, MaxSpeechChars)}
	}
	body, _ := json.Marshal(map[string]any{"text": text, "model_id": SpeechModel})
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	u := ElevenLabsAPI + "/v1/text-to-speech/" + url.PathEscape(SpeechVoice) + "?output_format=" + url.QueryEscape(format)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("xi-api-key", apiKey)
	req.Header.Set("content-type", "application/json")
	res, err := client(hc).Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		_, msg := errorDetail(res)
		if res.StatusCode == 401 {
			return nil, &Error{401, "ElevenLabs rejected the API key (401): " + msg}
		}
		return nil, &Error{res.StatusCode, fmt.Sprintf("ElevenLabs answered %d: %s", res.StatusCode, msg)}
	}
	return io.ReadAll(io.LimitReader(res.Body, 32<<20))
}
