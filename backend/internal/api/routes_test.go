package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

func testConfig() *config.Config {
	return &config.Config{
		JSONLDir: "/tmp/test-sessions",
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
	cfg := testConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/config", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["jsonlDir"] != cfg.JSONLDir {
		t.Errorf("expected jsonlDir %q, got %q", cfg.JSONLDir, resp["jsonlDir"])
	}
	if resp["maxFileSize"] == nil {
		t.Error("expected maxFileSize field")
	}
	if resp["pageSize"] == nil {
		t.Error("expected pageSize field")
	}
}

func TestGetHealth(t *testing.T) {
	cfg := testConfig()
	r := setupRouter(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/health", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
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
