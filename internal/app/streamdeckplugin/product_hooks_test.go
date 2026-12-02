package streamdeckplugin

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck"
	"github.com/moeilijk/hwinfo-streamdeck/pkg/streamdeck/sdtest"
)

// The product hears of every event that can change tile settings or global
// settings: a tile that appears, a message of an inspector, and settings
// Stream Deck hands over. Without that call a product never brings stored
// settings in line with its own state.
func TestProductHearsOfEverySettingsChange(t *testing.T) {
	rec := sdtest.NewRecorder(t)
	d, err := NewTestDeck(rec.SD(), time.Second, "")
	if err != nil {
		t.Fatal(err)
	}
	d.SetBackend(nopBackend{})
	p := d.Plugin()
	settings := json.RawMessage(`{}`)
	message := json.RawMessage(`{"sdpi_collection":{"key":"title","value":"T"}}`)

	events := []struct {
		name string
		send func()
	}{
		{"willAppear", func() {
			p.OnWillAppear(&streamdeck.EvWillAppear{Action: readingAction, Context: "tile",
				Payload: streamdeck.EvWillAppearPayload{Settings: &settings}})
		}},
		{"sendToPlugin", func() {
			p.OnSendToPlugin(&streamdeck.EvSendToPlugin{Action: readingAction, Context: "tile", Payload: &message})
		}},
		{"didReceiveSettings", func() {
			p.OnDidReceiveSettings(&streamdeck.EvDidReceiveSettings{Action: readingAction, Context: "tile",
				Payload: streamdeck.EvDidReceiveSettingsPayload{Settings: &settings}})
		}},
		{"didReceiveGlobalSettings", func() { receiveGlobalSettings(p, `{"pollInterval":1000}`) }},
	}
	for _, ev := range events {
		before := settingsChangedCalls.Load()
		ev.send()
		if got := settingsChangedCalls.Load() - before; got != 1 {
			t.Errorf("%s: the product heard of %d settings changes, want 1", ev.name, got)
		}
	}
}
