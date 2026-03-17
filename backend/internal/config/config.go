package config

import (
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	JSONLDir string         `yaml:"jsonl_dir"`
	Server   ServerConfig   `yaml:"server"`
	Limits   LimitsConfig   `yaml:"limits"`
	Realtime RealtimeConfig `yaml:"realtime"`
	Agent    AgentConfig    `yaml:"agent"`
}

type AgentConfig struct {
	Enabled bool   `yaml:"enabled"`
	Token   string `yaml:"token"`
}

type RealtimeConfig struct {
	SSEEnabled      bool `yaml:"sse_enabled"`
	SSEPingInterval int  `yaml:"sse_ping_interval"` // milliseconds
	PollInterval    int  `yaml:"poll_interval"`     // milliseconds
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
		Realtime: RealtimeConfig{
			SSEEnabled:      getEnvBool("SSE_ENABLED", true),
			SSEPingInterval: getEnvInt("SSE_PING_INTERVAL", 30000),
			PollInterval:    getEnvInt("POLL_INTERVAL", 5000),
		},
		Agent: AgentConfig{
			Enabled: getEnvBool("AGENT_ENABLED", false),
			Token:   getEnv("AGENT_TOKEN", ""),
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

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return defaultValue
}
