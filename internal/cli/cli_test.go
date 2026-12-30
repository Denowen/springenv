package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateAndCheckFlow(t *testing.T) {
	dir := t.TempDir()
	ymlPath := filepath.Join(dir, "src/main/resources/application.yml")
	if err := os.MkdirAll(filepath.Dir(ymlPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ymlPath, []byte("db:\n  host: ${DB_HOST:localhost}\n  pass: ${DB_PASSWORD}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Check before generate should fail with exit code 1.
	var out, errBuf bytes.Buffer
	if code := Run([]string{"check", dir}, &out, &errBuf); code != 1 {
		t.Fatalf("check before generate exit code = %d, want 1 (stderr=%s)", code, errBuf.String())
	}

	// Generate .env.example and update README.md.
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"generate", "--update-readme", dir}, &out, &errBuf); code != 0 {
		t.Fatalf("generate exit code = %d, want 0 (stderr=%s)", code, errBuf.String())
	}

	// Check immediately after should pass with exit code 0.
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"check", dir}, &out, &errBuf); code != 0 {
		t.Fatalf("check after generate exit code = %d, want 0 (stderr=%s)", code, errBuf.String())
	}

	// Modify application.yml -> check should detect drift.
	if err := os.WriteFile(ymlPath, []byte("db:\n  host: ${DB_HOST:localhost}\n  pass: ${DB_PASSWORD}\n  port: ${DB_PORT:5432}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"check", dir}, &out, &errBuf); code != 1 {
		t.Fatalf("check after drift exit code = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "DB_PORT") {
		t.Errorf("expected drift message to mention DB_PORT, got:\n%s", errBuf.String())
	}
}

func TestStrictSecretsExitCode(t *testing.T) {
	dir := t.TempDir()
	ymlPath := filepath.Join(dir, "src/main/resources/application.yml")
	if err := os.MkdirAll(filepath.Dir(ymlPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ymlPath, []byte("auth:\n  secret: ${JWT_SECRET:supersecret123}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if code := Run([]string{"generate", "--stdout", "--strict-secrets", dir}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on --strict-secrets, got %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "HARDCODED_SECRET") {
		t.Errorf("expected HARDCODED_SECRET warning, got:\n%s", errBuf.String())
	}
}

func TestUnknownCommandExitCode(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := Run([]string{"nonexistent"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 for unknown command, got %d", code)
	}
}

func TestPathBeforeFlagsOrdering(t *testing.T) {
	dir := t.TempDir()
	ymlPath := filepath.Join(dir, "src/main/resources/application.yml")
	if err := os.MkdirAll(filepath.Dir(ymlPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ymlPath, []byte("db:\n  host: ${DB_HOST:localhost}\n  pass: ${DB_PASSWORD}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# App\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if code := Run([]string{"generate", dir, "--update-readme", "--group-by", "prefix"}, &out, &errBuf); code != 0 {
		t.Fatalf("generate path-before-flags exit = %d, want 0 (stderr=%s)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"check", dir, "--update-readme", "--group-by", "prefix"}, &out, &errBuf); code != 0 {
		t.Fatalf("check path-before-flags exit = %d, want 0 (stderr=%s)", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"scan", dir, "--format", "json"}, &out, &errBuf); code != 0 {
		t.Fatalf("scan path-before-flags exit = %d, want 0 (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), `"name": "DB_HOST"`) {
		t.Errorf("expected JSON output with DB_HOST, got:\n%s", out.String())
	}
}

func TestScanFormatsAndFlags(t *testing.T) {
	dir := t.TempDir()
	ymlPath := filepath.Join(dir, "src/main/resources/application.yml")
	if err := os.MkdirAll(filepath.Dir(ymlPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ymlPath, []byte(`
db:
  host: ${DB_HOST:localhost}
  pass: ${DB_PASSWORD:prodsecret}
---
spring.config.activate.on-profile: prod
db:
  host: ${DB_HOST:prod-db.internal}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	javaPath := filepath.Join(dir, "src/main/java/MailProperties.java")
	if err := os.MkdirAll(filepath.Dir(javaPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(javaPath, []byte(`
@ConfigurationProperties("app.mail")
public class MailProperties {
    private String smtpHost = "localhost";
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	// Table format + --no-config-properties + --github-annotations
	var out, errBuf bytes.Buffer
	if code := Run([]string{"scan", dir, "--no-config-properties", "--github-annotations"}, &out, &errBuf); code != 0 {
		t.Fatalf("scan table exit = %d, want 0 (stderr=%s)", code, errBuf.String())
	}
	if strings.Contains(out.String(), "APP_MAIL_SMTP_HOST") {
		t.Errorf("expected APP_MAIL_SMTP_HOST excluded with --no-config-properties:\n%s", out.String())
	}
	if !strings.Contains(errBuf.String(), "::warning ") {
		t.Errorf("expected GitHub warning annotation, got:\n%s", errBuf.String())
	}

	// Markdown format + --profile prod
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"scan", dir, "--format", "markdown", "--profile", "prod"}, &out, &errBuf); code != 0 {
		t.Fatalf("scan markdown exit = %d, want 0 (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "`prod-db.internal`") {
		t.Errorf("expected prod override default in markdown output:\n%s", out.String())
	}

	// generate --check with --group-by profile & none
	for _, g := range []string{"prefix", "profile", "none"} {
		out.Reset()
		errBuf.Reset()
		if code := Run([]string{"generate", "--stdout", "--group-by", g, dir}, &out, &errBuf); code != 0 {
			t.Fatalf("generate --group-by %s exit = %d (stderr=%s)", g, code, errBuf.String())
		}
		if !strings.Contains(out.String(), "DB_HOST=") {
			t.Errorf("expected DB_HOST in --group-by %s output:\n%s", g, out.String())
		}
	}

	// version and help
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "springenv ") {
		t.Fatalf("version failed: code=%d out=%q", code, out.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "Usage:") {
		t.Fatalf("help failed: code=%d out=%q", code, out.String())
	}
}
