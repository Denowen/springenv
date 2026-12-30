package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Valid grouping modes for generated .env.example files.
const (
	GroupByRequired = "required"
	GroupByPrefix   = "prefix"
	GroupByProfile  = "profile"
	GroupByNone     = "none"
)

// Config holds user-configurable options loaded from an optional .springenv.yml file.
type Config struct {
	EnvFile            string   `yaml:"envFile"`
	ReadmeFile         string   `yaml:"readmeFile"`
	GroupBy            string   `yaml:"groupBy"`
	IncludeTests       bool     `yaml:"includeTests"`
	ConfigProperties   *bool    `yaml:"configProperties"`
	MaskSecrets        *bool    `yaml:"maskSecrets"`
	StrictSecrets      bool     `yaml:"strictSecrets"`
	IncludeSpringProps bool     `yaml:"includeSpringProps"`
	IgnoreVars         []string `yaml:"ignoreVars"`
	IgnorePaths        []string `yaml:"ignorePaths"`
	SensitivePatterns  []string `yaml:"sensitivePatterns"`
}

func boolPtr(v bool) *bool { return &v }

// Default returns the built-in zero-config defaults.
func Default() Config {
	return Config{
		EnvFile:            ".env.example",
		ReadmeFile:         "README.md",
		GroupBy:            GroupByRequired,
		IncludeTests:       false,
		ConfigProperties:   boolPtr(true),
		MaskSecrets:        boolPtr(true),
		StrictSecrets:      false,
		IncludeSpringProps: false,
	}
}

// ConfigPropertiesEnabled returns whether @ConfigurationProperties scanning is enabled.
func (c Config) ConfigPropertiesEnabled() bool {
	if c.ConfigProperties == nil {
		return true
	}
	return *c.ConfigProperties
}

// MaskSecretsEnabled returns whether sensitive hardcoded defaults should be masked.
func (c Config) MaskSecretsEnabled() bool {
	if c.MaskSecrets == nil {
		return true
	}
	return *c.MaskSecrets
}

// Validate checks that configuration values are valid.
func (c Config) Validate() error {
	switch c.GroupBy {
	case GroupByRequired, GroupByPrefix, GroupByProfile, GroupByNone:
		return nil
	default:
		return fmt.Errorf("invalid groupBy %q: must be one of required, prefix, profile, none", c.GroupBy)
	}
}

// Load reads an optional .springenv.yml (or .springenv.yaml) file from rootDir,
// or from explicitPath if provided. Missing default config files return Default().
func Load(rootDir, explicitPath string) (Config, error) {
	cfg := Default()

	var target string
	if explicitPath != "" {
		if filepath.IsAbs(explicitPath) {
			target = explicitPath
		} else {
			target = filepath.Join(rootDir, explicitPath)
		}
		if _, err := os.Stat(target); err != nil {
			return cfg, fmt.Errorf("read config %q: %w", explicitPath, err)
		}
	} else {
		for _, candidate := range []string{".springenv.yml", ".springenv.yaml"} {
			p := filepath.Join(rootDir, candidate)
			if _, err := os.Stat(p); err == nil {
				target = p
				break
			} else if !errors.Is(err, os.ErrNotExist) {
				return cfg, fmt.Errorf("stat config %q: %w", candidate, err)
			}
		}
	}

	if target == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(target)
	if err != nil {
		return cfg, fmt.Errorf("read config %q: %w", target, err)
	}
	if len(data) == 0 {
		return cfg, nil
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %q: %w", target, err)
	}

	if cfg.EnvFile == "" {
		cfg.EnvFile = ".env.example"
	}
	if cfg.ReadmeFile == "" {
		cfg.ReadmeFile = "README.md"
	}
	if cfg.GroupBy == "" {
		cfg.GroupBy = GroupByRequired
	}
	if cfg.ConfigProperties == nil {
		cfg.ConfigProperties = boolPtr(true)
	}
	if cfg.MaskSecrets == nil {
		cfg.MaskSecrets = boolPtr(true)
	}

	if err := cfg.Validate(); err != nil {
		return cfg, err
	}

	return cfg, nil
}
