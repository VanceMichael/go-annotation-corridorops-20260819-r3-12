package store

import (
	"context"
	"testing"
	"time"

	"corridorops/internal/domain/plan"
	"corridorops/internal/fault"
)

func TestPlanUpdateCannotCrossTenantBoundary(t *testing.T) {
	ctx := context.Background()
	database := newTestDatabase(t)
	repository := NewPlanRepository(database)
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	original := plan.Plan{ID: "plan-owned", TenantID: "tenant-a", CorridorID: "corridor-a", Name: "Cable inspection", WindowID: "window-a", Priority: 2, BudgetCents: 900000, Status: plan.StatusDraft, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := repository.Create(ctx, original); err != nil {
		t.Fatal(err)
	}
	forged := original
	forged.TenantID, forged.Name, forged.Version, forged.UpdatedAt = "tenant-b", "Forged update", 2, now.Add(time.Minute)
	if err := repository.Update(ctx, forged, 1); !fault.IsCode(err, fault.CodeConflict) {
		t.Fatalf("cross-tenant update should conflict, got %v", err)
	}
	stored, err := repository.Get(ctx, "tenant-a", original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.TenantID != "tenant-a" || stored.Name != original.Name {
		t.Fatalf("tenant A record was overwritten: %+v", stored)
	}
}
