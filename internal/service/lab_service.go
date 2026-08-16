package service

import (
	"time"

	"labfreezer/internal/domain"
	"labfreezer/internal/storage"
)

type LabService struct {
	store storage.LabStore
}

func NewLabService(store storage.LabStore) *LabService {
	return &LabService{store: store}
}

func (s *LabService) PlaceSample(sample domain.Sample, positionID string) error {
	return s.store.PlaceSample(sample, positionID)
}

func (s *LabService) MoveSample(sampleID, targetPositionID string) error {
	return s.store.MoveSample(sampleID, targetPositionID)
}

func (s *LabService) TransferSample(sampleID, targetPositionID string) error {
	return s.store.TransferSample(sampleID, targetPositionID)
}

func (s *LabService) LockPosition(positionID string, duration time.Duration) error {
	return s.store.LockPosition(positionID, duration)
}

func (s *LabService) GetAvailablePositions(fridgeID string) ([]domain.Position, error) {
	return s.store.GetAvailablePositions(fridgeID)
}

func (s *LabService) ListPositions() ([]domain.Position, error) {
	return s.store.ListPositions()
}

func (s *LabService) GetSample(id string) (domain.Sample, error) {
	return s.store.GetSample(id)
}
