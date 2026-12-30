package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Denowen/springenv/internal/config"
	"github.com/Denowen/springenv/internal/model"
)

func sampleVars() []model.EnvVar {
	return []model.EnvVar{
		{
			Name:        "DB_HOST",
			Default:     "localhost",
			HasDefault:  true,
			Required:    false,
			Profiles:    []string{"default"},
			Description: "Database hostname",
			Sources:     []model.SourceRef{{File: "src/main/resources/application.yml", Line: 5}},
		},
		{
			Name:            "DB_PASSWORD",
			Default:         "password123",
			HasDefault:      true,
			Required:        false,
			Sensitive:       true,
			HardcodedSecret: true,
			Profiles:        []string{"default", "prod"},
			Description:     "Database password",
			Sources:         []model.SourceRef{{File: "src/main/resources/application.yml", Line: 6}},
		},
		{
			Name:        "STRIPE_API_KEY",
			Required:    true,
			Sensitive:   true,
			Profiles:    []string{"default"},
			Description: "Stripe secret key",
			Sources:     []model.SourceRef{{File: "src/main/java/PaymentService.java", Line: 10}},
		},
	}
}

func TestGenerateEnvRequiredGroupingAndMasking(t *testing.T) {
	out := GenerateEnv(sampleVars(), EnvOptions{
		GroupBy:     config.GroupByRequired,
		MaskSecrets: true,
	})

	if !strings.Contains(out, "# === Required ===") {
		t.Errorf("missing Required group header:\n%s", out)
	}
	if !strings.Contains(out, "# === Optional ===") {
		t.Errorf("missing Optional group header:\n%s", out)
	}
	if !strings.Contains(out, "STRIPE_API_KEY=\n") {
		t.Errorf("missing STRIPE_API_KEY=:\n%s", out)
	}
	if strings.Contains(out, "password123") {
		t.Errorf("hardcoded secret leaked in masked output:\n%s", out)
	}
	if !strings.Contains(out, "DB_PASSWORD=\n") {
		t.Errorf("expected masked DB_PASSWORD=:\n%s", out)
	}
	if !strings.Contains(out, "DB_HOST=localhost\n") {
		t.Errorf("expected DB_HOST=localhost:\n%s", out)
	}
}

func TestUpdateReadmeContentMarkers(t *testing.T) {
	existing := "# My App\n\n<!-- env-table:start -->\nold stuff\n<!-- env-table:end -->\n\nFooter\n"
	updated, had := UpdateReadmeContent(existing, sampleVars(), true)
	if !had {
		t.Fatalf("expected hadMarkers=true")
	}
	if !strings.Contains(updated, "<!-- env-table:start -->") || !strings.Contains(updated, "<!-- env-table:end -->") {
		t.Errorf("expected env-table markers to be preserved:\n%s", updated)
	}
	if strings.Contains(updated, "old stuff") {
		t.Errorf("old marker content should be replaced:\n%s", updated)
	}
	if !strings.Contains(updated, "*(masked)*") {
		t.Errorf("expected masked indicator for hardcoded secret:\n%s", updated)
	}
	if !strings.Contains(updated, "Footer") {
		t.Errorf("expected footer to remain intact:\n%s", updated)
	}
}

func TestUpdateReadmeContentAppendsWhenMissing(t *testing.T) {
	updated, had := UpdateReadmeContent("# Demo App\n", sampleVars(), true)
	if had {
		t.Fatalf("expected hadMarkers=false")
	}
	if !strings.Contains(updated, "## Environment Variables") {
		t.Errorf("expected Environment Variables heading:\n%s", updated)
	}
	if !strings.Contains(updated, SpringEnvStartMarker) || !strings.Contains(updated, SpringEnvEndMarker) {
		t.Errorf("expected springenv markers:\n%s", updated)
	}
}

func TestCheckFileNormalizesCRLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env.example")
	expected := "A=1\nB=2\n"
	if err := os.WriteFile(path, []byte("A=1\r\nB=2\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	drifted, diff, err := CheckFile(path, expected, true)
	if err != nil {
		t.Fatal(err)
	}
	if drifted {
		t.Errorf("CRLF vs LF should not drift, got diff:\n%s", diff)
	}
}

func TestDiffEnvReportsAddedRemovedChanged(t *testing.T) {
	actual := "KEEP=1\nOLD=2\nCHANGE=foo\n"
	expected := "KEEP=1\nNEW=3\nCHANGE=bar\n"
	diff := DiffEnv(actual, expected)
	for _, want := range []string{"+ NEW", "- OLD", "~ CHANGE"} {
		if !strings.Contains(diff, want) {
			t.Errorf("expected %q in diff:\n%s", want, diff)
		}
	}
}
