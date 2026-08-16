package service_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"labfreezer/internal/clock"
	"labfreezer/internal/domain"
	"labfreezer/internal/service"
	"labfreezer/internal/storage"
)

func newTestService(t *testing.T) (*service.LabService, *clock.FakeClock, *storage.MemoryStore) {
	t.Helper()
	fk := clock.NewFakeClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	st := storage.NewMemoryStore(fk)
	must(t, st.CreateFridge(domain.Fridge{ID: "F1", Name: "冰箱1"}))
	must(t, st.CreateRack(domain.Rack{ID: "R1", FridgeID: "F1", Name: "架1"}))
	must(t, st.CreatePosition(domain.Position{ID: "P1", RackID: "R1", FridgeID: "F1", Code: "P1", State: domain.PositionAvailable}))
	must(t, st.CreatePosition(domain.Position{ID: "P2", RackID: "R1", FridgeID: "F1", Code: "P2", State: domain.PositionAvailable}))
	must(t, st.CreateFridge(domain.Fridge{ID: "F2", Name: "冰箱2"}))
	must(t, st.CreateRack(domain.Rack{ID: "R2", FridgeID: "F2", Name: "架2"}))
	must(t, st.CreatePosition(domain.Position{ID: "P3", RackID: "R2", FridgeID: "F2", Code: "P3", State: domain.PositionAvailable}))
	return service.NewLabService(st), fk, st
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPlaceSampleAndDuplicate(t *testing.T) {
	svc, _, _ := newTestService(t)
	err := svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1")
	if err != nil {
		t.Fatalf("place sample failed: %v", err)
	}
	err = svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P2")
	if !errors.Is(err, storage.ErrSampleExists) {
		t.Fatalf("expected ErrSampleExists, got %v", err)
	}
}

func TestMoveSampleSameFridge(t *testing.T) {
	svc, _, _ := newTestService(t)
	must(t, svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1"))
	must(t, svc.MoveSample("S1", "P2"))
	p1, _ := svc.ListPositions()
	findPos := func(id string) domain.Position {
		for _, p := range p1 {
			if p.ID == id {
				return p
			}
		}
		return domain.Position{}
	}
	if findPos("P1").State != domain.PositionAvailable || findPos("P2").SampleID != "S1" {
		t.Fatalf("move failed: P1=%+v P2=%+v", findPos("P1"), findPos("P2"))
	}
}

func TestTransferSampleAcrossFridgesAtomic(t *testing.T) {
	svc, _, _ := newTestService(t)
	must(t, svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1"))
	must(t, svc.TransferSample("S1", "P3"))
	p1, _ := svc.GetSample("S1")
	if p1.CurrentPositionID != "P3" {
		t.Fatalf("expected sample at P3, got %s", p1.CurrentPositionID)
	}
	positions, _ := svc.ListPositions()
	for _, p := range positions {
		if p.ID == "P1" && p.State != domain.PositionAvailable {
			t.Fatalf("P1 should be available")
		}
		if p.ID == "P3" && p.SampleID != "S1" {
			t.Fatalf("P3 should hold S1")
		}
	}
}

func TestTransferConflictRollback(t *testing.T) {
	svc, _, _ := newTestService(t)
	must(t, svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1"))
	must(t, svc.PlaceSample(domain.Sample{ID: "S2", Name: "样品2"}, "P3"))
	err := svc.TransferSample("S1", "P3")
	if !errors.Is(err, storage.ErrPositionOccupied) {
		t.Fatalf("expected ErrPositionOccupied, got %v", err)
	}
	s1, _ := svc.GetSample("S1")
	if s1.CurrentPositionID != "P1" {
		t.Fatalf("S1 should remain at P1, got %s", s1.CurrentPositionID)
	}
	positions, _ := svc.ListPositions()
	for _, p := range positions {
		if p.ID == "P1" && (p.State != domain.PositionOccupied || p.SampleID != "S1") {
			t.Fatalf("P1 should still hold S1, got %+v", p)
		}
		if p.ID == "P3" && p.SampleID != "S2" {
			t.Fatalf("P3 should still hold S2")
		}
	}
}

func TestLockExpiry(t *testing.T) {
	svc, fk, _ := newTestService(t)
	must(t, svc.LockPosition("P2", time.Minute))
	fk.Advance(2 * time.Minute)
	avail, err := svc.GetAvailablePositions("F1")
	if err != nil {
		t.Fatalf("get available: %v", err)
	}
	found := false
	for _, p := range avail {
		if p.ID == "P2" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expired lock P2 should be available")
	}
	must(t, svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P2"))
}

func TestConcurrentPlaceSamePosition(t *testing.T) {
	svc, _, _ := newTestService(t)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			errs <- svc.PlaceSample(domain.Sample{ID: fmt.Sprintf("S%d", id), Name: "样品"}, "P1")
		}(i)
	}
	wg.Wait()
	close(errs)
	success := 0
	for err := range errs {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one success, got %d", success)
	}
	pos, _ := svc.ListPositions()
	for _, p := range pos {
		if p.ID == "P1" && p.State != domain.PositionOccupied {
			t.Fatalf("P1 should be occupied")
		}
	}
}

func TestLockedPositionConflict(t *testing.T) {
	svc, _, _ := newTestService(t)
	must(t, svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1"))
	must(t, svc.LockPosition("P3", time.Minute))
	err := svc.TransferSample("S1", "P3")
	if !errors.Is(err, storage.ErrPositionLocked) {
		t.Fatalf("expected ErrPositionLocked, got %v", err)
	}
	sample, _ := svc.GetSample("S1")
	if sample.CurrentPositionID != "P1" {
		t.Fatalf("locked target must not release source, got %s", sample.CurrentPositionID)
	}
	// A failed transfer must leave the source position untouched too, not
	// just the sample pointer.
	for _, p := range mustListPositions(t, svc) {
		if p.ID == "P1" && (p.State != domain.PositionOccupied || p.SampleID != "S1") {
			t.Fatalf("P1 should still hold S1, got %+v", p)
		}
	}
}

// TestTransferSameFridgeRollback guards the same-fridge failure path: a
// transfer rejected with ErrSameFridge must not release the source position.
func TestTransferSameFridgeRollback(t *testing.T) {
	svc, _, _ := newTestService(t)
	must(t, svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1"))
	err := svc.TransferSample("S1", "P2")
	if !errors.Is(err, storage.ErrSameFridge) {
		t.Fatalf("expected ErrSameFridge, got %v", err)
	}
	sample, _ := svc.GetSample("S1")
	if sample.CurrentPositionID != "P1" {
		t.Fatalf("S1 should remain at P1, got %s", sample.CurrentPositionID)
	}
	for _, p := range mustListPositions(t, svc) {
		if p.ID == "P1" && (p.State != domain.PositionOccupied || p.SampleID != "S1") {
			t.Fatalf("P1 should still hold S1, got %+v", p)
		}
		if p.ID == "P2" && p.State != domain.PositionAvailable {
			t.Fatalf("P2 should remain available, got %+v", p)
		}
	}
}

func mustListPositions(t *testing.T, svc *service.LabService) []domain.Position {
	t.Helper()
	positions, err := svc.ListPositions()
	if err != nil {
		t.Fatalf("list positions: %v", err)
	}
	return positions
}

func TestSeedDefaultSupportsCrossFridgeTransfer(t *testing.T) {
	fk := clock.NewFakeClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	st := storage.NewMemoryStore(fk)
	must(t, st.SeedDefault())
	svc := service.NewLabService(st)
	must(t, svc.PlaceSample(domain.Sample{ID: "S1", Name: "样品1"}, "P1"))
	must(t, svc.TransferSample("S1", "P9"))
	sample, _ := svc.GetSample("S1")
	if sample.CurrentPositionID != "P9" {
		t.Fatalf("default data should support cross-fridge transfer, got %s", sample.CurrentPositionID)
	}
}
