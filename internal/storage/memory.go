package storage

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"labfreezer/internal/clock"
	"labfreezer/internal/domain"
)

var (
	ErrAlreadyExists        = errors.New("already exists")
	ErrPositionNotFound     = errors.New("position not found")
	ErrPositionNotAvailable = errors.New("position not available")
	ErrPositionOccupied     = errors.New("position occupied")
	ErrPositionLocked       = errors.New("position locked")
	ErrTargetUnavailable    = errors.New("target position unavailable")
	ErrSampleNotFound       = errors.New("sample not found")
	ErrSampleAlreadyPlaced  = errors.New("sample already placed")
	ErrSampleExists         = errors.New("sample already exists")
	ErrSampleNotPlaced      = errors.New("sample is not placed")
	ErrSameFridge           = errors.New("target position is in same fridge; use move")
	ErrInvalidDuration      = errors.New("invalid lock duration")
	ErrConflict             = errors.New("data conflict")
)

type LabStore interface {
	SeedDefault() error
	CreateFridge(domain.Fridge) error
	CreateRack(domain.Rack) error
	CreatePosition(domain.Position) error
	GetPosition(string) (domain.Position, error)
	GetAvailablePositions(string) ([]domain.Position, error)
	ListPositions() ([]domain.Position, error)
	PlaceSample(domain.Sample, string) error
	MoveSample(string, string) error
	TransferSample(string, string) error
	LockPosition(string, time.Duration) error
	CreateSample(domain.Sample) error
	GetSample(string) (domain.Sample, error)
}

type MemoryStore struct {
	mu        sync.RWMutex
	fridges   map[string]domain.Fridge
	racks     map[string]domain.Rack
	positions map[string]domain.Position
	samples   map[string]domain.Sample
	clk       clock.Clock
}

func NewMemoryStore(clk clock.Clock) *MemoryStore {
	return &MemoryStore{
		fridges:   make(map[string]domain.Fridge),
		racks:     make(map[string]domain.Rack),
		positions: make(map[string]domain.Position),
		samples:   make(map[string]domain.Sample),
		clk:       clk,
	}
}

func (s *MemoryStore) SeedDefault() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fridges["F1"] = domain.Fridge{ID: "F1", Name: "超低温冰箱"}
	s.racks["R1"] = domain.Rack{ID: "R1", FridgeID: "F1", Name: "A架"}
	s.racks["R2"] = domain.Rack{ID: "R2", FridgeID: "F1", Name: "B架"}
	for i := 1; i <= 4; i++ {
		id := fmt.Sprintf("P%d", i)
		s.positions[id] = domain.Position{ID: id, RackID: "R1", FridgeID: "F1", Code: id, State: domain.PositionAvailable}
	}
	for i := 5; i <= 8; i++ {
		id := fmt.Sprintf("P%d", i)
		s.positions[id] = domain.Position{ID: id, RackID: "R2", FridgeID: "F1", Code: id, State: domain.PositionAvailable}
	}
	s.fridges["F2"] = domain.Fridge{ID: "F2", Name: "备用超低温冰箱"}
	s.racks["R3"] = domain.Rack{ID: "R3", FridgeID: "F2", Name: "C架"}
	for i := 9; i <= 12; i++ {
		id := fmt.Sprintf("P%d", i)
		s.positions[id] = domain.Position{ID: id, RackID: "R3", FridgeID: "F2", Code: id, State: domain.PositionAvailable}
	}
	return nil
}

func (s *MemoryStore) CreateFridge(f domain.Fridge) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.fridges[f.ID]; ok {
		return ErrAlreadyExists
	}
	s.fridges[f.ID] = f
	return nil
}

func (s *MemoryStore) CreateRack(r domain.Rack) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.racks[r.ID]; ok {
		return ErrAlreadyExists
	}
	s.racks[r.ID] = r
	return nil
}

func (s *MemoryStore) CreatePosition(p domain.Position) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.positions[p.ID]; ok {
		return ErrAlreadyExists
	}
	if p.State == "" {
		p.State = domain.PositionAvailable
	}
	s.positions[p.ID] = p
	return nil
}

func (s *MemoryStore) CreateSample(sample domain.Sample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.samples[sample.ID]; ok {
		return ErrSampleExists
	}
	s.samples[sample.ID] = sample
	return nil
}

func (s *MemoryStore) GetPosition(id string) (domain.Position, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pos, ok := s.positions[id]
	if !ok {
		return domain.Position{}, ErrPositionNotFound
	}
	return s.normalizeCopy(pos), nil
}

func (s *MemoryStore) GetSample(id string) (domain.Sample, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sample, ok := s.samples[id]
	if !ok {
		return domain.Sample{}, ErrSampleNotFound
	}
	return sample, nil
}

func (s *MemoryStore) ListPositions() ([]domain.Position, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]domain.Position, 0, len(s.positions))
	for _, p := range s.positions {
		res = append(res, s.normalizeCopy(p))
	}
	return res, nil
}

func (s *MemoryStore) GetAvailablePositions(fridgeID string) ([]domain.Position, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := s.clk.Now()
	res := make([]domain.Position, 0)
	for _, p := range s.positions {
		if p.FridgeID != fridgeID {
			continue
		}
		if p.State == domain.PositionAvailable {
			res = append(res, p)
		} else if p.State == domain.PositionLocked && !p.LockedUntil.IsZero() && !p.LockedUntil.After(now) {
			cp := p
			cp.State = domain.PositionAvailable
			cp.LockedUntil = time.Time{}
			cp.SampleID = ""
			res = append(res, cp)
		}
	}
	return res, nil
}

func (s *MemoryStore) PlaceSample(sample domain.Sample, positionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// A sample ID may be placed at most once. Rejecting an already-known
	// sample before touching any position keeps the first occupancy intact:
	// the original position keeps the sample and the requested position stays
	// available. Without this guard a second placement would mark a second
	// position as occupied by the same sample while the sample record would
	// only remember the latest position, leaving two positions showing the
	// same sample.
	if _, ok := s.samples[sample.ID]; ok {
		return ErrSampleExists
	}
	if sample.CurrentPositionID != "" {
		return ErrSampleAlreadyPlaced
	}
	pos, ok := s.positions[positionID]
	if !ok {
		return ErrPositionNotFound
	}
	s.expireLockLocked(&pos)
	if pos.State != domain.PositionAvailable {
		if pos.State == domain.PositionOccupied {
			return ErrPositionOccupied
		}
		if pos.State == domain.PositionLocked {
			return ErrPositionLocked
		}
		return ErrPositionNotAvailable
	}
	sample.CurrentPositionID = positionID
	pos.State = domain.PositionOccupied
	pos.SampleID = sample.ID
	pos.LockedUntil = time.Time{}
	s.samples[sample.ID] = sample
	s.positions[positionID] = pos
	return nil
}

func (s *MemoryStore) MoveSample(sampleID, targetPositionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sample, ok := s.samples[sampleID]
	if !ok {
		return ErrSampleNotFound
	}
	if sample.CurrentPositionID == "" {
		return ErrSampleNotPlaced
	}
	sourceID := sample.CurrentPositionID
	source, ok := s.positions[sourceID]
	if !ok {
		return ErrPositionNotFound
	}
	if source.SampleID != sampleID {
		return ErrConflict
	}
	target, ok := s.positions[targetPositionID]
	if !ok {
		return ErrPositionNotFound
	}
	s.expireLockLocked(&target)
	if target.State != domain.PositionAvailable {
		return ErrTargetUnavailable
	}
	if source.FridgeID != target.FridgeID {
		return ErrSameFridge
	}
	source.State = domain.PositionAvailable
	source.SampleID = ""
	source.LockedUntil = time.Time{}
	target.State = domain.PositionOccupied
	target.SampleID = sampleID
	target.LockedUntil = time.Time{}
	sample.CurrentPositionID = targetPositionID
	s.positions[sourceID] = source
	s.positions[targetPositionID] = target
	s.samples[sampleID] = sample
	return nil
}

func (s *MemoryStore) TransferSample(sampleID, targetPositionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sample, ok := s.samples[sampleID]
	if !ok {
		return ErrSampleNotFound
	}
	if sample.CurrentPositionID == "" {
		return ErrSampleNotPlaced
	}
	sourceID := sample.CurrentPositionID
	source, ok := s.positions[sourceID]
	if !ok {
		return ErrPositionNotFound
	}
	if source.SampleID != sampleID {
		return ErrConflict
	}
	target, ok := s.positions[targetPositionID]
	if !ok {
		return ErrPositionNotFound
	}
	s.expireLockLocked(&target)
	if target.State != domain.PositionAvailable {
		if target.State == domain.PositionOccupied {
			return ErrPositionOccupied
		}
		if target.State == domain.PositionLocked {
			return ErrPositionLocked
		}
		return ErrTargetUnavailable
	}
	if source.FridgeID == target.FridgeID {
		return ErrSameFridge
	}
	source.State = domain.PositionAvailable
	source.SampleID = ""
	source.LockedUntil = time.Time{}
	target.State = domain.PositionOccupied
	target.SampleID = sampleID
	target.LockedUntil = time.Time{}
	sample.CurrentPositionID = targetPositionID
	s.positions[sourceID] = source
	s.positions[targetPositionID] = target
	s.samples[sampleID] = sample
	return nil
}

func (s *MemoryStore) LockPosition(positionID string, duration time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if duration <= 0 {
		return ErrInvalidDuration
	}
	pos, ok := s.positions[positionID]
	if !ok {
		return ErrPositionNotFound
	}
	s.expireLockLocked(&pos)
	if pos.State == domain.PositionOccupied {
		return ErrPositionOccupied
	}
	if pos.State == domain.PositionLocked && pos.LockedUntil.After(s.clk.Now()) {
		return ErrPositionLocked
	}
	pos.State = domain.PositionLocked
	pos.SampleID = ""
	pos.LockedUntil = s.clk.Now().Add(duration)
	s.positions[positionID] = pos
	return nil
}

func (s *MemoryStore) expireLockLocked(pos *domain.Position) {
	if pos.State == domain.PositionLocked && !pos.LockedUntil.IsZero() && !pos.LockedUntil.After(s.clk.Now()) {
		pos.State = domain.PositionAvailable
		pos.LockedUntil = time.Time{}
		pos.SampleID = ""
	}
}

func (s *MemoryStore) normalizeCopy(pos domain.Position) domain.Position {
	cp := pos
	if cp.State == domain.PositionLocked && !cp.LockedUntil.IsZero() && !cp.LockedUntil.After(s.clk.Now()) {
		cp.State = domain.PositionAvailable
		cp.LockedUntil = time.Time{}
		cp.SampleID = ""
	}
	return cp
}
