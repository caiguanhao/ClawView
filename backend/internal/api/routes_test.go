package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/clawview/backend/internal/config"
	"github.com/gin-gonic/gin"
)

func setupRouter(cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(r, cfg)
	return r
}

func fixtureConfig() *config.Config {
	wd, _ := os.Getwd()
	fixturesDir := filepath.Join(wd, "..", "..", "test", "fixtures")
	return &config.Config{
		JSONLDir: fixturesDir,
		Server: config.ServerConfig{
			Port:       "8080",
			Host:       "0.0.0.0",
			CORSOrigin: "*",
		},
		Limits: config.LimitsConfig{
			MaxFileSize:      1073741824,
			PageSize:         100,
			MaxSearchResults: 1000,
		},
		Realtime: config.RealtimeConfig{
			SSEEnabled:      true,
			SSEPingInterval: 30000,
			PollInterval:    5000,
		},
	}
}

func TestGetConfig(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/config", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["jsonlDir"] == nil {
		t.Error("expected jsonlDir field")
	}
	if resp["maxFileSize"] == nil {
		t.Error("expected maxFileSize field")
	}
	if resp["pageSize"] == nil {
		t.Error("expected pageSize field")
	}
}

func TestGetHealth(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/health", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["status"] != "ok" {
		t.Errorf("expected status 'ok', got %v", resp["status"])
	}
}

func TestGetSession(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["sessionId"] != "test-session" {
		t.Errorf("expected sessionId 'test-session', got %v", resp["sessionId"])
	}
	if resp["events"] == nil {
		t.Error("expected events array")
	}
}

func TestGetSessionNotFound(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/nonexistent", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestGetSessionInvalidID(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/.hidden", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestGetSessionWithPagination(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session?offset=0&limit=2", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	events := resp["events"].([]any)
	if len(events) > 2 {
		t.Errorf("expected at most 2 events, got %d", len(events))
	}
}

func TestCheckEndpoint(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session/check?lastOffset=0", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["sessionId"] != "test-session" {
		t.Errorf("expected sessionId 'test-session', got %v", resp["sessionId"])
	}
	if resp["currentTotalLines"] == nil {
		t.Error("expected currentTotalLines field")
	}
	if resp["newEventCount"] == nil {
		t.Error("expected newEventCount field")
	}
	if resp["hasNewEvents"] == nil {
		t.Error("expected hasNewEvents field")
	}
}

func TestCheckEndpointMissingLastOffset(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session/check", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestCheckEndpointNotFound(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/nonexistent/check?lastOffset=0", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestWatchEndpointSSEDisabled(t *testing.T) {
	cfg := fixtureConfig()
	cfg.Realtime.SSEEnabled = false
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session/watch?lastOffset=0", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}
}

func TestWatchEndpointMissingLastOffset(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session/watch", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}
