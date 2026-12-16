package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Glenrejeki/devcard-qr/backend/internal/handler"
	"github.com/Glenrejeki/devcard-qr/backend/internal/model"
	"github.com/Glenrejeki/devcard-qr/backend/internal/realtime"
	"github.com/Glenrejeki/devcard-qr/backend/internal/store"
)

func setupTestServer(t *testing.T) (http.Handler, *realtime.Hub) {
	t.Helper()
	st, err := store.New(":memory:")
	if err != nil {
		t.Fatalf("failed to init sqlite store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	hub := realtime.NewHub()
	return handler.New(st, hub, "", "test"), hub
}

func TestHealthAndEmptyFreshDatabase(t *testing.T) {
	h, _ := setupTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp model.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse json: %v", err)
	}
	if resp.Status != "ok" || resp.Database != "sqlite" || resp.Cards != 0 {
		t.Fatalf("expected clean sqlite db with 0 hardcoded cards, got: %+v", resp)
	}
}

func TestQRGeneration(t *testing.T) {
	h, _ := setupTestServer(t)

	body := []byte(`{"data":"https://example.dev/card","size":256,"fg":"#0f172a","bg":"#ffffff"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/qr", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp model.QRResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode qr response: %v", err)
	}
	if !strings.HasPrefix(resp.DataURL, "data:image/png;base64,") {
		t.Fatalf("expected png data URL")
	}
}

func TestFullSQLiteCRUDAndRealtimeBroadcast(t *testing.T) {
	h, hub := setupTestServer(t)

	events, unsub := hub.Subscribe()
	defer unsub()

	createPayload := []byte(`{
		"name": "Budi Santoso",
		"role": "Backend Engineer",
		"company": "GoLab",
		"email": "budi@golab.id",
		"github": "budisantoso",
		"skills": ["Go", "Docker", "Go"],
		"theme": "emerald",
		"qrMode": "vcard"
	}`)

	// 1. Create
	req := httptest.NewRequest(http.MethodPost, "/api/cards", bytes.NewReader(createPayload))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var created model.DevCard
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created card: %v", err)
	}
	if created.ID == "" || len(created.Skills) != 2 {
		t.Fatalf("unexpected created card: %+v", created)
	}

	select {
	case evt := <-events:
		if evt.Type != "card.created" || evt.CardID != created.ID {
			t.Fatalf("unexpected realtime event: %+v", evt)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for card.created realtime event")
	}

	// 2. Update (PUT)
	updatePayload := []byte(`{
		"name": "Budi Santoso",
		"role": "Principal Go Engineer",
		"company": "GoLab Cloud",
		"skills": ["Go", "SQLite", "Docker"],
		"theme": "cyber",
		"qrMode": "url",
		"qrTarget": "https://golab.id"
	}`)
	putReq := httptest.NewRequest(http.MethodPut, "/api/cards/"+created.ID, bytes.NewReader(updatePayload))
	putRec := httptest.NewRecorder()
	h.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d: %s", putRec.Code, putRec.Body.String())
	}
	var updated model.DevCard
	_ = json.Unmarshal(putRec.Body.Bytes(), &updated)
	if updated.Role != "Principal Go Engineer" || updated.Theme != "cyber" {
		t.Fatalf("card not updated properly: %+v", updated)
	}
	<-events // card.updated

	// 3. Dynamic Search Query
	searchReq := httptest.NewRequest(http.MethodGet, "/api/cards?q=SQLite&theme=cyber", nil)
	searchRec := httptest.NewRecorder()
	h.ServeHTTP(searchRec, searchReq)
	if searchRec.Code != http.StatusOK || !strings.Contains(searchRec.Body.String(), created.ID) {
		t.Fatalf("dynamic SQL search failed: %d %s", searchRec.Code, searchRec.Body.String())
	}

	// 4. View Counter
	viewReq := httptest.NewRequest(http.MethodPost, "/api/cards/"+created.ID+"/view", nil)
	viewRec := httptest.NewRecorder()
	h.ServeHTTP(viewRec, viewReq)
	if viewRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on view, got %d", viewRec.Code)
	}
	var viewed model.DevCard
	_ = json.Unmarshal(viewRec.Body.Bytes(), &viewed)
	if viewed.Views != 1 {
		t.Fatalf("expected views=1, got %d", viewed.Views)
	}
	<-events // card.viewed

	// 5. Export vCard
	vcReq := httptest.NewRequest(http.MethodPost, "/api/vcard", bytes.NewReader(createPayload))
	vcRec := httptest.NewRecorder()
	h.ServeHTTP(vcRec, vcReq)
	if vcRec.Code != http.StatusOK || !strings.Contains(vcRec.Body.String(), "BEGIN:VCARD") {
		t.Fatalf("unexpected vcard response: %d", vcRec.Code)
	}

	// 6. Delete
	delReq := httptest.NewRequest(http.MethodDelete, "/api/cards/"+created.ID, nil)
	delRec := httptest.NewRecorder()
	h.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", delRec.Code)
	}
	evt := <-events
	if evt.Type != "card.deleted" || evt.CardID != created.ID {
		t.Fatalf("expected card.deleted realtime event, got %+v", evt)
	}
}
