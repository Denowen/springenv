package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaultsWhenMissing(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.EnvFile != ".env.example" {
		t.Errorf("EnvFile = %q, want .env.example", cfg.EnvFile)
	}
	if cfg.ReadmeFile != "README.md" {
		t.Errorf("ReadmeFile = %q, want README.md", cfg.ReadmeFile)
	}
	if cfg.GroupBy != GroupByRequired {
		t.Errorf("GroupBy = %q, want required", cfg.GroupBy)
	}
	if !cfg.ConfigPropertiesEnabled() {
		t.Errorf("ConfigPropertiesEnabled = false, want true")
	}
	if !cfg.MaskSecretsEnabled() {
		t.Errorf("MaskSecretsEnabled = false, want true")
	}
}

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	content := `
envFile: config/.env.template
readmeFile: docs/CONFIG.md
groupBy: prefix
includeTests: true
configProperties: false
maskSecrets: false
strictSecrets: true
includeSpringProps: true
ignoreVars:
  - LOCAL_DEBUG_*
ignorePaths:
  - generated
sensitivePatterns:
  - WEBHOOK
`
	if err := os.WriteFile(filepath.Join(dir, ".springenv.yml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.EnvFile != "config/.env.template" {
		t.Errorf("EnvFile = %q", cfg.EnvFile)
	}
	if cfg.ReadmeFile != "docs/CONFIG.md" {
		t.Errorf("ReadmeFile = %q", cfg.ReadmeFile)
	}
	if cfg.GroupBy != GroupByPrefix {
		t.Errorf("GroupBy = %q", cfg.GroupBy)
	}
	if !cfg.IncludeTests || !cfg.StrictSecrets || !cfg.IncludeSpringProps {
		t.Errorf("expected boolean flags to be true")
	}
	if cfg.ConfigPropertiesEnabled() {
		t.Errorf("ConfigPropertiesEnabled = true, want false")
	}
	if cfg.MaskSecretsEnabled() {
		t.Errorf("MaskSecretsEnabled = true, want false")
	}
	if len(cfg.IgnoreVars) != 1 || cfg.IgnoreVars[0] != "LOCAL_DEBUG_*" {
		t.Errorf("IgnoreVars = %v", cfg.IgnoreVars)
	}
	if len(cfg.SensitivePatterns) != 1 || cfg.SensitivePatterns[0] != "WEBHOOK" {
		t.Errorf("SensitivePatterns = %v", cfg.SensitivePatterns)
	}
}

func TestLoadInvalidGroupBy(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".springenv.yml"), []byte("groupBy: invalid\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir, ""); err == nil {
		t.Fatal("expected error for invalid groupBy")
	}
}

func TestLoadExplicitMissingFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir, "missing.yml"); err == nil {
		t.Fatal("expected error for missing explicit config file")
	}
}
