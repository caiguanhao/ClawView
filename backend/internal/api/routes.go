package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/caiguanhao/ClawView/backend/internal/agent"
	"github.com/caiguanhao/ClawView/backend/internal/config"
	"github.com/caiguanhao/ClawView/backend/internal/middleware"
	"github.com/caiguanhao/ClawView/backend/internal/parser"
	"github.com/caiguanhao/ClawView/backend/internal/watcher"
	"github.com/gin-gonic/gin"
)

var hub = watcher.NewHub()

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {
	var agentMgr *agent.Manager
	if cfg.Agent.Enabled {
		if cfg.Agent.Token == "" {
			log.Println("WARNING: agent enabled without authentication token — any client can connect")
		}
		agentMgr = agent.NewManager(cfg.Agent.Token)
	}

	api := r.Group("/api")
	{
		api.GET("/health", healthHandler)
		api.GET("/config", configHandler(cfg))

		// Apply rate limiting: 100 requests per minute for session endpoint
		sessionRL := middleware.RateLimit(100, time.Minute)
		api.GET("/session/:sessionId", sessionRL, sessionHandler(cfg, agentMgr))
		api.GET("/session/:sessionId/check", sessionRL, checkHandler(cfg, agentMgr))
		api.GET("/session/:sessionId/watch", watchHandler(cfg, agentMgr))

		if cfg.Agent.Enabled {
			api.GET("/ws/agent", agent.HandleWebSocket(agentMgr))
		}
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
// It recursively searches JSONL_DIR for files matching {sessionId}.jsonl or {sessionId}.jsonl.*.
// When multiple files exist, prefers exact .jsonl match, then the most recent suffixed file.
func sessionHandler(cfg *config.Config, agentMgr *agent.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")

		if err := parser.ValidateSessionID(sessionID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":     "invalid session ID",
				"sessionId": sessionID,
			})
			return
		}

		// Try local file first
		filePath, err := parser.ResolveSessionFile(cfg.JSONLDir, sessionID)
		if err == nil {
			// Local session - use existing logic
			serveLocalSession(c, cfg, sessionID, filePath)
			return
		}

		// Try remote agent
		if agentMgr != nil && agentMgr.HasSession(sessionID) {
			serveRemoteSession(c, agentMgr, sessionID)
			return
		}

		c.JSON(http.StatusNotFound, gin.H{
			"error":     "session not found",
			"sessionId": sessionID,
		})
	}
}

func serveLocalSession(c *gin.Context, cfg *config.Config, sessionID, filePath string) {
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

func serveRemoteSession(c *gin.Context, agentMgr *agent.Manager, sessionID string) {
	offset := getBoundedInt(c, "offset", 0, 0, 1000000)
	limit := getBoundedInt(c, "limit", 100, 1, 1000)

	resp, err := agentMgr.RequestSession(sessionID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     fmt.Sprintf("failed to fetch remote session: %v", err),
			"sessionId": sessionID,
		})
		return
	}

	if resp.Data != nil {
		resp.Data.SessionID = sessionID
		c.JSON(http.StatusOK, resp.Data)
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "no data from agent",
			"sessionId": sessionID,
		})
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

func checkHandler(cfg *config.Config, agentMgr *agent.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := c.Param("sessionId")
		if err := parser.ValidateSessionID(sessionID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid session ID"})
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

		// Try local file first
		filePath, err := parser.ResolveSessionFile(cfg.JSONLDir, sessionID)
		if err == nil {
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
			return
		}

		// Try remote agent
		if agentMgr != nil {
			if totalLines, ok := agentMgr.GetTotalLines(sessionID); ok {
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
				return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
	}
}

func watchHandler(cfg *config.Config, agentMgr *agent.Manager) gin.HandlerFunc {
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

		// Try local file first
		filePath, localErr := parser.ResolveSessionFile(cfg.JSONLDir, sessionID)
		if localErr == nil {
			watchLocalSession(c, cfg, sessionID, filePath, lastOffset)
			return
		}

		// Try remote agent
		if agentMgr != nil && agentMgr.HasSession(sessionID) {
			watchRemoteSession(c, cfg, agentMgr, sessionID, lastOffset)
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
	}
}

func watchLocalSession(c *gin.Context, cfg *config.Config, sessionID, filePath string, lastOffset int) {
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

	c.SSEvent("ping", gin.H{"timestamp": time.Now().UTC().Format(time.RFC3339)})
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
			c.SSEvent("ping", gin.H{"timestamp": time.Now().UTC().Format(time.RFC3339)})
			return true
		}
	})
}

func watchRemoteSession(c *gin.Context, cfg *config.Config, agentMgr *agent.Manager, sessionID string, lastOffset int) {
	sub := agentMgr.SubscribeSSE(sessionID)
	defer agentMgr.UnsubscribeSSE(sessionID, sub)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	c.SSEvent("ping", gin.H{"timestamp": time.Now().UTC().Format(time.RFC3339)})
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
			newCount := evt.TotalLines - lastOffset
			if newCount < 0 {
				newCount = 0
			}
			if newCount > 0 {
				c.SSEvent("update", gin.H{
					"sessionId":         sessionID,
					"currentTotalLines": evt.TotalLines,
					"newEventCount":     newCount,
				})
			}
			return true
		case <-pingTicker.C:
			c.SSEvent("ping", gin.H{"timestamp": time.Now().UTC().Format(time.RFC3339)})
			return true
		}
	})
}
