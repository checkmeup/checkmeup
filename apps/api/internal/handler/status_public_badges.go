package handler

import (
	"fmt"
	"html"
	"net/http"
	"strings"
)

// badgeStatusWord maps a status color to the short badge vocabulary
// (PRD status-badges: "operational" / "degraded" / "outage"). Gray covers paused,
// under-maintenance, and not-yet-checked monitors — none of those are an
// outage, but "operational" would overstate it, so badges call it "unknown".
func badgeStatusWord(color string) string {
	switch color {
	case statusColorGreen:
		return "operational"
	case statusColorAmber:
		return "degraded"
	case statusColorRed:
		return "outage"
	default:
		return "unknown"
	}
}

// The badge palette is the light theme's status colors (docs/reference/design.md):
// each carries white text at AA contrast, and a badge sits on whatever page
// embeds it, so it can't switch with a theme. The label segment is the brand's
// deep green (--color-green-900), with the logo mark in white: a badge also
// advertises Checkmeup (PRD status-badges), and a gray one said nothing of it.
const (
	badgeLabelFill    = "#08392e"
	badgeFillUp       = "#12805f"
	badgeFillDegraded = "#8f5300"
	badgeFillDown     = "#b8322a"
	badgeFillUnknown  = "#6f7873"
)

// badgeFill maps a status color to the fill of the badge's value segment.
func badgeFill(color string) string {
	switch color {
	case statusColorGreen:
		return badgeFillUp
	case statusColorAmber:
		return badgeFillDegraded
	case statusColorRed:
		return badgeFillDown
	default:
		return badgeFillUnknown
	}
}

func writeBadge(w http.ResponseWriter, label, value, color string) {
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "max-age=60") // PRD status-badges: short TTL so embedders/CDNs don't hammer this on every page load
	_, _ = w.Write([]byte(renderBadgeSVG(label, value, color)))
}

// badgeLogo is the Checkmeup mark (apps/web/public/favicon.svg) in white,
// scaled from its 302px box to 14px and set 6px in from the label's left
// edge, as shields.io places a service's logo.
const badgeLogo = `<g transform="translate(6 3) scale(0.04636) translate(16 15)" fill="#fff" stroke="#fff">
<line x1="92.6" y1="115.6" x2="135" y2="158" stroke-width="30" stroke-linecap="round"/>
<path stroke="none" d="M135.289,0 C118.795,0.106 102.334,6.452 89.749,19.037 L19.038,89.747 C-6.346,115.131 -6.346,156.287 19.038,181.671 L89.749,252.382 C102.334,264.967 118.795,271.312 135.289,271.419 L135.289,241.417 C126.473,241.312 117.689,237.896 110.962,231.169 L40.251,160.458 C26.583,146.79 26.583,124.629 40.251,110.961 L110.962,40.25 C117.689,33.523 126.473,30.107 135.289,30.001 Z"/>
<path stroke="none" d="M251.673,62.536 C257.53,56.678 257.53,47.18 251.673,41.322 C245.815,35.465 236.317,35.465 230.459,41.322 L135,136.782 L135,172.995 C138.839,172.995 142.678,171.531 145.607,168.602 Z"/>
<line x1="227.6" y1="86.5" x2="238.2" y2="97.1" stroke-width="30"/>
<path stroke="none" d="M181.383,252.383 C168.584,265.182 151.775,271.528 135,271.421 L135,241.419 C144.097,241.528 153.229,238.111 160.17,231.17 L230.881,160.459 C244.549,146.791 244.549,124.63 230.881,110.962 L227.633,107.714 L248.846,86.501 L252.094,89.749 C277.478,115.133 277.478,156.289 252.094,181.673 Z M160.17,40.251 C153.229,33.31 144.097,29.894 135,30.003 L135,0.001 C151.775,-0.107 168.584,6.239 181.383,19.038 L196.244,33.899 L175.03,55.112 Z"/>
</g>`

// badgeLogoW is what the logo adds to the label segment: 14px and a 4px gap,
// less the 4px the text's left padding gives up (6px in, not 10px).
const badgeLogoW = 14

// renderBadgeSVG draws a flat, shields.io-style two-segment badge: a label
// segment with the Checkmeup mark and a colored value segment, without the
// glossy gradient.
// Built by hand (no badge library/external service — ADR's no-new-infra
// principle) using a rough
// per-character width estimate, which only needs to avoid clipping text,
// not be pixel-perfect.
func renderBadgeSVG(label, value, color string) string {
	labelW := badgeTextWidth(label) + badgeLogoW
	valueW := badgeTextWidth(value)
	totalW := labelW + valueW

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="%s: %s">
<clipPath id="r"><rect width="%d" height="20" rx="3" fill="#fff"/></clipPath>
<g clip-path="url(#r)">
<rect width="%d" height="20" fill="%s"/>
<rect x="%d" width="%d" height="20" fill="%s"/>
</g>
%s
<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,sans-serif" font-size="11">
<text x="%d" y="14">%s</text>
<text x="%d" y="14">%s</text>
</g>
</svg>`,
		totalW, html.EscapeString(label), html.EscapeString(value),
		totalW,
		labelW, badgeLabelFill,
		labelW, valueW, badgeFill(color),
		badgeLogo,
		badgeLogoW+(labelW-badgeLogoW)/2, html.EscapeString(label),
		labelW+valueW/2, html.EscapeString(value),
	)
}

// badgeTextWidth estimates a string's rendered width at 11px Verdana in
// pixels: narrow characters get a smaller allowance, wide ones more, the
// rest an average — plus 10px padding on each side, mirroring the badge
// services this format is modeled on.
func badgeTextWidth(s string) int {
	width := 0
	for _, r := range s {
		switch {
		case strings.ContainsRune("iIl.:,;'!|", r):
			width += 4
		case strings.ContainsRune("mwMW", r):
			width += 10
		case r == ' ':
			width += 4
		default:
			width += 7
		}
	}
	return width + 20
}
