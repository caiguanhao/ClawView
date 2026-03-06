package api

import (
	"net/http"

	"github.com/clawview/backend/internal/config"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, cfg *config.Config) {
	api := r.Group("/api")
	{
		api.GET("/health", healthHandler)
		api.GET("/config", configHandler(cfg))
		api.GET("/session/:sessionId", sessionHandler(cfg))
		api.GET("/session/:sessionId/export", exportHandler(cfg))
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

func sessionHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionId := c.Param("sessionId")
		// TODO: Implement session loading logic
		c.JSON(http.StatusOK, gin.H{
			"sessionId": sessionId,
			"message":   "Not implemented yet",
		})
	}
}

func exportHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionId := c.Param("sessionId")
		// TODO: Implement PDF export logic
		c.JSON(http.StatusOK, gin.H{
			"sessionId": sessionId,
			"message":   "Export not implemented yet",
		})
	}
}
