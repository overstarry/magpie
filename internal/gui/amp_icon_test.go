package gui

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestAmpLogoIsAvailableToDayCards(t *testing.T) {
	ic, ok := pageIconOf("amp")
	if !ok || !ic.Mono {
		t.Fatalf("Amp has no monochrome page icon: %+v", ic)
	}
	const prefix = "data:image/svg+xml;base64,"
	if !strings.HasPrefix(ic.Src, prefix) {
		t.Fatalf("Amp is not an embedded SVG: %q", ic.Src)
	}
	svg, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(ic.Src, prefix))
	if err != nil || !strings.Contains(string(svg), `viewBox="0 0 281 144"`) {
		t.Fatalf("Amp logo lost its official proportions: %s, %v", svg, err)
	}
}
