package parser

import "testing"

func TestPropertyToEnvVar(t *testing.T) {
	cases := []struct {
		prefix string
		field  string
		want   string
	}{
		{"app.mail", "smtpHost", "APP_MAIL_SMTP_HOST"},
		{"app.mail", "smtp-port", "APP_MAIL_SMTP_PORT"},
		{"app.api", "apiURL", "APP_API_API_URL"},
		{"app.api", "URLHost", "APP_API_URL_HOST"},
		{"spring.oauth", "oauth2ClientId", "SPRING_OAUTH_OAUTH2_CLIENT_ID"},
		{"app-feature", "enableBeta", "APP_FEATURE_ENABLE_BETA"},
		{"", "apiKey", "API_KEY"},
		{"app.mail", "", "APP_MAIL"},
	}

	for _, tc := range cases {
		if got := PropertyToEnvVar(tc.prefix, tc.field); got != tc.want {
			t.Errorf("PropertyToEnvVar(%q, %q) = %q, want %q", tc.prefix, tc.field, got, tc.want)
		}
	}
}

func TestNormalizePropertyKey(t *testing.T) {
	cases := []struct {
		prefix string
		field  string
		want   string
	}{
		{"app.mail", "smtpHost", "app.mail.smtp-host"},
		{"app.mail", "smtpPort", "app.mail.smtp-port"},
		{"app.api", "apiURL", "app.api.api-url"},
		{"", "app.mail.smtpHost", "app.mail.smtp-host"},
	}
	for _, tc := range cases {
		if got := NormalizePropertyKey(tc.prefix, tc.field); got != tc.want {
			t.Errorf("NormalizePropertyKey(%q, %q) = %q, want %q", tc.prefix, tc.field, got, tc.want)
		}
	}
}
