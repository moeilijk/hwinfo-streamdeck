package product

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	core "github.com/moeilijk/hwinfo-streamdeck/internal/app/streamdeckplugin"
)

// The core takes its names from the product, as it does in the plugin.
func init() { core.Use(New()) }

// The action UUIDs are built from productID. A constant that drifts away from
// manifest.json gives a plugin whose tiles Stream Deck never routes to it,
// which shows on the deck and not in the build. This pins them to the
// manifest that ships.
func TestActionsMatchTheManifest(t *testing.T) {
	dir := filepath.Join("..", "..", "..", productID+".sdPlugin")
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatalf("the plugin directory is named after productID %q: %v", productID, err)
	}
	var manifest struct {
		UUID    string
		Actions []struct{ UUID string }
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("manifest.json: %v", err)
	}
	if manifest.UUID != productID {
		t.Fatalf("manifest UUID %q, productID %q", manifest.UUID, productID)
	}
	var got []string
	for _, a := range manifest.Actions {
		got = append(got, a.UUID)
	}
	sort.Strings(got)
	want := core.Actions()
	sort.Strings(want)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("manifest actions %v, constants %v", got, want)
	}
}

// The texts the user sees are built from the product names; these are the
// ones on the deck and in the inspectors before the names moved to
// product.go, for the product this repository builds.
func TestProductTexts(t *testing.T) {
	if msg := core.SourceUnavailableMessage(); !strings.HasSuffix(msg, " Unavailable") || !strings.HasPrefix(msg, productName) {
		t.Fatalf("unavailable message %q", msg)
	}
	if productName == "" || productShort == "" || productBin == "" {
		t.Fatalf("an empty product name: %q %q %q", productName, productShort, productBin)
	}
	if _, err := os.Stat(filepath.Join("..", "..", "..", "cmd", productBin+"_streamdeck_plugin")); err != nil {
		t.Fatalf("productBin %q does not name the plugin command: %v", productBin, err)
	}
}
