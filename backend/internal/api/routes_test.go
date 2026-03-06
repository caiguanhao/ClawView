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
	// Resolve path to test fixtures relative to this test file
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
		t.Errorf("expected status ok, got %q", resp["status"])
	}
	if resp["version"] == nil {
		t.Error("expected version field")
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
		t.Errorf("expected sessionId test-session, got %v", resp["sessionId"])
	}
	if resp["totalLines"] == nil {
		t.Error("expected totalLines field")
	}
	events, ok := resp["events"].([]any)
	if !ok {
		t.Fatal("expected events to be an array")
	}
	if len(events) != 5 {
		t.Errorf("expected 5 events, got %d", len(events))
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

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["error"] == nil {
		t.Error("expected error field")
	}
	if resp["sessionId"] != "nonexistent" {
		t.Errorf("expected sessionId nonexistent, got %v", resp["sessionId"])
	}
}

func TestGetSessionInvalidID(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/../../etc/passwd", nil)
	r.ServeHTTP(w, req)

	// Gin may route this differently, but any non-200 is acceptable
	if w.Code == http.StatusOK {
		t.Error("expected non-200 status for path traversal attempt")
	}
}

func TestGetSessionWithFilters(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session?eventType=message", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	events, ok := resp["events"].([]any)
	if !ok {
		t.Fatal("expected events to be an array")
	}
	// 4 message events (session header excluded)
	if len(events) != 4 {
		t.Errorf("expected 4 message events, got %d", len(events))
	}
}

func TestGetSessionWithPagination(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session?limit=2", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	events, ok := resp["events"].([]any)
	if !ok {
		t.Fatal("expected events to be an array")
	}
	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}
	if resp["hasMore"] != true {
		t.Error("expected hasMore to be true")
	}
}

func TestGetSessionFileTooLarge(t *testing.T) {
	cfg := fixtureConfig()
	cfg.Limits.MaxFileSize = 1 // 1 byte limit
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("expected status 413, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp["error"] != "file too large" {
		t.Errorf("expected 'file too large' error, got %v", resp["error"])
	}
	if resp["fileSize"] == nil {
		t.Error("expected fileSize field")
	}
	if resp["maxFileSize"] == nil {
		t.Error("expected maxFileSize field")
	}
}

func TestGetSessionWithSearch(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session?search=hello", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	events, ok := resp["events"].([]any)
	if !ok {
		t.Fatal("expected events to be an array")
	}
	if len(events) != 1 {
		t.Errorf("expected 1 event matching 'hello', got %d", len(events))
	}
}

func TestGetSessionExport(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session/export", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/pdf" {
		t.Errorf("expected Content-Type application/pdf, got %s", contentType)
	}

	// Check PDF magic bytes
	body := w.Body.Bytes()
	if len(body) < 4 || string(body[:4]) != "%PDF" {
		t.Error("response does not appear to be a valid PDF")
	}
}

func TestGetSessionExportWithFilters(t *testing.T) {
	cfg := fixtureConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/test-session/export?eventType=message", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/pdf" {
		t.Errorf("expected Content-Type application/pdf, got %s", contentType)
	}
}
