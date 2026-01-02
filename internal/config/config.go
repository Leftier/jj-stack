package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Config represents the .jj-stack.toml configuration
type Config struct {
	Bitbucket BitbucketConfig `toml:"bitbucket"`
	Defaults  DefaultsConfig  `toml:"defaults"`
}

// BitbucketConfig contains Bitbucket connection settings
type BitbucketConfig struct {
	BaseURL    string `toml:"base_url"`
	Project    string `toml:"project"`
	Repository string `toml:"repository"`
}

// DefaultsConfig contains default settings
type DefaultsConfig struct {
	Trunk        string `toml:"trunk"`
	MaxStackSize int    `toml:"max_stack_size"`
}

// Load reads the configuration from a file and environment variables
func Load(path string) (*Config, error) {
	cfg := &Config{
		Defaults: DefaultsConfig{
			Trunk:        "master",
			MaxStackSize: 5,
		},
	}

	// Try to load from file
	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
	}

	// Override with environment variables
	if url := os.Getenv("BITBUCKET_URL"); url != "" {
		cfg.Bitbucket.BaseURL = url
	}

	return cfg, nil
}

// Save writes the configuration to a file
func Save(cfg Config, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	return encoder.Encode(cfg)
}

// GetToken returns the Bitbucket API token from environment
func GetToken() string {
	return os.Getenv("BITBUCKET_TOKEN")
}

// Validate checks that required configuration is present
func (c *Config) Validate() error {
	if c.Bitbucket.BaseURL == "" {
		return fmt.Errorf("bitbucket base_url is required (set in config or BITBUCKET_URL env var)")
	}
	if c.Bitbucket.Project == "" {
		return fmt.Errorf("bitbucket project is required")
	}
	if c.Bitbucket.Repository == "" {
		return fmt.Errorf("bitbucket repository is required")
	}
	if GetToken() == "" {
		return fmt.Errorf("BITBUCKET_TOKEN environment variable is required")
	}
	return nil
}
