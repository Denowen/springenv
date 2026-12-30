package parser

import "testing"

func TestParseProperties(t *testing.T) {
	content := `
# Enable beta features
app.feature.beta=${ENABLE_BETA_FEATURES:false}
app.url=https://example.com/\
  api/v1/${API_VERSION:1}
#---
spring.config.activate.on-profile=staging
app.secret=${STAGING_SECRET}
`
	res := ParseProperties("src/main/resources/application-local.properties", []byte(content))
	if len(res.Findings) != 3 {
		t.Fatalf("got %d findings, want 3: %+v", len(res.Findings), res.Findings)
	}

	f0 := res.Findings[0]
	if f0.Name != "ENABLE_BETA_FEATURES" || f0.Default != "false" || f0.Profile != "local" || f0.Description != "Enable beta features" {
		t.Errorf("unexpected f0: %+v", f0)
	}
	f1 := res.Findings[1]
	if f1.Name != "API_VERSION" || f1.Default != "1" {
		t.Errorf("unexpected f1: %+v", f1)
	}
	f2 := res.Findings[2]
	if f2.Name != "STAGING_SECRET" || f2.Profile != "staging" || f2.HasDefault {
		t.Errorf("unexpected f2: %+v", f2)
	}
}
