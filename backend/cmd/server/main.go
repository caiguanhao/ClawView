package main

import (
	"log"

	"github.com/caiguanhao/ClawView/backend/internal/api"
	"github.com/caiguanhao/ClawView/backend/internal/config"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create Gin router
	r := gin.Default()

	// CORS middleware
	corsConfig := cors.DefaultConfig()
	if cfg.Server.CORSOrigin == "*" {
		corsConfig.AllowAllOrigins = true
	} else {
		corsConfig.AllowOrigins = []string{cfg.Server.CORSOrigin}
	}
	r.Use(cors.New(corsConfig))

	// Serve static files from ./static directory
	r.Static("/assets", "./static/assets")
	r.StaticFile("/", "./static/index.html")
	r.NoRoute(func(c *gin.Context) {
		// Serve index.html for client-side routing
		c.File("./static/index.html")
	})

	// Register routes
	api.RegisterRoutes(r, cfg)

	// Start server
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	log.Printf("Starting ClawView server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
