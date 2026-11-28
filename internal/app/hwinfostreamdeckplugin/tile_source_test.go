package hwinfostreamdeckplugin

import (
	"testing"
	"time"
)

// "Tile source" moves every sensor of a tile to another source: the tile
// then follows that source, and the local source gives plain UIDs again.
func TestSetTileSourceMovesTheTile(t *testing.T) {
	f := newTileFixture(t)
	f.p.am = newActionManager(time.Second)

	// Only the remote machine is polling.
	f.composite("comp", localUID, "/gpu")
	f.poll(false, true)
	f.p.updateCompositeTile("comp")
	f.expect("composite on the local source", "pi-error", "placeholder")

	f.poll(false, true)
	f.p.setTileSource(compositeAction, "comp", "remote0")
	f.expect("composite moved to remote0", "setSettings", "pi-show-ui", "image")
	for i, want := range []string{"remote0::/cpu", "remote0::/gpu"} {
		if got := f.p.compositeSettings["comp"].Slots[i].SensorUID; got != want {
			t.Fatalf("slot %d UID %q, want %q", i, got, want)
		}
	}

	f.derived("der", remoteUID, "remote0::/gpu")
	f.poll(false, true)
	f.p.updateDerivedTile("der")
	f.expect("derived on remote0", "image")

	f.poll(false, true)
	f.p.setTileSource(derivedAction, "der", "")
	f.expect("derived moved to the local source", "setSettings", "pi-error", "placeholder")
	for i, want := range []string{"/cpu", "/gpu"} {
		if got := f.p.derivedSettings["der"].Slots[i].SensorUID; got != want {
			t.Fatalf("slot %d UID %q, want %q", i, got, want)
		}
	}

	// A slot without a sensor stays empty.
	f.composite("empty", "")
	f.p.setTileSource(compositeAction, "empty", "remote0")
	if got := f.p.compositeSettings["empty"].Slots[0].SensorUID; got != "" {
		t.Fatalf("empty slot UID %q, want it empty", got)
	}
	f.rec.take()

	const readingAction = "com.moeilijk.hwinfo.reading"
	f.p.am.SetAction(readingAction, "r", &actionSettings{SensorUID: localUID, ReadingID: 1, IsValid: true})
	f.p.setTileSource(readingAction, "r", "remote0")
	settings, err := f.p.am.getSettings("r")
	if err != nil {
		t.Fatal(err)
	}
	if settings.SensorUID != remoteUID || settings.ReadingID != 1 {
		t.Fatalf("reading tile %q reading %d, want %q reading 1", settings.SensorUID, settings.ReadingID, remoteUID)
	}
	f.expect("reading tile moved to remote0", "setSettings")
}
