package config

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type App struct {
	Name               string
	Port               string
	Env                string
	CORSAllowedOrigins string
	MaxBodySize        int64
	MaxMultipartSize   int64
}

type Observability struct {
	LogLevel  string
	LogFormat string
}

type Config struct {
	App           App
	Observability Observability
}

func LoadConfig() *Config {
	// Containers get their variables from the environment, so a missing .env is fine.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("Error loading .env file: %v", err)
	}

	cnf := &Config{
		App: App{
			Name:               getEnvOptional("APP_NAME", "Crawlify"),
			Port:               getEnvOptional("PORT", "8080"),
			Env:                getEnvOptional("ENV", "development"),
			CORSAllowedOrigins: getEnvOptional("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
			MaxBodySize:        getEnvInt64("MAX_BODY_SIZE_MB", 4) << 20,
			MaxMultipartSize:   getEnvInt64("MAX_MULTIPART_SIZE_MB", 20) << 20,
		},
		Observability: Observability{
			LogLevel:  strings.ToLower(getEnvOptional("LOG_LEVEL", "info")),
			LogFormat: strings.ToLower(getEnvOptional("LOG_FORMAT", "")),
		},
	}

	if cnf.App.Production() {
		cnf.App.CORSAllowedOrigins = productionOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	}

	return cnf
}

func (a App) Production() bool {
	return strings.EqualFold(strings.TrimSpace(a.Env), "production")
}

func productionOrigins(list string) string {
	if strings.TrimSpace(list) == "" {
		log.Fatalf("CORS_ALLOWED_ORIGINS must be set in production")
	}
	var kept []string
	for _, origin := range strings.Split(list, ",") {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		switch {
		case origin == "":
		case strings.Contains(origin, "*"):
			log.Fatalf("CORS_ALLOWED_ORIGINS must not contain a wildcard in production")
		case isLocalOrigin(origin):
			log.Printf("CORS_ALLOWED_ORIGINS: ignoring %s in production", origin)
		default:
			kept = append(kept, origin)
		}
	}
	if len(kept) == 0 {
		log.Fatalf("CORS_ALLOWED_ORIGINS has no public origin in production")
	}
	return strings.Join(kept, ",")
}

func isLocalOrigin(origin string) bool {
	host := strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://")
	host, _, _ = strings.Cut(host, ":")
	return host == "localhost" || host == "127.0.0.1" || host == "[::1]" || host == "0.0.0.0"
}

func getEnvOptional(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n <= 0 {
		log.Fatalf("Env variable %s must be a positive integer", key)
	}
	return n
}

