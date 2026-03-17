package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/caiguanhao/ClawView/backend/internal/config"
	"github.com/caiguanhao/ClawView/backend/internal/parser"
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

func TestResolveSessionFileWithTimestampSuffix(t *testing.T) {
	cfg := fixtureConfig()
	fixturesDir := cfg.JSONLDir

	// Create a test session file with timestamp suffix
	testSessionID := "timestamp-test"
	suffixedFile := filepath.Join(fixturesDir, testSessionID+".jsonl.reset.2026-03-09T04-43-02.804Z")

	// Create the suffixed file
	if err := os.WriteFile(suffixedFile, []byte(`{"type":"session_start"}`+"\n"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(suffixedFile)

	// Test that the suffixed file can be resolved
	resolvedPath, err := parser.ResolveSessionFile(cfg.JSONLDir, testSessionID)
	if err != nil {
		t.Errorf("expected to resolve suffixed file, got error: %v", err)
	}
	if resolvedPath != suffixedFile {
		t.Errorf("expected path %s, got %s", suffixedFile, resolvedPath)
	}
}

func TestResolveSessionFileExactMatchPriority(t *testing.T) {
	cfg := fixtureConfig()
	fixturesDir := cfg.JSONLDir

	testSessionID := "priority-test"
	exactFile := filepath.Join(fixturesDir, testSessionID+".jsonl")
	suffixedFile := filepath.Join(fixturesDir, testSessionID+".jsonl.reset.2026-03-09T04-43-02.804Z")

	// Create both exact and suffixed files
	if err := os.WriteFile(exactFile, []byte(`{"type":"exact"}`+"\n"), 0644); err != nil {
		t.Fatalf("failed to create exact file: %v", err)
	}
	defer os.Remove(exactFile)

	if err := os.WriteFile(suffixedFile, []byte(`{"type":"suffixed"}`+"\n"), 0644); err != nil {
		t.Fatalf("failed to create suffixed file: %v", err)
	}
	defer os.Remove(suffixedFile)

	// Test that exact match is preferred
	resolvedPath, err := parser.ResolveSessionFile(cfg.JSONLDir, testSessionID)
	if err != nil {
		t.Errorf("expected to resolve file, got error: %v", err)
	}
	if resolvedPath != exactFile {
		t.Errorf("expected exact match %s, got %s", exactFile, resolvedPath)
	}
}

func TestResolveSessionFileMostRecentSuffix(t *testing.T) {
	cfg := fixtureConfig()
	fixturesDir := cfg.JSONLDir

	testSessionID := "recent-test"
	olderFile := filepath.Join(fixturesDir, testSessionID+".jsonl.reset.2026-03-09T04-43-02.804Z")
	newerFile := filepath.Join(fixturesDir, testSessionID+".jsonl.reset.2026-03-09T05-00-00.000Z")

	// Create multiple suffixed files
	if err := os.WriteFile(olderFile, []byte(`{"type":"older"}`+"\n"), 0644); err != nil {
		t.Fatalf("failed to create older file: %v", err)
	}
	defer os.Remove(olderFile)

	if err := os.WriteFile(newerFile, []byte(`{"type":"newer"}`+"\n"), 0644); err != nil {
		t.Fatalf("failed to create newer file: %v", err)
	}
	defer os.Remove(newerFile)

	// Test that most recent (lexicographically last) is selected
	resolvedPath, err := parser.ResolveSessionFile(cfg.JSONLDir, testSessionID)
	if err != nil {
		t.Errorf("expected to resolve file, got error: %v", err)
	}
	if resolvedPath != newerFile {
		t.Errorf("expected newer file %s, got %s", newerFile, resolvedPath)
	}
}

func TestGetSessionWithTimestampSuffix(t *testing.T) {
	cfg := fixtureConfig()
	fixturesDir := cfg.JSONLDir
	r := setupRouter(cfg)

	testSessionID := "api-timestamp-test"
	suffixedFile := filepath.Join(fixturesDir, testSessionID+".jsonl.reset.2026-03-09T04-43-02.804Z")

	// Create a suffixed file with valid JSONL content
	content := `{"type":"session_start","timestamp":"2026-03-09T04:43:02.804Z"}` + "\n"
	if err := os.WriteFile(suffixedFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(suffixedFile)

	// Test API endpoint with suffixed file
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/session/"+testSessionID, nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["sessionId"] != testSessionID {
		t.Errorf("expected sessionId '%s', got %v", testSessionID, resp["sessionId"])
	}
}

func TestResolveSessionFileAgentPathWithSuffix(t *testing.T) {
	cfg := fixtureConfig()
	fixturesDir := cfg.JSONLDir

	testSessionID := "agent-suffix-test"
	agentDir := filepath.Join(fixturesDir, "agents", "test-agent", "sessions")
	suffixedFile := filepath.Join(agentDir, testSessionID+".jsonl.reset.2026-03-09T04-43-02.804Z")

	// Create agent directory structure
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		t.Fatalf("failed to create agent directory: %v", err)
	}
	defer os.RemoveAll(filepath.Join(fixturesDir, "agents"))

	// Create suffixed file in agent path
	if err := os.WriteFile(suffixedFile, []byte(`{"type":"agent_session"}`+"\n"), 0644); err != nil {
		t.Fatalf("failed to create agent file: %v", err)
	}

	// Test that agent path with suffix can be resolved
	resolvedPath, err := parser.ResolveSessionFile(cfg.JSONLDir, testSessionID)
	if err != nil {
		t.Errorf("expected to resolve agent suffixed file, got error: %v", err)
	}
	if resolvedPath != suffixedFile {
		t.Errorf("expected path %s, got %s", suffixedFile, resolvedPath)
	}
}
