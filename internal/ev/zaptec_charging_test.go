package ev

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A charger can report FinalStopActive=1 while already charging again (it is
// also set while a stop is scheduled). ChargerOperationMode=3 must win, or the
// dashboard shows "paused" and the energy-flow arrow points away from the car.
func TestZaptecChargingWhenOperationModeIsCharging(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 3600})
		case "/api/chargers":
			_ = json.NewEncoder(w).Encode(map[string]any{"Data": []map[string]any{{
				"Id": "ch1", "InstallationId": "inst1", "IsOnline": true,
			}}})
		case "/api/chargers/ch1/state":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"Observations": map[string]any{
					"513": 8084.5, "708": 12, "519": 3, "553": 14.99,
					"710": 3, // Charging
					"718": 1, // FinalStopActive also set while a stop is scheduled
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	z := NewZaptec(ZaptecConfig{
		BaseURL: srv.URL, Username: "u", Password: "p",
		InstallationID: "inst1", ChargerID: "ch1",
		Now: func() time.Time { return time.Date(2026, 12, 14, 22, 0, 0, 0, time.UTC) },
	})
	status, err := z.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !status.Charging {
		t.Fatalf("Charging = false with operation mode 3, power %.0f W", status.PowerW)
	}
	if status.Paused {
		t.Fatal("Paused = true while the charger reports charging")
	}
}

// A genuinely paused charger (mode 5, FinalStopActive 1) stays paused.
func TestZaptecPausedWhenStopped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 3600})
		case "/api/chargers":
			_ = json.NewEncoder(w).Encode(map[string]any{"Data": []map[string]any{{
				"Id": "ch1", "InstallationId": "inst1", "IsOnline": true,
			}}})
		case "/api/chargers/ch1/state":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"Observations": map[string]any{"513": 0, "708": 0, "710": 5, "718": 1},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	z := NewZaptec(ZaptecConfig{
		BaseURL: srv.URL, Username: "u", Password: "p",
		InstallationID: "inst1", ChargerID: "ch1",
	})
	status, err := z.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.Charging || !status.Paused {
		t.Fatalf("charging = %v, paused = %v; want false, true", status.Charging, status.Paused)
	}
}
