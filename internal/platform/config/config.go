package config

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

//go:embed development.yaml staging.yaml production.yaml
var configFS embed.FS

const defaultEnv = "development"

var buildImage = "dev"

// Load reads the embedded config for APP_ENV and overlays environment variables.
func Load() (*Config, error) {
	env := envOr("APP_ENV", defaultEnv)

	raw, err := configFS.ReadFile(env + ".yaml")
	if err != nil {
		return nil, fmt.Errorf("config: no embedded config for APP_ENV=%q", env)
	}

	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(raw)); err != nil {
		return nil, fmt.Errorf("config: read %s.yaml: %w", env, err)
	}

	config := &Config{}
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("config: unmarshal %s.yaml: %w", env, err)
	}
	config.Env = env

	// PORT (how docker-compose pins the port) wins over the YAML value.
	if port := os.Getenv("PORT"); port != "" {
		config.Server.Port = strings.TrimPrefix(port, ":")
	}
	if metricsPort := os.Getenv("METRICS_PORT"); metricsPort != "" {
		config.Server.MetricsPort = strings.TrimPrefix(metricsPort, ":")
	}

	config.Logger.Level = envOr("LOG_LEVEL", config.Logger.Level)

	config.Database.URL = os.Getenv("DATABASE_URL")
	config.Database.Host = envOr("DB_HOST", "localhost")
	if config.Database.Port, err = envIntOr("DB_PORT", 5432); err != nil {
		return nil, err
	}
	config.Database.User = envOr("DB_USER", "postgres")
	config.Database.Password = os.Getenv("DB_PASSWORD")
	config.Database.Name = os.Getenv("DB_NAME")
	config.Database.SSLMode = envOr("DB_SSLMODE", "disable")

	config.BaseURL = strings.TrimSuffix(envOr("BASE_URL", "http://localhost:9998"), "/")
	config.FrontendURL = strings.TrimSuffix(envOr("FRONTEND_URL", "http://localhost:5173"), "/")

	config.Image = envOr("ENV_IMAGE", buildImage)

	// Sharing the API port would put /metrics back behind the public Ingress.
	if config.Server.MetricsPort == "" || config.Server.MetricsPort == config.Server.Port {
		return nil, fmt.Errorf("config: server.metrics_port (%q) must be set and differ from server.port (%q)",
			config.Server.MetricsPort, config.Server.Port)
	}

	return config, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// envIntOr reports a malformed value rather than falling back to the default:
// a typo in DB_PORT should fail, not quietly connect somewhere else.
func envIntOr(key string, fallback int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("config: %s is not an integer: %w", key, err)
	}
	return v, nil
}
