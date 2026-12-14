package store

import (
	"context"
	"testing"

	"github.com/AhmetBarac/aiptimize/internal/domain"
)

// Saving a plan marked active must leave exactly one active plan for the
// charger; before, the old order stayed active and two rows showed "Active".
func TestSaveEVPlanKeepsSingleActive(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	first, err := st.SaveEVPlan(ctx, domain.EVPlan{
		ChargerID: "ch1", Kind: "static", DeadlineLocal: "2026-12-16T07:00",
		TargetKWh: 50, Strategy: "continuous", Active: true,
	})
	if err != nil {
		t.Fatalf("save first: %v", err)
	}
	second, err := st.SaveEVPlan(ctx, domain.EVPlan{
		ChargerID: "ch1", Kind: "static", DeadlineLocal: "2026-12-16T07:00",
		TargetKWh: 45, Strategy: "continuous", Active: true,
	})
	if err != nil {
		t.Fatalf("save second: %v", err)
	}

	plans, err := st.ListEVPlans(ctx, "ch1")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	active := 0
	for _, plan := range plans {
		if plan.Active {
			active++
			if plan.ID != second.ID {
				t.Fatalf("active plan is %d, want the newest %d", plan.ID, second.ID)
			}
		}
	}
	if active != 1 {
		t.Fatalf("active plans = %d, want exactly 1", active)
	}

	// Activating the older plan swaps the flag rather than adding another.
	if err := st.ActivateEVPlan(ctx, "ch1", first.ID); err != nil {
		t.Fatalf("activate first: %v", err)
	}
	plans, _ = st.ListEVPlans(ctx, "ch1")
	active = 0
	for _, plan := range plans {
		if plan.Active {
			active++
			if plan.ID != first.ID {
				t.Fatalf("active plan is %d, want %d", plan.ID, first.ID)
			}
		}
	}
	if active != 1 {
		t.Fatalf("active plans after activate = %d, want 1", active)
	}
}
