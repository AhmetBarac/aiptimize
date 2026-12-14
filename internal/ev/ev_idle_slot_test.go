package ev

import (
	"testing"
	"time"
)

// Creating a plan part-way through a quarter hour must not open with a short
// window from now to the end of that slot: the charger is idle, so that slot is
// history, not a window to start charging in immediately.
func TestOptimizeSkipsElapsedSlotWhenIdle(t *testing.T) {
	slotStart := time.Date(2026, 12, 14, 14, 0, 0, 0, time.UTC)
	now := slotStart.Add(7 * time.Minute)
	slots := testSlots(slotStart, 16)

	preview := Optimize(PlanInputs{
		Now: now, Deadline: now.Add(4 * time.Hour), TargetKWh: 10,
		PowerW: 11040, MinPowerW: 4140, GridAllowed: true, Strategy: "cheapest",
		Charging: false,
		Slots:    slots,
	})

	if len(preview.Windows) == 0 {
		t.Fatal("no windows were scheduled")
	}
	for _, window := range preview.Windows {
		if !window.Start.After(now) {
			t.Fatalf("window starts at %s, not after now %s; an idle trigger must not get a short window", window.Start, now)
		}
		if window.Start.Before(slotStart.Add(15 * time.Minute)) {
			t.Fatalf("window starts at %s, inside the already-elapsed slot ending %s", window.Start, slotStart.Add(15*time.Minute))
		}
	}
}

// While charging, the started slot is still pinned so a recompute does not
// strand an in-progress session.
func TestOptimizePinsElapsedSlotWhileCharging(t *testing.T) {
	slotStart := time.Date(2026, 12, 14, 14, 0, 0, 0, time.UTC)
	now := slotStart.Add(7 * time.Minute)
	slots := testSlots(slotStart, 16)

	preview := Optimize(PlanInputs{
		Now: now, Deadline: now.Add(4 * time.Hour), TargetKWh: 10,
		PowerW: 11040, MinPowerW: 4140, GridAllowed: true, Strategy: "cheapest",
		Charging: true,
		Slots:    slots,
	})

	if len(preview.Windows) == 0 {
		t.Fatal("no windows were scheduled")
	}
	first := preview.Windows[0]
	if first.Start.After(now) || !first.End.After(now) {
		t.Fatalf("first window = %s..%s, want one covering now %s", first.Start, first.End, now)
	}
}
