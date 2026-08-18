package config

import (
	"fmt"
	"os"
	"strings"
)

// Config gathers the runtime knobs for the scheduler.
type Config struct {
	Dir  string
	Addr string
	Web  string
}

// FromEnv overlays environment variables on top of a base configuration.
func FromEnv(base Config) Config {
	if v := os.Getenv(envPrefix() + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(envPrefix() + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(envPrefix() + "_WEB"); v != "" {
		base.Web = v
	}
	return base
}

// Normalize fills in defaults and rejects obviously broken inputs.
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if strings.TrimSpace(c.Web) == "" {
		c.Web = "web"
	}
	if !ValidAddr(c.Addr) {
		return c, fmt.Errorf("addr must include port: %q", c.Addr)
	}
	if !ValidDir(c.Dir) {
		return c, fmt.Errorf("invalid data dir: %q", c.Dir)
	}
	return c, nil
}

func envPrefix() string {
	return strings.ToUpper(strings.ReplaceAll("cronyard", "-", "_"))
}
