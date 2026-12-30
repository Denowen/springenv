package parser

import "testing"

func TestParseJavaSource(t *testing.T) {
	javaSrc := `
package com.example;

import org.springframework.beans.factory.annotation.Value;

public class PaymentService {
    // @Value("${COMMENTED_OUT_VAR}")
    /* @Value("${BLOCK_COMMENT_VAR}") */

    /** Stripe secret API key */
    @Value("${STRIPE_API_KEY}")
    private String apiKey;

    @Value(value = "${STRIPE_TIMEOUT_MS:5000}")
    private long timeoutMs;

    @Value("#{systemProperties['user.timezone'] ?: 'UTC'}")
    private String timezone;
}
`
	res := ParseSource("src/main/java/com/example/PaymentService.java", []byte(javaSrc), false, true)
	if len(res.Findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(res.Findings), res.Findings)
	}
	if res.Findings[0].Name != "STRIPE_API_KEY" || res.Findings[0].HasDefault {
		t.Errorf("unexpected first finding: %+v", res.Findings[0])
	}
	if res.Findings[0].Description != "Stripe secret API key" {
		t.Errorf("desc = %q, want 'Stripe secret API key'", res.Findings[0].Description)
	}
	if res.Findings[1].Name != "STRIPE_TIMEOUT_MS" || res.Findings[1].Default != "5000" {
		t.Errorf("unexpected second finding: %+v", res.Findings[1])
	}
	if len(res.Warnings) != 1 || res.Warnings[0].Code != "SPEL_EXPRESSION" {
		t.Fatalf("expected 1 SPEL_EXPRESSION warning, got %+v", res.Warnings)
	}
}

func TestParseJavaConfigPropertiesClassAndRecord(t *testing.T) {
	classSrc := `
@ConfigurationProperties(prefix = "app.mail")
public class MailProperties {
    private static final String IGNORED = "x";

    /** Outgoing SMTP hostname */
    @NotBlank
    private String smtpHost;

    private int smtpPort = 587;

    @DefaultValue("noreply@example.com")
    private String fromAddress;
}
`
	res := ParseSource("MailProperties.java", []byte(classSrc), false, true)
	if len(res.Findings) != 3 {
		t.Fatalf("got %d findings, want 3: %+v", len(res.Findings), res.Findings)
	}
	if res.Findings[0].Name != "APP_MAIL_SMTP_HOST" || !res.Findings[0].ExplicitReq {
		t.Errorf("unexpected smtpHost: %+v", res.Findings[0])
	}
	if res.Findings[1].Name != "APP_MAIL_SMTP_PORT" || res.Findings[1].Default != "587" || !res.Findings[1].HasDefault {
		t.Errorf("unexpected smtpPort: %+v", res.Findings[1])
	}
	if res.Findings[2].Name != "APP_MAIL_FROM_ADDRESS" || res.Findings[2].Default != "noreply@example.com" {
		t.Errorf("unexpected fromAddress: %+v", res.Findings[2])
	}

	recordSrc := `
@ConfigurationProperties("app.cache")
public record CacheProperties(
    @NotBlank String host,
    @DefaultValue("6379") int port
) {}
`
	recRes := ParseSource("CacheProperties.java", []byte(recordSrc), false, true)
	if len(recRes.Findings) != 2 {
		t.Fatalf("got %d record findings, want 2: %+v", len(recRes.Findings), recRes.Findings)
	}
	if recRes.Findings[0].Name != "APP_CACHE_HOST" || !recRes.Findings[0].ExplicitReq {
		t.Errorf("unexpected record host: %+v", recRes.Findings[0])
	}
	if recRes.Findings[1].Name != "APP_CACHE_PORT" || recRes.Findings[1].Default != "6379" {
		t.Errorf("unexpected record port: %+v", recRes.Findings[1])
	}
}

func TestParseKotlinSource(t *testing.T) {
	ktSrc := `
package com.example

@ConfigurationProperties(prefix = "app.notifications")
data class NotificationProperties(
    /** Default Slack channel for alerts */
    @NotBlank
    val slackChannel: String,
    /** Number of retry attempts */
    val retryCount: Int = 3
)

class AlertService(
    @Value("\${SLACK_WEBHOOK_URL}") private val webhookUrl: String,
    @Value("""${ALERT_PREFIX:PROD}""") private val prefix: String
)
`
	res := ParseSource("NotificationProperties.kt", []byte(ktSrc), true, true)
	if len(res.Findings) != 4 {
		t.Fatalf("got %d kotlin findings, want 4: %+v", len(res.Findings), res.Findings)
	}

	byName := make(map[string]bool)
	for _, f := range res.Findings {
		byName[f.Name] = true
		if f.Name == "APP_NOTIFICATIONS_SLACK_CHANNEL" {
			if !f.ExplicitReq {
				t.Errorf("expected slackChannel to be ExplicitReq")
			}
			if f.Description != "Default Slack channel for alerts" {
				t.Errorf("slackChannel desc = %q, want 'Default Slack channel for alerts'", f.Description)
			}
			if f.Line != 8 {
				t.Errorf("slackChannel line = %d, want 8", f.Line)
			}
		}
		if f.Name == "APP_NOTIFICATIONS_RETRY_COUNT" {
			if f.Default != "3" {
				t.Errorf("expected retryCount default=3, got %q", f.Default)
			}
			if f.Description != "Number of retry attempts" {
				t.Errorf("retryCount desc = %q, want 'Number of retry attempts'", f.Description)
			}
			if f.Line != 10 {
				t.Errorf("retryCount line = %d, want 10", f.Line)
			}
		}
		if f.Name == "SLACK_WEBHOOK_URL" && f.HasDefault {
			t.Errorf("expected SLACK_WEBHOOK_URL to have no default")
		}
		if f.Name == "ALERT_PREFIX" && f.Default != "PROD" {
			t.Errorf("expected ALERT_PREFIX default=PROD, got %q", f.Default)
		}
	}
	for _, want := range []string{"SLACK_WEBHOOK_URL", "ALERT_PREFIX", "APP_NOTIFICATIONS_SLACK_CHANNEL", "APP_NOTIFICATIONS_RETRY_COUNT"} {
		if !byName[want] {
			t.Errorf("missing expected kotlin finding %s", want)
		}
	}
}

func TestParseKotlinUseSiteTargetsAndBareConfigProps(t *testing.T) {
	ktSrc := `
@ConfigurationProperties(prefix = "app.auth")
data class AuthProperties(
    @field:NotBlank
    val issuer: String,
    @param:DefaultValue("10")
    val maxAttempts: Int
)

@ConfigurationProperties
data class RootProperties(
    val globalTimeoutMs: Long = 2000
)
`
	res := ParseSource("AuthProperties.kt", []byte(ktSrc), true, true)
	if len(res.Findings) != 3 {
		t.Fatalf("got %d findings, want 3: %+v", len(res.Findings), res.Findings)
	}
	if res.Findings[0].Name != "APP_AUTH_ISSUER" || !res.Findings[0].ExplicitReq {
		t.Errorf("expected @field:NotBlank issuer to be ExplicitReq: %+v", res.Findings[0])
	}
	if res.Findings[1].Name != "APP_AUTH_MAX_ATTEMPTS" || res.Findings[1].Default != "10" || !res.Findings[1].HasDefault {
		t.Errorf("expected @param:DefaultValue(\"10\") maxAttempts: %+v", res.Findings[1])
	}
	if res.Findings[2].Name != "GLOBAL_TIMEOUT_MS" || res.Findings[2].Default != "2000" {
		t.Errorf("expected bare @ConfigurationProperties GLOBAL_TIMEOUT_MS: %+v", res.Findings[2])
	}
}

func TestParseJavaNestedStaticClassUsesFieldName(t *testing.T) {
	javaSrc := `
@ConfigurationProperties(prefix = "app.mail")
public class MailProperties {
    private SmtpConfig smtp = new SmtpConfig();

    public static class SmtpConfig {
        @NotBlank
        private String host;
        private int port = 587;
    }
}
`
	res := ParseSource("MailProperties.java", []byte(javaSrc), false, true)
	if len(res.Findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(res.Findings), res.Findings)
	}
	if res.Findings[0].Name != "APP_MAIL_SMTP_HOST" || !res.Findings[0].ExplicitReq {
		t.Errorf("expected APP_MAIL_SMTP_HOST (field name 'smtp'), got %+v", res.Findings[0])
	}
	if res.Findings[1].Name != "APP_MAIL_SMTP_PORT" || res.Findings[1].Default != "587" {
		t.Errorf("expected APP_MAIL_SMTP_PORT (field name 'smtp'), got %+v", res.Findings[1])
	}
}
