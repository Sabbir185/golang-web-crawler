package config

import (
	"errors"
	"io/fs"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type App struct {
	Name               string
	Port               string
	Env                string
	CORSAllowedOrigins []string
	MaxBodySize        int64
	TrustProxy         bool
}

type Observability struct {
	LogLevel  string
	LogFormat string
}

type DB struct {
	Url            string
	MigrationsPath string
}

type Crawl struct {
	MaxItemsPerJob  int
	MaxActiveJobs   int
	MaxJobsPerIP    int
	MaxJobsPerDay   int
	Concurrency     int
	Delay           time.Duration
	RequestTimeout  time.Duration
	MaxPageSize     int64
	BotName         string
	RetentionPeriod time.Duration
	BrowserPath     string
	BrowserSandbox  bool
}

type Config struct {
	App           App
	DB            DB
	Crawl         Crawl
	Observability Observability
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("Error loading .env file: %v", err)
	}

	cnf := &Config{
		App: App{
			Name:               getEnvOptional("APP_NAME", "Crawlify"),
			Port:               getEnvOptional("PORT", "8080"),
			Env:                getEnvOptional("ENV", "development"),
			CORSAllowedOrigins: parseOrigins(getEnvOptional("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
			MaxBodySize:        getEnvInt64("MAX_BODY_SIZE_MB", 4) << 20,
			TrustProxy:         getEnvBool("TRUST_PROXY", false),
		},
		DB: DB{
			Url:            getEnvRequired("DATABASE_URL"),
			MigrationsPath: getEnvOptional("MIGRATIONS_PATH", "migrations"),
		},
		Crawl: Crawl{
			MaxItemsPerJob:  getEnvInt("MAX_ITEMS_PER_JOB", 300),
			MaxActiveJobs:   getEnvInt("MAX_ACTIVE_JOBS", 2),
			MaxJobsPerIP:    getEnvInt("MAX_JOBS_PER_IP_PER_DAY", 5),
			MaxJobsPerDay:   getEnvInt("MAX_JOBS_PER_DAY", 30),
			Concurrency:     getEnvInt("CRAWL_CONCURRENCY", 3),
			Delay:           time.Duration(getEnvInt("CRAWL_DELAY_MS", 2000)) * time.Millisecond,
			RequestTimeout:  time.Duration(getEnvInt("CRAWL_TIMEOUT_SECONDS", 25)) * time.Second,
			MaxPageSize:     getEnvInt64("MAX_PAGE_SIZE_MB", 10) << 20,
			BotName:         getEnvOptional("CRAWLER_BOT_NAME", "CrawlifyBot"),
			BrowserPath:     getEnvOptional("BROWSER_PATH", ""),
			BrowserSandbox:  getEnvBool("BROWSER_SANDBOX", true),
			RetentionPeriod: time.Duration(getEnvInt("JOB_RETENTION_DAYS", 7)) * 24 * time.Hour,
		},
		Observability: Observability{
			LogLevel:  strings.ToLower(getEnvOptional("LOG_LEVEL", "info")),
			LogFormat: strings.ToLower(getEnvOptional("LOG_FORMAT", "")),
		},
	}

	if cnf.App.Production() {
		cnf.App.CORSAllowedOrigins = productionOrigins(parseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")))
	}

	return cnf
}

func (a App) Production() bool {
	return strings.EqualFold(strings.TrimSpace(a.Env), "production")
}

func (d DB) MigrationUrl() string {
	_, address, _ := strings.Cut(d.Url, "://")
	return "pgx5://" + address
}

func parseOrigins(list string) []string {
	var origins []string
	for _, origin := range strings.Split(list, ",") {
		if origin = strings.TrimRight(strings.TrimSpace(origin), "/"); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}

func productionOrigins(origins []string) []string {
	if len(origins) == 0 {
		log.Fatalf("CORS_ALLOWED_ORIGINS must be set in production")
	}
	var public []string
	for _, origin := range origins {
		if strings.Contains(origin, "*") {
			log.Fatalf("CORS_ALLOWED_ORIGINS must not contain a wildcard in production")
		}
		if isLocalOrigin(origin) {
			log.Printf("CORS_ALLOWED_ORIGINS: ignoring %s in production", origin)
			continue
		}
		public = append(public, origin)
	}
	if len(public) == 0 {
		log.Fatalf("CORS_ALLOWED_ORIGINS has no public origin in production")
	}
	return public
}

func isLocalOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	switch parsed.Hostname() {
	case "localhost", "127.0.0.1", "::1", "0.0.0.0":
		return true
	}
	return false
}

func getEnvOptional(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvRequired(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Env variable %s is required", key)
	}
	return value
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		log.Fatalf("Env variable %s must be true or false", key)
	}
	return enabled
}

func getEnvInt(key string, fallback int) int {
	return int(getEnvInt64(key, int64(fallback)))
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
