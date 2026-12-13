package handler

import (
	"strconv"
	"strings"
	"testing"
)

// The badge keeps shields.io's shape, so it lines up beside a README's other
// badges, but its label segment is the brand's green with the Checkmeup mark
// (PRD status-badges: a badge also advertises Checkmeup).
func TestRenderBadgeSVGBrandsTheLabel(t *testing.T) {
	svg := renderBadgeSVG("status", "operational", statusColorGreen)

	for _, want := range []string{
		`height="20"`,
		`rx="3"`,
		`fill="#08392e"`,
		`fill="` + badgeFillUp + `"`,
		`translate(6 3) scale(0.04636)`,
		`aria-label="status: operational"`,
	} {
		if !strings.Contains(svg, want) {
			t.Fatalf("badge lacks %q:\n%s", want, svg)
		}
	}
	if strings.Contains(svg, "#59625d") {
		t.Fatal("badge still has the gray label")
	}

	// The label text sits centered in what the logo leaves of its segment.
	labelW := badgeTextWidth("status") + badgeLogoW
	center := badgeLogoW + (labelW-badgeLogoW)/2
	if !strings.Contains(svg, `<text x="`+strconv.Itoa(center)+`" y="14">status</text>`) {
		t.Fatalf("label text not centered right of the logo at x=%d:\n%s", center, svg)
	}
}
