package parser

import "testing"

func TestIsSensitive(t *testing.T) {
	cases := []struct {
		name  string
		extra []string
		want  bool
	}{
		{"DB_PASSWORD", nil, true},
		{"STRIPE_API_KEY", nil, true},
		{"JWT_SECRET", nil, true},
		{"OAUTH_CLIENT_SECRET", nil, true},
		{"GITHUB_TOKEN", nil, true},
		{"REDIS_PASSWD", nil, true},
		{"DB_HOST", nil, false},
		{"SERVER_PORT", nil, false},
		{"ENABLE_BETA_FEATURES", nil, false},
		{"SLACK_WEBHOOK_URL", []string{"WEBHOOK"}, true},
	}
	for _, tc := range cases {
		if got := IsSensitive(tc.name, tc.extra); got != tc.want {
			t.Errorf("IsSensitive(%q, %v) = %v, want %v", tc.name, tc.extra, got, tc.want)
		}
	}
}

func TestIsPlaceholderDefault(t *testing.T) {
	safe := []string{"", "changeme", "change-me", "<your-secret>", "${OTHER_SECRET}", "***", "your_api_key", "replace-me", "TODO"}
	for _, v := range safe {
		if !IsPlaceholderDefault(v) {
			t.Errorf("IsPlaceholderDefault(%q) = false, want true", v)
		}
	}
	unsafe := []string{"password123", "s3cr3t!", "sk_live_abc123", "admin", "my-prod-secret"}
	for _, v := range unsafe {
		if IsPlaceholderDefault(v) {
			t.Errorf("IsPlaceholderDefault(%q) = true, want false", v)
		}
	}
}
