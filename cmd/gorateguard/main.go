// GoRateGuard — A lightweight HTTP reverse proxy with pluggable rate limiting.
//
// This is the entry point. It loads configuration, sets up rate limiters
// for each endpoint, wraps the reverse proxy with rate limiting middleware,
// and starts the HTTP server with pprof endpoints enabled.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // Register pprof handlers on DefaultServeMux
	"net/url"
	"os"
	"time"

	"github.com/karthikSunkari/GoRateGuard/internal/config"
	"github.com/karthikSunkari/GoRateGuard/internal/limiter"
	"github.com/karthikSunkari/GoRateGuard/internal/middleware"
	"github.com/karthikSunkari/GoRateGuard/internal/proxy"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	targetURL, err := url.Parse(cfg.Server.Target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing target URL: %v\n", err)
		os.Exit(1)
	}

	// Build per-endpoint rate limiters.
	endpointLimiters := make([]middleware.EndpointLimiter, 0, len(cfg.Endpoints))
	for _, ep := range cfg.Endpoints {
		rl, limiterErr := createLimiter(ep.Strategy, ep.Requests, ep.Window, ep.Rate, ep.Burst, cfg)
		if limiterErr != nil {
			fmt.Fprintf(os.Stderr, "error creating limiter for %s: %v\n", ep.Path, limiterErr)
			os.Exit(1)
		}
		endpointLimiters = append(endpointLimiters, middleware.EndpointLimiter{
			Path:    ep.Path,
			Limiter: rl,
		})
		log.Printf("endpoint %s → strategy=%s", ep.Path, ep.Strategy)
	}

	// Build default rate limiter.
	defaultLimiter, err := createLimiter(
		cfg.DefaultStrategy,
		cfg.DefaultLimit.Requests,
		cfg.DefaultLimit.Window,
		cfg.DefaultLimit.Rate,
		cfg.DefaultLimit.Burst,
		cfg,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating default limiter: %v\n", err)
		os.Exit(1)
	}

	// Set up reverse proxy.
	reverseProxy := proxy.New(targetURL)

	// Wrap with rate limiting middleware.
	handler := middleware.RateLimitMiddleware(endpointLimiters, defaultLimiter, reverseProxy)

	// Register pprof on the same mux.
	mux := http.NewServeMux()
	mux.Handle("/debug/pprof/", http.DefaultServeMux)
	mux.Handle("/", handler)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("GoRateGuard starting on %s → %s", addr, cfg.Server.Target)

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

// createLimiter builds a RateLimiter based on the strategy name and parameters.
func createLimiter(
	strategy string,
	requests int,
	windowStr string,
	rate float64,
	burst int,
	cfg *config.Config,
) (limiter.RateLimiter, error) {
	switch strategy {
	case "token_bucket":
		r := rate
		b := burst
		if r == 0 {
			r = cfg.DefaultLimit.Rate
		}
		if b == 0 {
			b = cfg.DefaultLimit.Burst
		}
		return limiter.NewTokenBucket(r, b), nil

	case "sliding_window":
		reqs := requests
		win := windowStr
		if reqs == 0 {
			reqs = cfg.DefaultLimit.Requests
		}
		if win == "" {
			win = cfg.DefaultLimit.Window
		}
		d, err := time.ParseDuration(win)
		if err != nil {
			return nil, fmt.Errorf("parsing window %q: %w", win, err)
		}
		return limiter.NewSlidingWindow(reqs, d), nil

	case "fixed_window":
		reqs := requests
		win := windowStr
		if reqs == 0 {
			reqs = cfg.DefaultLimit.Requests
		}
		if win == "" {
			win = cfg.DefaultLimit.Window
		}
		d, err := time.ParseDuration(win)
		if err != nil {
			return nil, fmt.Errorf("parsing window %q: %w", win, err)
		}
		return limiter.NewFixedWindow(reqs, d), nil

	default:
		return nil, fmt.Errorf("unknown strategy: %s", strategy)
	}
}
