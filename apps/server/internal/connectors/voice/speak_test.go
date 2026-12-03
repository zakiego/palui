package voice_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/zakiego/palui/apps/server/internal/connectors/voice"
)

// rawServer answers every request with fixed bytes and records the last one.
type rawServer struct {
	status int
	body   []byte
	url    string
	key    string
	sent   map[string]any
}

func (s *rawServer) RoundTrip(r *http.Request) (*http.Response, error) {
	s.url, s.key = r.URL.String(), r.Header.Get("xi-api-key")
	b, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(b, &s.sent)
	return &http.Response{StatusCode: s.status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(s.body)), Request: r}, nil
}

func TestSpeakDecodesPCM(t *testing.T) {
	// Three 16-bit little-endian samples: 0, +16384 (0.5), -32768 (-1).
	srv := &rawServer{status: 200, body: []byte{0x00, 0x00, 0x00, 0x40, 0x00, 0x80}}
	pcm, err := voice.Speak(context.Background(), "Halo", "key-123456", &http.Client{Transport: srv})
	if err != nil {
		t.Fatal(err)
	}
	if len(pcm) != 3 || pcm[0] != 0 || pcm[1] != 0.5 || pcm[2] != -1 {
		t.Fatalf("pcm %v", pcm)
	}
	if !strings.Contains(srv.url, "/v1/text-to-speech/"+voice.SpeechVoice) || !strings.Contains(srv.url, "output_format=pcm_16000") {
		t.Fatalf("url %s", srv.url)
	}
	if srv.key != "key-123456" || srv.sent["text"] != "Halo" || srv.sent["model_id"] != voice.SpeechModel {
		t.Fatalf("request key %q body %v", srv.key, srv.sent)
	}
}

func TestSpeakErrors(t *testing.T) {
	srv := &rawServer{status: 401, body: []byte(`{"detail":{"status":"invalid_api_key","message":"bad key"}}`)}
	_, err := voice.Speak(context.Background(), "Halo", "key-123456", &http.Client{Transport: srv})
	var ve *voice.Error
	if err == nil || !errorAs(err, &ve) || ve.Status != 401 || !strings.Contains(ve.Message, "bad key") {
		t.Fatalf("got %v", err)
	}
	if _, err := voice.Speak(context.Background(), "", "k", nil); err == nil {
		t.Fatal("want an error for empty text")
	}
	if _, err := voice.Speak(context.Background(), strings.Repeat("a", voice.MaxSpeechChars+1), "k", nil); err == nil {
		t.Fatal("want an error for text over the limit")
	}
}

func errorAs(err error, target **voice.Error) bool {
	e, ok := err.(*voice.Error)
	if ok {
		*target = e
	}
	return ok
}
