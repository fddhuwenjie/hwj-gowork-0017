package storage

import (
	"errors"
	"testing"
	"time"

	"labfreezer/internal/clock"
	"labfreezer/internal/domain"
)

func newTestStore(t *testing.T) *MemoryStore {
	t.Helper()
	st := NewMemoryStore(clock.NewFakeClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)))
	mustStore(t, st.CreateFridge(domain.Fridge{ID: "F1", Name: "冰箱1"}))
	mustStore(t, st.CreateRack(domain.Rack{ID: "R1", FridgeID: "F1", Name: "架1"}))
	mustStore(t, st.CreatePosition(domain.Position{ID: "P1", RackID: "R1", FridgeID: "F1", Code: "P1", State: domain.PositionAvailable}))
	mustStore(t, st.CreatePosition(domain.Position{ID: "P2", RackID: "R1", FridgeID: "F1", Code: "P2", State: domain.PositionAvailable}))
	return st
}

func mustStore(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestPlaceSampleDuplicateKeepsFirstOccupancy guards against the regression
// where a sample already occupying a position could be placed into a second
// empty position, leaving two positions showing the same sample while the
// sample record only pointed at the last one.
func TestPlaceSampleDuplicateKeepsFirstOccupancy(t *testing.T) {
	st := newTestStore(t)
	if err := st.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1"); err != nil {
		t.Fatalf("first place: %v", err)
	}
	// Re-placing the same sample ID into another empty position must fail.
	err := st.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P2")
	if !errors.Is(err, ErrSampleExists) {
		t.Fatalf("expected ErrSampleExists, got %v", err)
	}
	// First occupancy unchanged and second position untouched.
	sample, _ := st.GetSample("S1")
	if sample.CurrentPositionID != "P1" {
		t.Fatalf("S1 should still point at P1, got %s", sample.CurrentPositionID)
	}
	p1, _ := st.GetPosition("P1")
	if p1.State != domain.PositionOccupied || p1.SampleID != "S1" {
		t.Fatalf("P1 should still hold S1, got %+v", p1)
	}
	p2, _ := st.GetPosition("P2")
	if p2.State != domain.PositionAvailable || p2.SampleID != "" {
		t.Fatalf("P2 should still be available, got %+v", p2)
	}
	// No position other than P1 should reference S1.
	positions, _ := st.ListPositions()
	heldBy := 0
	for _, p := range positions {
		if p.SampleID == "S1" {
			heldBy++
		}
	}
	if heldBy != 1 {
		t.Fatalf("S1 should occupy exactly one position, got %d", heldBy)
	}
}
