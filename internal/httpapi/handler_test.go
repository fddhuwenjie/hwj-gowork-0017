package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"labfreezer/internal/clock"
	"labfreezer/internal/domain"
	"labfreezer/internal/service"
	"labfreezer/internal/storage"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	st := storage.NewMemoryStore(clock.NewFakeClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)))
	if err := st.CreateFridge(domain.Fridge{ID: "F1", Name: "冰箱1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateRack(domain.Rack{ID: "R1", FridgeID: "F1", Name: "架1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreatePosition(domain.Position{ID: "P1", RackID: "R1", FridgeID: "F1", Code: "P1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreatePosition(domain.Position{ID: "P2", RackID: "R1", FridgeID: "F1", Code: "P2"}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	NewHandler(service.NewLabService(st)).RegisterRoutes(mux)
	return mux
}

func TestCreateAndGetSampleIncludesPosition(t *testing.T) {
	h := newTestHandler(t)
	body := bytes.NewBufferString(`{"id":"S1","name":"样品1","position_id":"P1"}`)
	create := httptest.NewRecorder()
	h.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/samples", body))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", create.Code, create.Body.String())
	}
	var created domain.Sample
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.CurrentPositionID != "P1" {
		t.Fatalf("created sample position = %q", created.CurrentPositionID)
	}

	get := httptest.NewRecorder()
	h.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/samples/S1", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("get status = %d, body = %s", get.Code, get.Body.String())
	}
	var stored domain.Sample
	if err := json.Unmarshal(get.Body.Bytes(), &stored); err != nil {
		t.Fatal(err)
	}
	if stored.CurrentPositionID != "P1" {
		t.Fatalf("stored sample position = %q", stored.CurrentPositionID)
	}
}

// TestPlaceSampleDuplicateRejectsSecondPosition covers the bug where a sample
// already occupying a position could be placed into another empty position via
// the API. The second placement must be rejected (409) and the first occupancy
// must remain unchanged.
func TestPlaceSampleDuplicateRejectsSecondPosition(t *testing.T) {
	h := newTestHandler(t)
	// First placement into P1 succeeds.
	first := httptest.NewRecorder()
	firstBody := bytes.NewBufferString(`{"id":"S1","name":"样品1","position_id":"P1"}`)
	h.ServeHTTP(first, httptest.NewRequest(http.MethodPost, "/api/samples", firstBody))
	if first.Code != http.StatusCreated {
		t.Fatalf("first place status = %d, body = %s", first.Code, first.Body.String())
	}
	// Re-placing the same sample ID into a different empty position must fail.
	second := httptest.NewRecorder()
	secondBody := bytes.NewBufferString(`{"id":"S1","name":"样品1","position_id":"P2"}`)
	h.ServeHTTP(second, httptest.NewRequest(http.MethodPost, "/api/samples", secondBody))
	if second.Code != http.StatusConflict {
		t.Fatalf("second place status = %d, want 409, body = %s", second.Code, second.Body.String())
	}
	// First occupancy unchanged: S1 still at P1, P2 still available.
	get := httptest.NewRecorder()
	h.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/api/samples/S1", nil))
	var stored domain.Sample
	if err := json.Unmarshal(get.Body.Bytes(), &stored); err != nil {
		t.Fatal(err)
	}
	if stored.CurrentPositionID != "P1" {
		t.Fatalf("S1 should still be at P1, got %s", stored.CurrentPositionID)
	}
	positions := httptest.NewRecorder()
	h.ServeHTTP(positions, httptest.NewRequest(http.MethodGet, "/api/positions", nil))
	var list []domain.Position
	if err := json.Unmarshal(positions.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	heldBy := 0
	for _, p := range list {
		switch p.ID {
		case "P1":
			if p.State != domain.PositionOccupied || p.SampleID != "S1" {
				t.Fatalf("P1 should still hold S1, got %+v", p)
			}
		case "P2":
			if p.State != domain.PositionAvailable || p.SampleID != "" {
				t.Fatalf("P2 should still be available, got %+v", p)
			}
		}
		if p.SampleID == "S1" {
			heldBy++
		}
	}
	if heldBy != 1 {
		t.Fatalf("S1 should occupy exactly one position, got %d", heldBy)
	}
}
