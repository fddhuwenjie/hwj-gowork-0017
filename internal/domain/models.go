package domain

import "time"

const (
	PositionAvailable = "available"
	PositionOccupied  = "occupied"
	PositionLocked    = "locked"
)

type Fridge struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Rack struct {
	ID       string `json:"id"`
	FridgeID string `json:"fridge_id"`
	Name     string `json:"name"`
}

type Position struct {
	ID          string    `json:"id"`
	RackID      string    `json:"rack_id"`
	FridgeID    string    `json:"fridge_id"`
	Code        string    `json:"code"`
	State       string    `json:"state"`
	SampleID    string    `json:"sample_id,omitempty"`
	LockedUntil time.Time `json:"locked_until,omitempty"`
}

type Sample struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	CurrentPositionID string `json:"current_position_id,omitempty"`
}
