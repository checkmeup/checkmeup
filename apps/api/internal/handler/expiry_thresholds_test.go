package handler

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// PRD expiry-thresholds: an SSL or domain monitor warns at one of three
// presets of thresholds, with a default per type.
func TestExpiryThresholds(t *testing.T) {
	authH, monitorH, pool := testMonitorHandler(t)
	u := signUpTestUser(t, authH, pool)

	type monitorResp struct {
		ID               string  `json:"id"`
		Status           string  `json:"status"`
		ExpiryThresholds []int32 `json:"expiryThresholds"`
	}
	kinds := []struct {
		kind           string
		create, update http.HandlerFunc
		target         string
		wantDefault    []int32
	}{
		{"ssl", monitorH.CreateSSLMonitor, monitorH.UpdateSSLMonitor, "example.com", []int32{14, 7, 3}},
		{"domain", monitorH.CreateDomainMonitor, monitorH.UpdateDomainMonitor, "example.com", []int32{30, 14, 7}},
	}
	for _, k := range kinds {
		body := func(thresholds []int32) map[string]any {
			b := map[string]any{"name": "Watched", "alertsEnabled": true, "maxAlertsPerIncident": 3}
			if k.kind == "ssl" {
				b["hostname"] = k.target
			} else {
				b["domain"] = k.target
			}
			if thresholds != nil {
				b["expiryThresholds"] = thresholds
			}
			return b
		}

		t.Run(k.kind+": a new monitor gets its type's default", func(t *testing.T) {
			w := doAuthed(t, http.MethodPost, k.create, u.access, body(nil))
			if w.Code != http.StatusCreated {
				t.Fatalf("want 201, got %d: %s", w.Code, w.Body.String())
			}
			if got := decodeBody[monitorResp](t, w).ExpiryThresholds; !reflect.DeepEqual(got, k.wantDefault) {
				t.Fatalf("thresholds = %v, want %v", got, k.wantDefault)
			}
		})

		t.Run(k.kind+": a monitor from before thresholds were picked warns at 30, 14 and 7", func(t *testing.T) {
			mon := decodeBody[monitorResp](t, doAuthed(t, http.MethodPost, k.create, u.access, body([]int32{7, 3, 1})))
			// The column's default is what the migration gave existing rows.
			mustExec(t, pool, "UPDATE "+k.kind+"_monitors SET expiry_thresholds = DEFAULT WHERE id = $1", mon.ID)
			var got []int32
			if err := pool.QueryRow(t.Context(), "SELECT expiry_thresholds FROM "+k.kind+"_monitors WHERE id = $1", mon.ID).Scan(&got); err != nil {
				t.Fatalf("read thresholds: %v", err)
			}
			if !reflect.DeepEqual(got, []int32{30, 14, 7}) {
				t.Fatalf("thresholds = %v, want 30, 14 and 7", got)
			}
		})

		t.Run(k.kind+": a preset is kept, anything else refused with the presets listed", func(t *testing.T) {
			w := doAuthed(t, http.MethodPost, k.create, u.access, body([]int32{7, 3, 1}))
			if got := decodeBody[monitorResp](t, w).ExpiryThresholds; w.Code != http.StatusCreated || !reflect.DeepEqual(got, []int32{7, 3, 1}) {
				t.Fatalf("want 201 with 7, 3, 1, got %d with %v", w.Code, got)
			}
			w = doAuthed(t, http.MethodPost, k.create, u.access, body([]int32{10, 5, 2}))
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "14, 7 and 3") {
				t.Fatalf("want 400 listing the presets, got %d: %s", w.Code, w.Body.String())
			}
		})

		t.Run(k.kind+": new thresholds clear the cycle's warnings and set the status at once", func(t *testing.T) {
			w := doAuthed(t, http.MethodPost, k.create, u.access, body([]int32{30, 14, 7}))
			mon := decodeBody[monitorResp](t, w)
			mustExec(t, pool, "UPDATE "+k.kind+"_monitors SET status = 'expiring_soon', expires_at = $2, alerted_30d = true, alert_count = 1 WHERE id = $1",
				mon.ID, time.Now().Add(20*24*time.Hour))

			w = doSSLMonitorRequest(t, http.MethodPatch, k.update, u.access, mon.ID, body([]int32{14, 7, 3}))
			if w.Code != http.StatusOK {
				t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
			}
			if got := decodeBody[monitorResp](t, w); got.Status != "up" || !reflect.DeepEqual(got.ExpiryThresholds, []int32{14, 7, 3}) {
				t.Fatalf("20 days left with 14, 7 and 3: want up, got %q with %v", got.Status, got.ExpiryThresholds)
			}
			var warned bool
			var alerts int32
			if err := pool.QueryRow(t.Context(), "SELECT alerted_30d, alert_count FROM "+k.kind+"_monitors WHERE id = $1", mon.ID).Scan(&warned, &alerts); err != nil {
				t.Fatalf("read monitor: %v", err)
			}
			if warned || alerts != 0 {
				t.Fatalf("want the cycle's warnings cleared, got first warned %v, %d alerts", warned, alerts)
			}

			w = doSSLMonitorRequest(t, http.MethodPatch, k.update, u.access, mon.ID, body(nil))
			if got := decodeBody[monitorResp](t, w).ExpiryThresholds; !reflect.DeepEqual(got, []int32{14, 7, 3}) {
				t.Fatalf("an update without thresholds: want them kept, got %v", got)
			}
		})
	}
}
