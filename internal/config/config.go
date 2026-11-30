package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// Config holds validated runtime configuration loaded from environment variables.
type Config struct {
	Host                string
	Port                string
	AppEnv              string
	CookieSecure        bool
	SiteURL             string
	ContactEmail        string
	GitHubURL           string
	CVURL               string
	HostLabel           string
	TelemetryFullKernel bool
	DatabaseURL         string
	ValkeyURL           string
}

// Load parses configuration from environment variables with safe defaults.
func Load() (Config, error) {
	port := getEnv("PORT", "8080")
	port = strings.TrimPrefix(port, ":")

	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return Config{}, fmt.Errorf("invalid PORT %q: must be 1..65535", port)
	}

	appEnv := strings.ToLower(getEnv("APP_ENV", "development"))
	cookieSecure := getEnvBool("COOKIE_SECURE", appEnv == "production")

	return Config{
		Host:                getEnv("HOST", "0.0.0.0"),
		Port:                port,
		AppEnv:              appEnv,
		CookieSecure:        cookieSecure,
		SiteURL:             strings.TrimRight(getEnv("SITE_URL", "http://localhost:"+port), "/"),
		ContactEmail:        getEnv("CONTACT_EMAIL", "ngxid18@gmail.com"),
		GitHubURL:           getEnv("GITHUB_URL", "https://github.com/NGxID18"),
		CVURL:               strings.TrimSpace(os.Getenv("CV_URL")),
		HostLabel:           strings.TrimSpace(os.Getenv("HOST_LABEL")),
		TelemetryFullKernel: getEnvBool("TELEMETRY_FULL_KERNEL", false),
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		ValkeyURL:           strings.TrimSpace(os.Getenv("VALKEY_URL")),
	}, nil
}

// Addr returns the host:port address suitable for net.Listen and http.Server.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, c.Port)
}

// IsDevelopment reports whether the application runs in development mode.
func (c Config) IsDevelopment() bool {
	return c.AppEnv == "development" || c.AppEnv == "dev"
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			return trimmed
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return fallback
	}
	return parsed
}
