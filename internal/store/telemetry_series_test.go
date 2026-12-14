package store

import (
	"context"
	"testing"
	"time"

	"github.com/AhmetBarac/aiptimize/internal/domain"
)

// The history aggregation only needs the numeric columns; the light query must
// return them in time order without touching the JSON blobs.
func TestTelemetrySeriesBetween(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for i, pv := range []float64{1000, 2000, 3000} {
		err := st.InsertTelemetry(ctx, domain.Telemetry{
			TS:        base.Add(time.Duration(i) * time.Minute),
			PVW:       pv,
			GridW:     -100,
			BatteryW:  200,
			LoadW:     700,
			EVW:       0,
			PVStrings: []float64{pv},
			Extra:     map[string]any{"note": "ignored"},
		})
		if err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	got, err := st.TelemetrySeriesBetween(ctx, base, base.Add(time.Hour), 100)
	if err != nil {
		t.Fatalf("series: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("rows = %d, want 3", len(got))
	}
	if got[0].PVW != 1000 || got[2].PVW != 3000 {
		t.Fatalf("pv = %v, %v", got[0].PVW, got[2].PVW)
	}
	if got[1].GridW != -100 || got[1].LoadW != 700 || got[1].BatteryW != 200 {
		t.Fatalf("numeric fields wrong: %+v", got[1])
	}
	if len(got[0].Extra) != 0 || len(got[0].PVStrings) != 0 {
		t.Fatalf("light query decoded JSON blobs: %+v", got[0])
	}
}
