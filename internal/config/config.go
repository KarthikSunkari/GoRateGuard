// Package config provides YAML-based configuration loading for GoRateGuard.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration for the GoRateGuard proxy.
type Config struct {
	Server          ServerConfig   `yaml:"server"`
	DefaultStrategy string         `yaml:"default_strategy"`
	Endpoints       []EndpointConfig `yaml:"endpoints"`
	DefaultLimit    DefaultLimit   `yaml:"default_limit"`
}

// ServerConfig holds the listening port and backend target URL.
type ServerConfig struct {
	Port   int    `yaml:"port"`
	Target string `yaml:"target"`
}

// EndpointConfig defines a per-path rate limiting rule.
type EndpointConfig struct {
	Path     string `yaml:"path"`
	Strategy string `yaml:"strategy"`
	Requests int    `yaml:"requests"`
	Window   string `yaml:"window"`
	Rate     float64 `yaml:"rate"`
	Burst    int    `yaml:"burst"`
}

// DefaultLimit provides fallback rate limiting parameters
// for paths not matched by any endpoint rule.
type DefaultLimit struct {
	Requests int     `yaml:"requests"`
	Window   string  `yaml:"window"`
	Rate     float64 `yaml:"rate"`
	Burst    int     `yaml:"burst"`
}

// WindowDuration parses the Window field as a time.Duration.
func (e *EndpointConfig) WindowDuration() (time.Duration, error) {
	if e.Window == "" {
		return 0, fmt.Errorf("window not specified for endpoint %s", e.Path)
	}
	return time.ParseDuration(e.Window)
}

// WindowDuration parses the Window field of the default limit as a time.Duration.
func (d *DefaultLimit) WindowDuration() (time.Duration, error) {
	if d.Window == "" {
		return 60 * time.Second, nil // sensible default
	}
	return time.ParseDuration(d.Window)
}

// Load reads the YAML file at the given path and returns a parsed Config.
// It validates required fields and applies sensible defaults.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	cfg.applyDefaults()
	return &cfg, nil
}

// validate checks that the configuration has all required fields.
func (c *Config) validate() error {
	if c.Server.Target == "" {
		return fmt.Errorf("server.target is required")
	}
	if c.Server.Port <= 0 {
		return fmt.Errorf("server.port must be positive")
	}

	validStrategies := map[string]bool{
		"token_bucket":   true,
		"sliding_window": true,
		"fixed_window":   true,
	}

	if c.DefaultStrategy != "" && !validStrategies[c.DefaultStrategy] {
		return fmt.Errorf("unknown default_strategy: %s", c.DefaultStrategy)
	}

	for i, ep := range c.Endpoints {
		if ep.Path == "" {
			return fmt.Errorf("endpoints[%d].path is required", i)
		}
		if ep.Strategy != "" && !validStrategies[ep.Strategy] {
			return fmt.Errorf("endpoints[%d] has unknown strategy: %s", i, ep.Strategy)
		}
	}

	return nil
}

// applyDefaults fills in missing values with sensible defaults.
func (c *Config) applyDefaults() {
	if c.DefaultStrategy == "" {
		c.DefaultStrategy = "token_bucket"
	}

	for i := range c.Endpoints {
		if c.Endpoints[i].Strategy == "" {
			c.Endpoints[i].Strategy = c.DefaultStrategy
		}
	}

	if c.DefaultLimit.Requests == 0 {
		c.DefaultLimit.Requests = 50
	}
	if c.DefaultLimit.Window == "" {
		c.DefaultLimit.Window = "60s"
	}
	if c.DefaultLimit.Rate == 0 {
		c.DefaultLimit.Rate = 5
	}
	if c.DefaultLimit.Burst == 0 {
		c.DefaultLimit.Burst = 10
	}
}
