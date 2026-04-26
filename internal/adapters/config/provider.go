package config

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"downtime-monitor/internal/core/domain"
)

// envsFlag is a custom flag type to handle multiple -env Label=URL arguments
type envsFlag []domain.Environment

func (e *envsFlag) String() string {
	return fmt.Sprint(*e)
}

func (e *envsFlag) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid format for -env, use Label=URL")
	}
	*e = append(*e, domain.Environment{Label: parts[0], URL: parts[1]})
	return nil
}

// Provider implements usecase.ConfigProvider
type Provider struct {
	cliEnvs    envsFlag
	configPath string
	Interval   time.Duration
}

// NewProvider initializes the provider and defines flags
func NewProvider() *Provider {
	p := &Provider{}
	flag.Var(&p.cliEnvs, "env", "Environment to monitor in Label=URL format")
	flag.StringVar(&p.configPath, "config", "config.json", "Path to JSON config file")
	flag.DurationVar(&p.Interval, "interval", 1*time.Minute, "Check interval (e.g., 30s, 5m)")
	return p
}

// Parse parses the CLI flags
func (p *Provider) Parse() {
	flag.Parse()
}

// Load reads and merges configurations from file and CLI flags
func (p *Provider) Load() ([]domain.Environment, error) {
	var finalEnvs []domain.Environment

	// 1. Try to load from JSON file first
	fileEnvs, err := p.loadConfigFromFile(p.configPath)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("Error loading config file: %v\n", err)
		}
	} else {
		finalEnvs = append(finalEnvs, fileEnvs...)
	}

	// 2. Append any environments passed via CLI flags
	finalEnvs = append(finalEnvs, p.cliEnvs...)

	if len(finalEnvs) == 0 {
		return nil, fmt.Errorf("no environments found in %s or provided via -env flags", p.configPath)
	}

	return finalEnvs, nil
}

func (p *Provider) loadConfigFromFile(filename string) ([]domain.Environment, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var config []domain.Environment
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, err
	}
	return config, nil
}

// Usage prints the flag usage
func (p *Provider) Usage() {
	flag.Usage()
}
