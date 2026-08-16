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
