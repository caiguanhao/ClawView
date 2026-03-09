package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/clawview/backend/internal/config"
	"github.com/clawview/backend/internal/middleware"
	"github.com/clawview/backend/internal/parser"
	"github.com/clawview/backend/internal/watcher"
	"github.com/gin-gonic/gin"
)

var hub = watcher.NewHub()

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {
	api := r.Group("/api")
	{
		api.GET("/health", healthHandler)
		api.GET("/config", configHandler(cfg))

		// Apply rate limiting: 100 requests per minute for session endpoint
		sessionRL := middleware.RateLimit(100, time.Minute)
		api.GET("/session/:sessionId", sessionRL, sessionHandler(cfg))
		api.GET("/session/:sessionId/check", sessionRL, checkHandler(cfg))
		api.GET("/session/:sessionId/watch", watchHandler(cfg))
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

// resolveSessionFile finds the JSONL file for a given session ID.
// It supports both exact matches and files with timestamp suffixes (e.g., .reset.2026-03-09T04-43-02.804Z).
//
// Resolution order:
// 1. Direct exact match: {JSONL_DIR}/{sessionId}.jsonl
// 2. Direct with suffix: {JSONL_DIR}/{sessionId}.jsonl.* (most recent)
// 3. Agent exact match: {JSONL_DIR}/agents/*/sessions/{sessionId}.jsonl
// 4. Agent with suffix: {JSONL_DIR}/agents/*/sessions/{sessionId}.jsonl.* (most recent)
//
// When multiple suffixed files exist, the most recent (lexicographically last) is selected.
func resolveSessionFile(cfg *config.Config, sessionID string) (string, error) {
	// Helper function to select the best match from candidates
	// Prefers exact match (no suffix), then most recent timestamp
	selectBestMatch := func(candidates []string, exactMatch string) string {
		if len(candidates) == 0 {
			return ""
		}
		// Check if exact match exists in candidates
		for _, c := range candidates {
			if c == exactMatch {
				return exactMatch
			}
		}
		// Sort to get most recent timestamp last
		sort.Strings(candidates)
		return candidates[len(candidates)-1]
	}

	// 1. Try direct exact match first
	directPath := filepath.Join(cfg.JSONLDir, sessionID+".jsonl")
	if _, err := os.Stat(directPath); err == nil {
		return directPath, nil
	}

	// 2. Try direct path with suffix pattern
	directPattern := filepath.Join(cfg.JSONLDir, sessionID+".jsonl.*")
	if matches, err := filepath.Glob(directPattern); err == nil && len(matches) > 0 {
		return selectBestMatch(matches, directPath), nil
	}

	// 3. Try agent exact match
	agentPath := filepath.Join(cfg.JSONLDir, "agents", "*", "sessions", sessionID+".jsonl")
	if matches, err := filepath.Glob(agentPath); err == nil && len(matches) > 0 {
		return matches[0], nil
	}

	// 4. Try agent path with suffix pattern
	agentPattern := filepath.Join(cfg.JSONLDir, "agents", "*", "sessions", sessionID+".jsonl.*")
	if matches, err := filepath.Glob(agentPattern); err == nil && len(matches) > 0 {
		// For agent paths, we need to construct the exact match path for comparison
		// Since we don't know which agent directory, just sort and return the last
		sort.Strings(matches)
		return matches[len(matches)-1], nil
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

		opts := parser.FilterOptions{
			Offset: offset,
			Limit:  limit,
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

func checkHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")
		if err := parser.ValidateSessionID(sessionID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session ID"})
			return
		}

		filePath, err := resolveSessionFile(cfg, sessionID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}

		lastOffsetStr := c.Query("lastOffset")
		if lastOffsetStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "lastOffset parameter is required"})
			return
		}
		lastOffset, err := strconv.Atoi(lastOffsetStr)
		if err != nil || lastOffset < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lastOffset"})
			return
		}

		totalLines, err := watcher.CountLines(filePath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to count lines"})
			return
		}

		newCount := totalLines - lastOffset
		if newCount < 0 {
			newCount = 0
		}

		c.JSON(http.StatusOK, gin.H{
			"sessionId":         sessionID,
			"currentTotalLines": totalLines,
			"newEventCount":     newCount,
			"hasNewEvents":      newCount > 0,
		})
	}
}

func watchHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !cfg.Realtime.SSEEnabled {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "SSE is disabled"})
			return
		}

		sessionID := c.Param("sessionId")
		if err := parser.ValidateSessionID(sessionID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session ID"})
			return
		}

		filePath, err := resolveSessionFile(cfg, sessionID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}

		lastOffsetStr := c.Query("lastOffset")
		if lastOffsetStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "lastOffset parameter is required"})
			return
		}
		lastOffset, err := strconv.Atoi(lastOffsetStr)
		if err != nil || lastOffset < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lastOffset"})
			return
		}

		fw, err := hub.Get(filePath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to watch file"})
			return
		}
		defer hub.Release(filePath)

		sub := fw.Subscribe()
		defer fw.Unsubscribe(sub)

		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")

		// Send initial ping immediately to establish connection
		c.SSEvent("ping", gin.H{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
		c.Writer.Flush()

		pingInterval := time.Duration(cfg.Realtime.SSEPingInterval) * time.Millisecond
		pingTicker := time.NewTicker(pingInterval)
		defer pingTicker.Stop()

		clientGone := c.Request.Context().Done()
		c.Stream(func(w io.Writer) bool {
			select {
			case <-clientGone:
				return false
			case evt := <-sub:
				if evt.Type == "error" {
					errMsg := "file error"
					if evt.Err != nil {
						errMsg = evt.Err.Error()
					}
					c.SSEvent("error", gin.H{"error": errMsg})
					return false
				}
				// File was modified — count lines
				totalLines, err := watcher.CountLines(filePath)
				if err != nil {
					log.Printf("error counting lines for %s: %v", filePath, err)
					c.SSEvent("error", gin.H{"error": "failed to read file"})
					return false
				}
				newCount := totalLines - lastOffset
				if newCount < 0 {
					newCount = 0
				}
				if newCount > 0 {
					c.SSEvent("update", gin.H{
						"sessionId":         sessionID,
						"currentTotalLines": totalLines,
						"newEventCount":     newCount,
					})
				}
				return true
			case <-pingTicker.C:
				c.SSEvent("ping", gin.H{
					"timestamp": time.Now().UTC().Format(time.RFC3339),
				})
				return true
			}
		})
	}
}
