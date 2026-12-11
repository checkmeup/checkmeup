package handler

import (
	"net/http"
	"slices"

	"github.com/checkmeup/checkmeup/internal/respond"
)

// expiryThresholdPresets are the warning thresholds an SSL or domain monitor
// can pick, in days before expiry, highest first (PRD expiry-thresholds).
var expiryThresholdPresets = [][]int32{{30, 14, 7}, {14, 7, 3}, {7, 3, 1}}

// A new SSL monitor warns later than a domain one: a certificate that renews
// itself does so about 30 days ahead, while a domain is often renewed by
// hand, once a year.
var (
	defaultSSLExpiryThresholds    = []int32{14, 7, 3}
	defaultDomainExpiryThresholds = []int32{30, 14, 7}
)

// parseExpiryThresholds returns the thresholds a request sent, or def when it
// sent none; ok is false once it has answered 400 for thresholds that aren't
// a preset.
func parseExpiryThresholds(w http.ResponseWriter, sent, def []int32) (thresholds []int32, ok bool) {
	if sent == nil {
		return def, true
	}
	for _, p := range expiryThresholdPresets {
		if slices.Equal(sent, p) {
			return sent, true
		}
	}
	respond.Error(w, http.StatusBadRequest, "expiry thresholds must be one of: 30, 14 and 7; 14, 7 and 3; 7, 3 and 1 days", "bad_request")
	return nil, false
}
