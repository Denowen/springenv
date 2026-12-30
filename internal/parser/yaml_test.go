package parser

import "testing"

func TestParseYAMLMultiDocument(t *testing.T) {
	content := `
spring:
  application:
    name: demo-service
  datasource:
    # Database connection URL
    url: jdbc:postgresql://${DB_HOST:localhost}:${DB_PORT:5432}/${DB_NAME:orders}
    password: ${DB_PASSWORD} # Required DB password
app:
  mail:
    smtp-host: smtp.example.com
---
spring:
  config:
    activate:
      on-profile: prod
  redis:
    url: ${REDIS_URL:redis://prod-redis:6379}
`
	res, err := ParseYAML("src/main/resources/application.yml", []byte(content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Findings) != 5 {
		t.Fatalf("got %d findings, want 5: %+v", len(res.Findings), res.Findings)
	}

	if res.DefinedProperties["app.mail.smtp-host"] != "smtp.example.com" {
		t.Errorf("expected app.mail.smtp-host in DefinedProperties, got %+v", res.DefinedProperties)
	}

	var foundRedis, foundPass bool
	for _, f := range res.Findings {
		if f.Name == "REDIS_URL" {
			foundRedis = true
			if f.Profile != "prod" {
				t.Errorf("REDIS_URL profile = %q, want prod", f.Profile)
			}
			if f.Default != "redis://prod-redis:6379" {
				t.Errorf("REDIS_URL default = %q", f.Default)
			}
		}
		if f.Name == "DB_PASSWORD" {
			foundPass = true
			if f.HasDefault {
				t.Errorf("DB_PASSWORD should be required (no default)")
			}
			if f.Description != "Required DB password" {
				t.Errorf("DB_PASSWORD desc = %q", f.Description)
			}
		}
	}
	if !foundRedis || !foundPass {
		t.Errorf("missing expected findings: redis=%v pass=%v", foundRedis, foundPass)
	}
}

func TestParseYAMLFlatDottedProfile(t *testing.T) {
	content := `
spring.config.activate.on-profile: prod
app:
  endpoint: ${PROD_ENDPOINT:https://api.example.com}
---
spring.profiles: staging
app:
  endpoint: ${STAGING_ENDPOINT:https://staging.example.com}
`
	res, err := ParseYAML("src/main/resources/application.yml", []byte(content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(res.Findings), res.Findings)
	}
	if res.Findings[0].Name != "PROD_ENDPOINT" || res.Findings[0].Profile != "prod" {
		t.Errorf("unexpected prod finding: %+v", res.Findings[0])
	}
	if res.Findings[1].Name != "STAGING_ENDPOINT" || res.Findings[1].Profile != "staging" {
		t.Errorf("unexpected staging finding: %+v", res.Findings[1])
	}
}
