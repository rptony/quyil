package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Environment string          `yaml:"environment"` // "development", "production"
	Site        SiteConfig      `yaml:"site"`
	Server      ServerConfig    `yaml:"server"`
	Database    DatabaseConfig  `yaml:"database"`
	Auth        AuthConfig      `yaml:"auth"`
	TemplateDir string          `yaml:"template_dir"`
	MediaDir    string          `yaml:"media_dir"`
	StaticDir   string          `yaml:"static_dir"`
	MCP         MCPConfig       `yaml:"mcp"`
	Embedding   EmbeddingConfig `yaml:"embedding"`
}

type SiteConfig struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
}

type ServerConfig struct {
	Address     string `yaml:"address"`
	TLSAddress  string `yaml:"tls_address"`  // For HTTPS, typically ":443"
	HTTPAddress string `yaml:"http_address"` // For HTTP redirect, typically ":80"
	TLS         struct {
		Enabled  bool     `yaml:"enabled"`
		CertFile string   `yaml:"cert_file"`
		KeyFile  string   `yaml:"key_file"`
		AutoCert bool     `yaml:"auto_cert"` // Use Let's Encrypt
		CacheDir string   `yaml:"cache_dir"` // Certificate cache directory
		Domains  []string `yaml:"domains"`   // Allowed domains for auto cert
	} `yaml:"tls"`
}

type DatabaseConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	Database     string `yaml:"database"`
	SSLMode      string `yaml:"ssl_mode"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type AuthConfig struct {
	SessionSecret string `yaml:"session_secret"`
	SessionMaxAge int    `yaml:"session_max_age"`
	APITokenTTL   int    `yaml:"api_token_ttl"` // Days until token expires, 0 = never
}

type MCPConfig struct {
	Enabled bool   `yaml:"enabled"`
	BaseURL string `yaml:"base_url"`
}

type EmbeddingConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Provider  string `yaml:"provider"` // "openai" or "local"
	APIKey    string `yaml:"api_key"`
	Model     string `yaml:"model"`      // e.g., "text-embedding-3-small"
	BatchSize int    `yaml:"batch_size"` // Number of texts to process in one batch
}

func Load(path string) (*Config, error) {
	cfg := &Config{
		Environment: "development", // Default to development
		Server: ServerConfig{
			Address:     ":8080",
			TLSAddress:  ":443",
			HTTPAddress: ":80",
		},
		Database: DatabaseConfig{
			Host:         "localhost",
			Port:         5432,
			SSLMode:      "disable",
			MaxOpenConns: 25,
			MaxIdleConns: 5,
		},
		Auth: AuthConfig{
			SessionMaxAge: 86400,
			APITokenTTL:   0, // Never expire by default
		},
		TemplateDir: "templates",
		MCP: MCPConfig{
			Enabled: true,
		},
		Embedding: EmbeddingConfig{
			Enabled:   false, // Disabled by default since it requires API key
			Provider:  "openai",
			Model:     "text-embedding-3-small",
			BatchSize: 10,
		},
	}

	// Load from file if it exists (for development)
	// If no path specified, default to config.yaml in root
	if path == "" {
		path = "config.yaml"
	}

	if _, err := os.Stat(path); err == nil {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
	}

	// Check environment - if any production env vars are set, assume production
	if env := os.Getenv("QUYIL_ENV"); env != "" {
		cfg.Environment = env
	} else if os.Getenv("DATABASE_URL") != "" || os.Getenv("SESSION_SECRET") != "" {
		// Auto-detect production if key env vars are set
		cfg.Environment = "production"
	}

	// Environment variables override config file (for production with systemd)
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		// Parse DATABASE_URL for convenience
		cfg.Database = parseDatabaseURL(dbURL)
	} else {
		// Individual database env vars
		if v := os.Getenv("DB_HOST"); v != "" {
			cfg.Database.Host = v
		}
		if v := os.Getenv("DB_PORT"); v != "" {
			if _, err := fmt.Sscanf(v, "%d", &cfg.Database.Port); err != nil {
				return nil, fmt.Errorf("invalid DB_PORT value: %w", err)
			}
		}
		if v := os.Getenv("DB_USER"); v != "" {
			cfg.Database.User = v
		}
		if v := os.Getenv("DB_PASSWORD"); v != "" {
			cfg.Database.Password = v
		}
		if v := os.Getenv("DB_NAME"); v != "" {
			cfg.Database.Database = v
		}
	}

	// Other environment overrides
	if v := os.Getenv("SESSION_SECRET"); v != "" {
		cfg.Auth.SessionSecret = v
	}
	if v := os.Getenv("SERVER_ADDRESS"); v != "" {
		cfg.Server.Address = v
	}
	if v := os.Getenv("TEMPLATE_DIR"); v != "" {
		cfg.TemplateDir = v
	}
	if v := os.Getenv("MEDIA_DIR"); v != "" {
		cfg.MediaDir = v
	}
	if v := os.Getenv("STATIC_DIR"); v != "" {
		cfg.StaticDir = v
	}
	if v := os.Getenv("MCP_BASE_URL"); v != "" {
		cfg.MCP.BaseURL = v
	}

	// Embedding configuration from environment
	if v := os.Getenv("EMBEDDING_ENABLED"); v == "true" {
		cfg.Embedding.Enabled = true
	}
	if v := os.Getenv("EMBEDDING_PROVIDER"); v != "" {
		cfg.Embedding.Provider = v
	}
	if v := os.Getenv("EMBEDDING_API_KEY"); v != "" {
		cfg.Embedding.APIKey = v
	}
	if v := os.Getenv("EMBEDDING_MODEL"); v != "" {
		cfg.Embedding.Model = v
	}

	// TLS configuration from environment
	if v := os.Getenv("TLS_ENABLED"); v == "true" {
		cfg.Server.TLS.Enabled = true
	}
	if v := os.Getenv("TLS_AUTO_CERT"); v == "true" {
		cfg.Server.TLS.AutoCert = true
	}
	if v := os.Getenv("TLS_DOMAINS"); v != "" {
		cfg.Server.TLS.Domains = strings.Split(v, ",")
	}
	if v := os.Getenv("TLS_CACHE_DIR"); v != "" {
		cfg.Server.TLS.CacheDir = v
	}
	if v := os.Getenv("TLS_CERT_FILE"); v != "" {
		cfg.Server.TLS.CertFile = v
	}
	if v := os.Getenv("TLS_KEY_FILE"); v != "" {
		cfg.Server.TLS.KeyFile = v
	}

	// Validate required fields in production
	if cfg.Environment == "production" {
		if cfg.Auth.SessionSecret == "" {
			return nil, fmt.Errorf("SESSION_SECRET is required in production")
		}
	}

	// Set defaults for directories if not specified
	if cfg.TemplateDir == "" {
		cfg.TemplateDir = "templates"
	}
	if cfg.MediaDir == "" {
		cfg.MediaDir = "media"
	}
	if cfg.StaticDir == "" {
		cfg.StaticDir = "static"
	}

	return cfg, nil
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Database, d.SSLMode)
}

func parseDatabaseURL(dbURL string) DatabaseConfig {
	cfg := DatabaseConfig{
		Port:         5432,
		SSLMode:      "disable",
		MaxOpenConns: 25,
		MaxIdleConns: 5,
	}

	u, err := url.Parse(dbURL)
	if err != nil {
		return cfg
	}

	cfg.Host = u.Hostname()
	if port := u.Port(); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Port = p
		}
	}

	cfg.User = u.User.Username()
	cfg.Password, _ = u.User.Password()
	cfg.Database = u.Path[1:] // Remove leading slash

	// Parse query parameters for SSL mode
	if sslMode := u.Query().Get("sslmode"); sslMode != "" {
		cfg.SSLMode = sslMode
	}

	return cfg
}
