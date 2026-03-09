#!/usr/bin/env bash
set -euo pipefail

echo "🚀 Initializing ClawView project..."

# --- Project directories ---
echo "📁 Creating directory structure..."

# Frontend directories
mkdir -p frontend/src/components
mkdir -p frontend/src/pages
mkdir -p frontend/src/lib
mkdir -p frontend/src/hooks
mkdir -p frontend/src/types
mkdir -p frontend/public

# Backend directories
mkdir -p backend/cmd/server
mkdir -p backend/internal/api
mkdir -p backend/internal/parser
mkdir -p backend/internal/filter
mkdir -p backend/internal/export
mkdir -p backend/internal/config
mkdir -p backend/pkg/models
mkdir -p backend/test/fixtures

# Config and docs
mkdir -p config
mkdir -p docs

echo "✅ Directory structure created"

# --- Frontend skeleton files ---
echo "📝 Creating frontend skeleton files..."

# package.json
[ -f frontend/package.json ] || cat <<'EOF' > frontend/package.json
{
  "name": "clawview-frontend",
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview",
    "lint": "eslint . --ext ts,tsx --report-unused-disable-directives --max-warnings 0"
  },
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "react-router-dom": "^6.20.0",
    "zustand": "^4.4.7",
    "react-json-view": "^1.21.3",
    "prismjs": "^1.29.0",
    "jspdf": "^2.5.1",
    "@radix-ui/react-slot": "^1.0.2",
    "@radix-ui/react-select": "^2.0.0",
    "@radix-ui/react-collapsible": "^1.0.3",
    "@radix-ui/react-toast": "^1.1.5",
    "@radix-ui/react-scroll-area": "^1.0.5",
    "class-variance-authority": "^0.7.0",
    "clsx": "^2.0.0",
    "tailwind-merge": "^2.1.0",
    "lucide-react": "^0.294.0",
    "date-fns": "^3.0.0"
  },
  "devDependencies": {
    "@types/react": "^18.2.43",
    "@types/react-dom": "^18.2.17",
    "@types/prismjs": "^1.26.3",
    "@typescript-eslint/eslint-plugin": "^6.14.0",
    "@typescript-eslint/parser": "^6.14.0",
    "@vitejs/plugin-react": "^4.2.1",
    "autoprefixer": "^10.4.16",
    "eslint": "^8.55.0",
    "eslint-plugin-react-hooks": "^4.6.0",
    "eslint-plugin-react-refresh": "^0.4.5",
    "postcss": "^8.4.32",
    "tailwindcss": "^3.3.6",
    "typescript": "^5.2.2",
    "vite": "^5.0.8"
  }
}
EOF

# tsconfig.json
[ -f frontend/tsconfig.json ] || cat <<'EOF' > frontend/tsconfig.json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "resolveJsonModule": true,
    "isolatedModules": true,
    "noEmit": true,
    "jsx": "react-jsx",
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true,
    "baseUrl": ".",
    "paths": {
      "@/*": ["./src/*"]
    }
  },
  "include": ["src"],
  "references": [{ "path": "./tsconfig.node.json" }]
}
EOF

# tsconfig.node.json
[ -f frontend/tsconfig.node.json ] || cat <<'EOF' > frontend/tsconfig.node.json
{
  "compilerOptions": {
    "composite": true,
    "skipLibCheck": true,
    "module": "ESNext",
    "moduleResolution": "bundler",
    "allowSyntheticDefaultImports": true
  },
  "include": ["vite.config.ts"]
}
EOF

# vite.config.ts
[ -f frontend/vite.config.ts ] || cat <<'EOF' > frontend/vite.config.ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
EOF

# tailwind.config.js
[ -f frontend/tailwind.config.js ] || cat <<'EOF' > frontend/tailwind.config.js
/** @type {import('tailwindcss').Config} */
export default {
  darkMode: ["class"],
  content: [
    './pages/**/*.{ts,tsx}',
    './components/**/*.{ts,tsx}',
    './app/**/*.{ts,tsx}',
    './src/**/*.{ts,tsx}',
  ],
  theme: {
    extend: {
      colors: {
        border: "hsl(var(--border))",
        input: "hsl(var(--input))",
        ring: "hsl(var(--ring))",
        background: "hsl(var(--background))",
        foreground: "hsl(var(--foreground))",
        primary: {
          DEFAULT: "hsl(var(--primary))",
          foreground: "hsl(var(--primary-foreground))",
        },
        secondary: {
          DEFAULT: "hsl(var(--secondary))",
          foreground: "hsl(var(--secondary-foreground))",
        },
        destructive: {
          DEFAULT: "hsl(var(--destructive))",
          foreground: "hsl(var(--destructive-foreground))",
        },
        muted: {
          DEFAULT: "hsl(var(--muted))",
          foreground: "hsl(var(--muted-foreground))",
        },
        accent: {
          DEFAULT: "hsl(var(--accent))",
          foreground: "hsl(var(--accent-foreground))",
        },
        popover: {
          DEFAULT: "hsl(var(--popover))",
          foreground: "hsl(var(--popover-foreground))",
        },
        card: {
          DEFAULT: "hsl(var(--card))",
          foreground: "hsl(var(--card-foreground))",
        },
      },
      borderRadius: {
        lg: "var(--radius)",
        md: "calc(var(--radius) - 2px)",
        sm: "calc(var(--radius) - 4px)",
      },
    },
  },
  plugins: [require("tailwindcss-animate")],
}
EOF

# postcss.config.js
[ -f frontend/postcss.config.js ] || cat <<'EOF' > frontend/postcss.config.js
export default {
  plugins: {
    tailwindcss: {},
    autoprefixer: {},
  },
}
EOF

# index.html
[ -f frontend/index.html ] || cat <<'EOF' > frontend/index.html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/vite.svg" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>ClawView - OpenClaw Session Viewer</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
EOF

# src/main.tsx
[ -f frontend/src/main.tsx ] || cat <<'EOF' > frontend/src/main.tsx
import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import App from './App.tsx'
import './index.css'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </React.StrictMode>,
)
EOF

# src/App.tsx
[ -f frontend/src/App.tsx ] || cat <<'EOF' > frontend/src/App.tsx
import { Routes, Route } from 'react-router-dom'
import SessionView from './pages/SessionView'

function App() {
  return (
    <div className="min-h-screen bg-slate-50 dark:bg-slate-900">
      <Routes>
        <Route path="/" element={<SessionView />} />
        <Route path="/session/:sessionId" element={<SessionView />} />
      </Routes>
    </div>
  )
}

export default App
EOF

# src/index.css
[ -f frontend/src/index.css ] || cat <<'EOF' > frontend/src/index.css
@tailwind base;
@tailwind components;
@tailwind utilities;

@layer base {
  :root {
    --background: 0 0% 100%;
    --foreground: 222.2 84% 4.9%;
    --card: 0 0% 100%;
    --card-foreground: 222.2 84% 4.9%;
    --popover: 0 0% 100%;
    --popover-foreground: 222.2 84% 4.9%;
    --primary: 221.2 83.2% 53.3%;
    --primary-foreground: 210 40% 98%;
    --secondary: 210 40% 96.1%;
    --secondary-foreground: 222.2 47.4% 11.2%;
    --muted: 210 40% 96.1%;
    --muted-foreground: 215.4 16.3% 46.9%;
    --accent: 210 40% 96.1%;
    --accent-foreground: 222.2 47.4% 11.2%;
    --destructive: 0 84.2% 60.2%;
    --destructive-foreground: 210 40% 98%;
    --border: 214.3 31.8% 91.4%;
    --input: 214.3 31.8% 91.4%;
    --ring: 221.2 83.2% 53.3%;
    --radius: 0.5rem;
  }

  .dark {
    --background: 222.2 84% 4.9%;
    --foreground: 210 40% 98%;
    --card: 222.2 84% 4.9%;
    --card-foreground: 210 40% 98%;
    --popover: 222.2 84% 4.9%;
    --popover-foreground: 210 40% 98%;
    --primary: 217.2 91.2% 59.8%;
    --primary-foreground: 222.2 47.4% 11.2%;
    --secondary: 217.2 32.6% 17.5%;
    --secondary-foreground: 210 40% 98%;
    --muted: 217.2 32.6% 17.5%;
    --muted-foreground: 215 20.2% 65.1%;
    --accent: 217.2 32.6% 17.5%;
    --accent-foreground: 210 40% 98%;
    --destructive: 0 62.8% 30.6%;
    --destructive-foreground: 210 40% 98%;
    --border: 217.2 32.6% 17.5%;
    --input: 217.2 32.6% 17.5%;
    --ring: 224.3 76.3% 48%;
  }
}

@layer base {
  * {
    @apply border-border;
  }
  body {
    @apply bg-background text-foreground;
  }
}
EOF

# src/pages/SessionView.tsx
[ -f frontend/src/pages/SessionView.tsx ] || cat <<'EOF' > frontend/src/pages/SessionView.tsx
import { useParams } from 'react-router-dom'

export default function SessionView() {
  const { sessionId } = useParams()

  return (
    <div className="container mx-auto p-4">
      <h1 className="text-2xl font-bold mb-4">ClawView</h1>
      {sessionId ? (
        <p>Viewing session: {sessionId}</p>
      ) : (
        <p>Enter a session ID to view</p>
      )}
    </div>
  )
}
EOF

# src/lib/utils.ts
[ -f frontend/src/lib/utils.ts ] || cat <<'EOF' > frontend/src/lib/utils.ts
import { type ClassValue, clsx } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}
EOF

# .env.example
[ -f frontend/.env.example ] || cat <<'EOF' > frontend/.env.example
# Frontend Environment Variables
# Copy this file to .env and adjust values as needed
EOF

echo "✅ Frontend skeleton files created"

# --- Backend skeleton files ---
echo "📝 Creating backend skeleton files..."

# go.mod
[ -f backend/go.mod ] || cat <<'EOF' > backend/go.mod
module github.com/clawview/backend

go 1.21

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/gin-contrib/cors v1.5.0
	gopkg.in/yaml.v3 v3.0.1
)
EOF

# main.go
[ -f backend/cmd/server/main.go ] || cat <<'EOF' > backend/cmd/server/main.go
package main

import (
	"log"
	"os"

	"github.com/clawview/backend/internal/api"
	"github.com/clawview/backend/internal/config"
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

	// Register routes
	api.RegisterRoutes(r, cfg)

	// Start server
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	log.Printf("Starting ClawView server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
EOF

# internal/config/config.go
[ -f backend/internal/config/config.go ] || cat <<'EOF' > backend/internal/config/config.go
package config

import (
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	JSONLDir string       `yaml:"jsonl_dir"`
	Server   ServerConfig `yaml:"server"`
	Limits   LimitsConfig `yaml:"limits"`
}

type ServerConfig struct {
	Port       string `yaml:"port"`
	Host       string `yaml:"host"`
	CORSOrigin string `yaml:"cors_origin"`
}

type LimitsConfig struct {
	MaxFileSize      int64 `yaml:"max_file_size"`
	PageSize         int   `yaml:"page_size"`
	MaxSearchResults int   `yaml:"max_search_results"`
}

func Load() (*Config, error) {
	cfg := &Config{
		JSONLDir: getEnv("JSONL_DIR", ""),
		Server: ServerConfig{
			Port:       getEnv("PORT", "8080"),
			Host:       getEnv("HOST", "0.0.0.0"),
			CORSOrigin: getEnv("CORS_ORIGIN", "*"),
		},
		Limits: LimitsConfig{
			MaxFileSize:      getEnvInt64("MAX_FILE_SIZE", 1073741824), // 1GB
			PageSize:         getEnvInt("PAGE_SIZE", 100),
			MaxSearchResults: 1000,
		},
	}

	// Try to load from config.yaml if it exists
	if data, err := os.ReadFile("config.yaml"); err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	}

	// Environment variables override config file
	if jsonlDir := os.Getenv("JSONL_DIR"); jsonlDir != "" {
		cfg.JSONLDir = jsonlDir
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.ParseInt(value, 10, 64); err == nil {
			return i
		}
	}
	return defaultValue
}
EOF

# internal/api/routes.go
[ -f backend/internal/api/routes.go ] || cat <<'EOF' > backend/internal/api/routes.go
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
EOF

# pkg/models/event.go
[ -f backend/pkg/models/event.go ] || cat <<'EOF' > backend/pkg/models/event.go
package models

import "encoding/json"

type Event struct {
	Type      string          `json:"type"`
	ID        string          `json:"id,omitempty"`
	ParentID  string          `json:"parentId,omitempty"`
	Timestamp string          `json:"timestamp,omitempty"`
	Raw       json.RawMessage `json:"-"`
}

type SessionHeader struct {
	Type      string `json:"type"`
	Version   int    `json:"version"`
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	CWD       string `json:"cwd"`
}

type SessionResponse struct {
	SessionID  string   `json:"sessionId"`
	FilePath   string   `json:"filePath"`
	FileSize   int64    `json:"fileSize"`
	TotalLines int      `json:"totalLines"`
	Events     []Event  `json:"events"`
	HasMore    bool     `json:"hasMore"`
	NextOffset int      `json:"nextOffset"`
}
EOF

echo "✅ Backend skeleton files created"

# --- Config files ---
echo "📝 Creating config files..."

# config.example.yaml
[ -f config.example.yaml ] || cat <<'EOF' > config.example.yaml
# ClawView Configuration Example
# Copy this file to config.yaml and adjust values as needed

jsonl_dir: /path/to/sessions

server:
  port: 8080
  host: 0.0.0.0
  cors_origin: "*"

limits:
  max_file_size: 1073741824  # 1GB in bytes
  page_size: 100
  max_search_results: 1000
EOF

# .env.example (backend)
[ -f backend/.env.example ] || cat <<'EOF' > backend/.env.example
JSONL_DIR=/path/to/sessions
PORT=8080
HOST=0.0.0.0
MAX_FILE_SIZE=1073741824
PAGE_SIZE=100
CORS_ORIGIN=http://localhost:5173
EOF

echo "✅ Config files created"

# --- .gitignore ---
echo "📝 Creating .gitignore..."

[ -f .gitignore ] || cat <<'EOF' > .gitignore
# Dependencies
node_modules/
vendor/

# Build outputs
dist/
build/
frontend/dist/
backend/clawview

# Environment files
.env
.env.local
config.yaml

# IDE
.vscode/
.idea/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Logs
*.log
npm-debug.log*
yarn-debug.log*
yarn-error.log*

# Test coverage
coverage/
*.coverprofile

# Temporary files
tmp/
temp/
*.tmp

# Database files
*.db
*.sqlite
*.sqlite3
EOF

echo "✅ .gitignore created"

# --- Install dependencies ---
echo "📦 Installing dependencies..."

# Frontend dependencies
if command -v npm &> /dev/null; then
    echo "Installing frontend dependencies..."
    cd frontend && npm install && cd ..
    echo "✅ Frontend dependencies installed"
else
    echo "⚠️  npm not found. Please install Node.js and run 'cd frontend && npm install'"
fi

# Backend dependencies
if command -v go &> /dev/null; then
    echo "Installing backend dependencies..."
    cd backend && go mod tidy && cd ..
    echo "✅ Backend dependencies installed"
else
    echo "⚠️  go not found. Please install Go and run 'cd backend && go mod tidy'"
fi

# --- Dev server instructions ---
echo ""
echo "✅ Project initialization complete!"
echo ""
echo "📚 Next steps:"
echo ""
echo "1. Configure your session directory:"
echo "   export JSONL_DIR=/path/to/your/openclaw/sessions"
echo ""
echo "2. Start the backend server:"
echo "   cd backend && go run cmd/server/main.go"
echo "   (Server will run on http://localhost:8080)"
echo ""
echo "3. In a new terminal, start the frontend dev server:"
echo "   cd frontend && npm run dev"
echo "   (Frontend will run on http://localhost:5173)"
echo ""
echo "4. Open http://localhost:5173 in your browser"
echo ""
echo "📖 See README.md for more information"
