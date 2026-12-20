package defaults

// Fallbacks, if not defined in .env

const (
	DefaultPages int    = 5      // How many pages to scrape by default (if unspecified in request).
	Concurrency  bool   = false  // Whether to run scraping in async. Can result in blocked requests.
	RateLimit    string = "1500" // Delay in milliseconds between sending requests.
	Caching      bool   = false  // Whether to cache scraping results in the backend.
	Port         string = "8080" // Server port to use for serving HTTP requests.
)
