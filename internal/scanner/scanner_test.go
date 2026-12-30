package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Denowen/springenv/internal/config"
	"github.com/Denowen/springenv/internal/model"
)

func TestScanIgnoresDotEnvAndDeduplicates(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, filepath.Join(dir, ".env"), "TOP_SECRET_REAL_ENV=supersecret\n")
	writeFile(t, filepath.Join(dir, "src/main/resources/application.yml"), `
spring:
  application:
    name: demo
  datasource:
    url: jdbc:postgresql://${DB_HOST:localhost}:5432/app
    password: ${DB_PASSWORD:password123}
app:
  mail:
    smtp-host: ${SMTP_HOST:localhost}
    smtp-port: 587
`)
	writeFile(t, filepath.Join(dir, "src/main/java/MailProperties.java"), `
@ConfigurationProperties(prefix = "app.mail")
public class MailProperties {
    /** SMTP server host */
    @NotBlank
    private String smtpHost;
    private int smtpPort;
}
`)
	writeFile(t, filepath.Join(dir, "src/test/resources/application-test.yml"), `
test:
  flag: ${TEST_ONLY_VAR:true}
`)

	res, err := Scan(dir, Options{Config: config.Default()})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	byName := make(map[string]model.EnvVar)
	for _, v := range res.Variables {
		byName[v.Name] = v
	}

	if _, exists := byName["TOP_SECRET_REAL_ENV"]; exists {
		t.Errorf(".env file must never be scanned")
	}
	if _, exists := byName["TEST_ONLY_VAR"]; exists {
		t.Errorf("src/test should be skipped by default")
	}
	// APP_MAIL_SMTP_HOST must NOT duplicate SMTP_HOST because app.mail.smtp-host is bound to ${SMTP_HOST}.
	if _, dup := byName["APP_MAIL_SMTP_HOST"]; dup {
		t.Errorf("expected APP_MAIL_SMTP_HOST to merge into SMTP_HOST, not duplicate")
	}
	smtpHost, ok := byName["SMTP_HOST"]
	if !ok {
		t.Fatalf("expected SMTP_HOST in scan result: %+v", byName)
	}
	if smtpHost.Description != "SMTP server host" {
		t.Errorf("expected merged description on SMTP_HOST, got %q", smtpHost.Description)
	}
	if smtpHost.Required {
		t.Errorf("SMTP_HOST has YAML default 'localhost', so should not be required")
	}

	// APP_MAIL_SMTP_PORT should inherit literal YAML default "587".
	smtpPort, ok := byName["APP_MAIL_SMTP_PORT"]
	if !ok || smtpPort.Default != "587" {
		t.Errorf("expected APP_MAIL_SMTP_PORT with default 587, got %+v", smtpPort)
	}

	// DB_PASSWORD should be flagged as a hardcoded secret.
	dbPass, ok := byName["DB_PASSWORD"]
	if !ok || !dbPass.HardcodedSecret {
		t.Errorf("expected DB_PASSWORD to be flagged HardcodedSecret, got %+v", dbPass)
	}
	foundWarn := false
	for _, w := range res.Warnings {
		if w.Code == model.WarningHardcodedSecret && w.Variable == "DB_PASSWORD" {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Errorf("expected HARDCODED_SECRET warning for DB_PASSWORD, got %+v", res.Warnings)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanDetectsHardcodedSecretInNonDefaultProfile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "src/main/resources/application.yml"), `
auth:
  secret: ${API_SECRET:<changeme>}
`)
	writeFile(t, filepath.Join(dir, "src/main/resources/application-prod.yml"), `
auth:
  secret: ${API_SECRET:prod-secret-123}
`)

	res, err := Scan(dir, Options{Config: config.Default()})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	var apiSecret *model.EnvVar
	for i := range res.Variables {
		if res.Variables[i].Name == "API_SECRET" {
			apiSecret = &res.Variables[i]
		}
	}
	if apiSecret == nil || !apiSecret.HardcodedSecret {
		t.Fatalf("expected API_SECRET to be flagged HardcodedSecret even when default profile uses placeholder, got %+v", apiSecret)
	}

	foundProdWarn := false
	for _, w := range res.Warnings {
		if w.Code == model.WarningHardcodedSecret && w.Variable == "API_SECRET" && w.File == "src/main/resources/application-prod.yml" {
			foundProdWarn = true
		}
	}
	if !foundProdWarn {
		t.Errorf("expected HARDCODED_SECRET warning pointing to application-prod.yml, got %+v", res.Warnings)
	}
}

func TestScanProfileFilterAppliesBeforeMerge(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "src/main/resources/application.yml"), `
db:
  host: ${DB_HOST:localhost}
`)
	writeFile(t, filepath.Join(dir, "src/main/resources/application-dev.yml"), `
db:
  host: ${DB_HOST:dev-db.local}
dev:
  flag: ${DEV_ONLY_FLAG:true}
`)
	writeFile(t, filepath.Join(dir, "src/main/resources/application-prod.yml"), `
db:
  host: ${DB_HOST:prod-db.internal}
prod:
  replicas: ${PROD_REPLICAS:3}
`)

	res, err := Scan(dir, Options{Config: config.Default(), Profile: "prod"})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	byName := make(map[string]model.EnvVar)
	for _, v := range res.Variables {
		byName[v.Name] = v
	}

	if _, exists := byName["DEV_ONLY_FLAG"]; exists {
		t.Errorf("DEV_ONLY_FLAG must not appear when Profile=prod")
	}
	if _, exists := byName["PROD_REPLICAS"]; !exists {
		t.Errorf("expected PROD_REPLICAS when Profile=prod")
	}
	dbHost, ok := byName["DB_HOST"]
	if !ok {
		t.Fatalf("expected DB_HOST in result")
	}
	if dbHost.Default != "prod-db.internal" {
		t.Errorf("DB_HOST default = %q, want prod-db.internal", dbHost.Default)
	}
	for _, p := range dbHost.Profiles {
		if p == "dev" {
			t.Errorf("dev profile leaked into DB_HOST.Profiles: %v", dbHost.Profiles)
		}
	}
	for _, src := range dbHost.Sources {
		if src.File == "src/main/resources/application-dev.yml" {
			t.Errorf("application-dev.yml leaked into DB_HOST.Sources: %+v", dbHost.Sources)
		}
	}
}

func TestScanIgnoresNonSpringApplicationFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "src/main/resources/application.yml"), "app:\n  env: ${REAL_VAR:ok}\n")
	writeFile(t, filepath.Join(dir, "src/main/resources/applications.yml"), "fake:\n  v: ${FAKE_YAML_VAR:bad}\n")
	writeFile(t, filepath.Join(dir, "src/main/resources/applicationInfo.yml"), "fake:\n  v: ${FAKE_INFO_VAR:bad}\n")
	writeFile(t, filepath.Join(dir, "src/main/resources/application_backup.properties"), "fake=${FAKE_PROP_VAR:bad}\n")
	writeFile(t, filepath.Join(dir, "src/main/resources/application-.yml"), "fake:\n  v: ${FAKE_EMPTY_PROF:bad}\n")

	res, err := Scan(dir, Options{Config: config.Default()})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(res.Variables) != 1 || res.Variables[0].Name != "REAL_VAR" {
		t.Errorf("expected only REAL_VAR, got %+v", res.Variables)
	}
}
