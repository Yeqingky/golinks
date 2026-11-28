package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	_ "time/tzdata"
)

// DefaultDatabaseURL points at the documented golink defaults.
const DefaultDatabaseURL = "postgresql://golink:golink@127.0.0.1:5432/golink"

// Config holds only bootstrap settings. Administrator credentials, links and
// every editable value live in PostgreSQL behind the web UI.
type Config struct {
	DatabaseURL   string
	ListenHost    string
	Port          int
	Timezone      *time.Location
	RedisEnabled  bool
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	GeoIPDir      string
}

// Load resolves settings from environment variables, then applies command line
// flags on top. args is normally os.Args[1:].
func Load(args []string) (Config, error) {
	dbDefault := envOrDefault("DATABASE_URL", DefaultDatabaseURL)
	hostDefault := envOrDefault("LISTEN_HOST", "127.0.0.1")
	portDefault, err := envInt("PORT", 8080)
	if err != nil {
		return Config{}, err
	}
	timezoneDefault := envOrDefault("TIMEZONE", "Asia/Singapore")
	redisDefault, err := envBool("REDIS_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	redisAddrDefault := envOrDefault("REDIS_ADDR", "127.0.0.1:6379")
	redisDBDefault, err := envInt("REDIS_DB", 0)
	if err != nil {
		return Config{}, err
	}
	geoipDirDefault := envOrDefault("GEOIP_DIR", "./data/geoip")

	fs := flag.NewFlagSet("golinks", flag.ContinueOnError)
	databaseURL := fs.String("database-url", dbDefault, "PostgreSQL connection string")
	host := fs.String("host", hostDefault, "HTTP listen host")
	port := fs.Int("port", portDefault, "HTTP listen port")
	timezone := fs.String("timezone", timezoneDefault, "IANA timezone used for analytics")
	redisEnabled := fs.Bool("redis-enabled", redisDefault, "enable the Redis link cache")
	redisAddr := fs.String("redis-addr", redisAddrDefault, "Redis host:port")
	redisPassword := fs.String("redis-secret", os.Getenv("REDIS_PASSWORD"), "Redis secret")
	redisDB := fs.Int("redis-db", redisDBDefault, "Redis database index")
	geoipDir := fs.String("geoip-dir", geoipDirDefault, "directory holding the downloaded GeoIP mmdb")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if *host == "" {
		return Config{}, fmt.Errorf("listen host must not be empty")
	}
	if *port < 1 || *port > 65535 {
		return Config{}, fmt.Errorf("port must be between 1 and 65535")
	}
	if *redisDB < 0 {
		return Config{}, fmt.Errorf("REDIS_DB must not be negative")
	}
	if *geoipDir == "" {
		return Config{}, fmt.Errorf("GEOIP_DIR must not be empty")
	}

	location, err := time.LoadLocation(*timezone)
	if err != nil {
		return Config{}, fmt.Errorf("invalid TIMEZONE %q: %w", *timezone, err)
	}

	return Config{
		DatabaseURL:   *databaseURL,
		ListenHost:    *host,
		Port:          *port,
		Timezone:      location,
		RedisEnabled:  *redisEnabled,
		RedisAddr:     *redisAddr,
		RedisPassword: *redisPassword,
		RedisDB:       *redisDB,
		GeoIPDir:      *geoipDir,
	}, nil
}

func envOrDefault(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return value, nil
}

func envBool(key string, fallback bool) (bool, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false: %w", key, err)
	}
	return value, nil
}
