package api

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/clawview/backend/internal/config"
	"github.com/clawview/backend/internal/export"
	"github.com/clawview/backend/internal/middleware"
	"github.com/clawview/backend/internal/parser"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {
	api := r.Group("/api")
	{
		api.GET("/health", healthHandler)
		api.GET("/config", configHandler(cfg))

		// Apply rate limiting: 100 requests per minute for session endpoint
		sessionRL := middleware.RateLimit(100, time.Minute)
		api.GET("/session/:sessionId", sessionRL, sessionHandler(cfg))

		// Apply stricter rate limiting: 10 requests per minute for export endpoint
		exportRL := middleware.RateLimit(10, time.Minute)
		api.GET("/session/:sessionId/export", exportRL, exportHandler(cfg))
	}
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": "1.0.0",
	})
}

func configHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"jsonlDir":    cfg.JSONLDir,
			"maxFileSize": cfg.Limits.MaxFileSize,
			"pageSize":    cfg.Limits.PageSize,
		})
	}
}

func resolveSessionFile(cfg *config.Config, sessionID string) (string, error) {
	// Try direct path: {JSONL_DIR}/{sessionId}.jsonl
	directPath := filepath.Join(cfg.JSONLDir, sessionID+".jsonl")
	if _, err := os.Stat(directPath); err == nil {
		return directPath, nil
	}

	// Try agent paths: {JSONL_DIR}/agents/*/sessions/{sessionId}.jsonl
	pattern := filepath.Join(cfg.JSONLDir, "agents", "*", "sessions", sessionID+".jsonl")
	matches, err := filepath.Glob(pattern)
	if err == nil && len(matches) > 0 {
		return matches[0], nil
	}

	return "", fmt.Errorf("session not found: %s", sessionID)
}

func sessionHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")

		if err := parser.ValidateSessionID(sessionID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     "invalid session ID",
				"sessionId": sessionID,
			})
			return
		}

		filePath, err := resolveSessionFile(cfg, sessionID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error":     "session not found",
				"sessionId": sessionID,
			})
			return
		}

		// Check file permissions
		stat, err := os.Stat(filePath)
		if err != nil {
			if os.IsPermission(err) {
				c.JSON(http.StatusForbidden, gin.H{
					"error":     "permission denied",
					"sessionId": sessionID,
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":     "failed to read session file",
				"sessionId": sessionID,
			})
			return
		}

		// Check file size
		if stat.Size() > cfg.Limits.MaxFileSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":       "file too large",
				"sessionId":   sessionID,
				"fileSize":    stat.Size(),
				"maxFileSize": cfg.Limits.MaxFileSize,
			})
			return
		}

		// Validate and bound query parameters
		offset := getBoundedInt(c, "offset", 0, 0, 1000000)
		limit := getBoundedInt(c, "limit", cfg.Limits.PageSize, 1, 1000)
		search := c.Query("search")
		if len(search) > 1000 {
			search = search[:1000]
		}

		// Validate timestamp formats
		startTime := c.Query("startTime")
		endTime := c.Query("endTime")
		if startTime != "" && !isValidTimestamp(startTime) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid startTime format, expected ISO8601",
			})
			return
		}
		if endTime != "" && !isValidTimestamp(endTime) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid endTime format, expected ISO8601",
			})
			return
		}

		opts := parser.FilterOptions{
			Offset:    offset,
			Limit:     limit,
			EventType: c.Query("eventType"),
			ToolName:  c.Query("toolName"),
			Search:    search,
			StartTime: startTime,
			EndTime:   endTime,
		}

		info, err := parser.ParseSessionFile(filePath, opts)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     fmt.Sprintf("failed to parse session: %v", err),
				"sessionId": sessionID,
			})
			return
		}

		info.SessionID = sessionID
		c.JSON(http.StatusOK, info)
	}
}

func exportHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")

		if err := parser.ValidateSessionID(sessionID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     "invalid session ID",
				"sessionId": sessionID,
			})
			return
		}

		filePath, err := resolveSessionFile(cfg, sessionID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error":     "session not found",
				"sessionId": sessionID,
			})
			return
		}

		// Check file permissions and size (same as session handler)
		stat, err := os.Stat(filePath)
		if err != nil {
			if os.IsPermission(err) {
				c.JSON(http.StatusForbidden, gin.H{
					"error":     "permission denied",
					"sessionId": sessionID,
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":     "failed to read session file",
				"sessionId": sessionID,
			})
			return
		}

		if stat.Size() > cfg.Limits.MaxFileSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":       "file too large",
				"sessionId":   sessionID,
				"fileSize":    stat.Size(),
				"maxFileSize": cfg.Limits.MaxFileSize,
			})
			return
		}

		// Parse with same filters and validation as session endpoint
		search := c.Query("search")
		if len(search) > 1000 {
			search = search[:1000]
		}

		startTime := c.Query("startTime")
		endTime := c.Query("endTime")
		if startTime != "" && !isValidTimestamp(startTime) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid startTime format, expected ISO8601",
			})
			return
		}
		if endTime != "" && !isValidTimestamp(endTime) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid endTime format, expected ISO8601",
			})
			return
		}

		opts := parser.FilterOptions{
			Offset:    0, // Export all matching events
			Limit:     cfg.Limits.MaxSearchResults,
			EventType: c.Query("eventType"),
			ToolName:  c.Query("toolName"),
			Search:    search,
			StartTime: startTime,
			EndTime:   endTime,
		}

		info, err := parser.ParseSessionFile(filePath, opts)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     fmt.Sprintf("failed to parse session: %v", err),
				"sessionId": sessionID,
			})
			return
		}

		info.SessionID = sessionID

		// Generate PDF
		c.Header("Content-Type", "application/pdf")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s.pdf", sessionID))

		if err := export.GeneratePDF(c.Writer, info); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":     fmt.Sprintf("failed to generate PDF: %v", err),
				"sessionId": sessionID,
			})
		}
	}
}

func getBoundedInt(c *gin.Context, key string, defaultVal, min, max int) int {
	if v := c.Query(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			if i < min {
				return min
			}
			if i > max {
				return max
			}
			return i
		}
	}
	return defaultVal
}

func isValidTimestamp(ts string) bool {
	_, err := time.Parse(time.RFC3339, ts)
	return err == nil
}

func getQueryInt(c *gin.Context, key string, defaultVal int) int {
	if v := c.Query(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultVal
}
