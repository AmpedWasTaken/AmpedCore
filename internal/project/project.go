package project

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/AmpedWasTaken/SCL"
)

type Config struct {
	Name string
	Target string
	Workers int
	TimeoutSeconds int
}

func Load(path string) (Config, error) {
	doc, err := scl.Load(path, scl.Schema{
		"project.name": {Kind: scl.String},
		"project.target": {Kind: scl.URL},
		"runtime.workers": {Kind: scl.Integer, Default: 4},
		"runtime.timeout_seconds": {Kind: scl.Integer, Default: 10},
	})
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		Name: doc.String("project.name"),
		Target: doc.String("project.target"),
		Workers: doc.Int("runtime.workers"),
		TimeoutSeconds: doc.Int("runtime.timeout_seconds"),
	}
	if strings.TrimSpace(cfg.Name) == "" {
		return Config{}, fmt.Errorf("project.name is required")
	}
	u, err := url.Parse(cfg.Target)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return Config{}, fmt.Errorf("project.target must be an HTTP(S) URL without credentials or a fragment")
	}
	if cfg.Workers < 1 || cfg.Workers > 16 || cfg.TimeoutSeconds < 1 || cfg.TimeoutSeconds > 60 {
		return Config{}, fmt.Errorf("runtime workers must be 1..16 and timeout_seconds 1..60")
	}
	return cfg, nil
}
