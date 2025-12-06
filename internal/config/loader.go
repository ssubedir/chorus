package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
)

// LoadConfig loads configuration from file only
func LoadConfig(configPath string) (*Config, error) {
	config := DefaultConfig()

	// Load from file if specified
	if configPath != "" {
		if err := loadFromFile(config, configPath); err != nil {
			return nil, fmt.Errorf("failed to load config from file: %v", err)
		}
	}

	return config, nil
}

func loadFromFile(config *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	// Try JSON first
	if err := json.Unmarshal(data, config); err == nil {
		return nil
	}

	// Try YAML if JSON fails
	return yaml.Unmarshal(data, config)
}
