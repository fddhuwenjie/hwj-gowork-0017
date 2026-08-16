package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"labfreezer/internal/domain"
	"labfreezer/internal/service"
	"labfreezer/internal/storage"
)

type Handler struct {
	svc *service.LabService
}

func NewHandler(svc *service.LabService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/samples", h.handleSamples)
	mux.HandleFunc("/api/samples/", h.handleSampleAction)
	mux.HandleFunc("/api/positions", h.handlePositions)
	mux.HandleFunc("/api/positions/available", h.handleAvailablePositions)
	mux.HandleFunc("/api/positions/", h.handlePositionAction)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, storage.ErrPositionNotFound), errors.Is(err, storage.ErrSampleNotFound):
		status = http.StatusNotFound
	case errors.Is(err, storage.ErrPositionNotAvailable),
		errors.Is(err, storage.ErrPositionOccupied),
		errors.Is(err, storage.ErrPositionLocked),
		errors.Is(err, storage.ErrTargetUnavailable),
		errors.Is(err, storage.ErrSampleAlreadyPlaced),
		errors.Is(err, storage.ErrSampleExists),
		errors.Is(err, storage.ErrSameFridge),
		errors.Is(err, storage.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, storage.ErrInvalidDuration):
		status = http.StatusBadRequest
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (h *Handler) handleSamples(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, errors.New("method not allowed"))
		return
	}
	var req struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		PositionID string `json:"position_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, err)
		return
	}
	if req.ID == "" || req.PositionID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id and position_id are required"})
		return
	}
	sample := domain.Sample{ID: req.ID, Name: req.Name}
	if err := h.svc.PlaceSample(sample, req.PositionID); err != nil {
		writeError(w, err)
		return
	}
	placed, err := h.svc.GetSample(req.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, placed)
}

func (h *Handler) handleSampleAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 || len(parts) > 4 || parts[0] != "api" || parts[1] != "samples" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	id := parts[2]
	if len(parts) == 3 {
		if r.Method != http.MethodGet {
			writeError(w, errors.New("method not allowed"))
			return
		}
		sample, err := h.svc.GetSample(id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, sample)
		return
	}
	action := parts[3]
	switch action {
	case "move", "transfer":
		if r.Method != http.MethodPost {
			writeError(w, errors.New("method not allowed"))
			return
		}
		var req struct {
			TargetPositionID string `json:"target_position_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, err)
			return
		}
		var err error
		if action == "move" {
			err = h.svc.MoveSample(id, req.TargetPositionID)
		} else {
			err = h.svc.TransferSample(id, req.TargetPositionID)
		}
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	}
}

func (h *Handler) handlePositions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, errors.New("method not allowed"))
		return
	}
	positions, err := h.svc.ListPositions()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, positions)
}

func (h *Handler) handleAvailablePositions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, errors.New("method not allowed"))
		return
	}
	fridgeID := r.URL.Query().Get("fridge_id")
	if fridgeID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fridge_id is required"})
		return
	}
	positions, err := h.svc.GetAvailablePositions(fridgeID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, positions)
}

func (h *Handler) handlePositionAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "api" || parts[1] != "positions" || parts[3] != "lock" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, errors.New("method not allowed"))
		return
	}
	var req struct {
		DurationSeconds int `json:"duration_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, err)
		return
	}
	if req.DurationSeconds <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "duration_seconds must be positive"})
		return
	}
	duration := time.Duration(req.DurationSeconds) * time.Second
	if err := h.svc.LockPosition(parts[2], duration); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "locked"})
}
