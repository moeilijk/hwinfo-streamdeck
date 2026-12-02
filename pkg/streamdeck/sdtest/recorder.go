// Package sdtest is a stand-in for the Stream Deck application in tests.
package sdtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck"
)

// Recorder is a Stream Deck stand-in: a WebSocket server the real
// streamdeck client connects to, recording every event the plugin sends.
type Recorder struct {
	t      testing.TB
	sd     *streamdeck.StreamDeck
	mu     sync.Mutex
	events []Event
	seen   chan struct{}
	syncs  int
}

// Event is one event the plugin sent to Stream Deck.
type Event struct {
	Event   string `json:"event"`
	Context string `json:"context"`
	Payload struct {
		Image   string `json:"image"`
		Title   string `json:"title"`
		Error   *bool  `json:"error"`
		Message string `json:"message"`
		// What the dial inspector gets next to its settings.
		DerivedPresets json.RawMessage `json:"derivedPresets"`
	} `json:"payload"`
}

// NewRecorder starts the stand-in and connects a streamdeck client to it.
// Both are closed when the test ends.
func NewRecorder(t testing.TB) *Recorder {
	t.Helper()
	rec := &Recorder{t: t, seen: make(chan struct{}, 1024)}
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var ev Event
			if json.Unmarshal(data, &ev) != nil {
				continue
			}
			rec.mu.Lock()
			rec.events = append(rec.events, ev)
			rec.mu.Unlock()
			rec.seen <- struct{}{}
		}
	}))
	t.Cleanup(srv.Close)

	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]
	rec.sd = streamdeck.NewStreamDeck(port, "test", "registerPlugin", "")
	if err := rec.sd.Connect(); err != nil {
		t.Fatalf("connect to recorder: %v", err)
	}
	t.Cleanup(rec.sd.Close)
	rec.Take()
	return rec
}

// SD is the client a plugin under test sends through.
func (rec *Recorder) SD() *streamdeck.StreamDeck { return rec.sd }

// Take returns the events sent since the previous call. It sends a marker
// through the same connection and waits for it, so everything the plugin
// sent before is in.
func (rec *Recorder) Take() []Event {
	rec.t.Helper()
	rec.syncs++
	marker := fmt.Sprintf("sync-%d", rec.syncs)
	if err := rec.sd.SetTitle("sync", marker); err != nil {
		rec.t.Fatalf("send marker: %v", err)
	}
	deadline := time.After(5 * time.Second)
	for {
		rec.mu.Lock()
		for i, ev := range rec.events {
			if ev.Event == "setTitle" && ev.Payload.Title == marker {
				out := append([]Event(nil), rec.events[:i]...)
				rec.events = rec.events[i+1:]
				rec.mu.Unlock()
				return out
			}
		}
		rec.mu.Unlock()
		select {
		case <-rec.seen:
		case <-deadline:
			rec.t.Fatal("recorder did not receive the marker")
		}
	}
}
