package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DefaultPages    int           // How many pages to scrape by default (if unspecified in request).
	Concurrency     bool          // Whether to run scraping in async. Can result in blocked requests.
	RateLimit       time.Duration // Delay between sending requests.
	Caching         bool          // Whether to cache scraping results in the backend.
	Port            string        // Server port to use for serving HTTP requests.
	FlareSolverrURL *url.URL      // URL for the FlareSolver service
}

func Load() (Config, error) {
	// Docker loads env itself without creating an .env file, so an error here would be redundant
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("Bad .env file: %w", err)
	}

	// parse default ProxyURL
	flareDefaultURL, err := url.Parse("http://localhost:8191/v1")
	if err != nil {
		return Config{}, fmt.Errorf("could not parse default ProxyURL: %w\n", err)
	}

	// init with program defaults
	cfg := Config{
		DefaultPages:    3,
		Concurrency:     false,
		RateLimit:       2500 * time.Millisecond,
		Caching:         false,
		Port:            "8080",
		FlareSolverrURL: flareDefaultURL,
	}

	// load each from env
	// Go seems to be allergic to DRY, but this seems to be the simplest way to do this
	cfg.DefaultPages, err = parse("DEFAULT_PAGES", strconv.Atoi, cfg.DefaultPages)
	if err != nil {
		return Config{}, fmt.Errorf("could not do parse(): %w\n", err)
	}

	cfg.Concurrency, err = parse("USE_CONCURRENY", strconv.ParseBool, cfg.Concurrency)
	if err != nil {
		return Config{}, fmt.Errorf("could not do parse(): %w\n", err)
	}

	cfg.RateLimit, err = parse("RATE_LIMIT", parseDuration, cfg.RateLimit)
	if err != nil {
		return Config{}, fmt.Errorf("could not do parse(): %w\n", err)
	}

	cfg.Caching, err = parse("USE_CACHING", strconv.ParseBool, cfg.Caching)
	if err != nil {
		return Config{}, fmt.Errorf("could not do parse(): %w\n", err)
	}

	cfg.FlareSolverrURL, err = parse("FLARESOLVERR_URL", url.Parse, cfg.FlareSolverrURL)
	if err != nil {
		return Config{}, fmt.Errorf("could not do parse(): %w\n", err)
	}

	if envPort := os.Getenv("PORT"); envPort != "" {
		cfg.Port = envPort
	}

	return cfg, nil
}

func parse[T any](key string, parseFunc func(string) (T, error), fallback T) (T, error) {

	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}

	// nil-like value for early returns
	var zero T

	val, err := parseFunc(raw)
	if err != nil {
		return zero, fmt.Errorf("could not parse %s: %w", key, err)
	}

	return val, nil
}

// Env only has a numeric value in milliseconds, so we add 'ms' before parsing
func parseDuration(input string) (time.Duration, error) {
	return time.ParseDuration(input + "ms")
}
