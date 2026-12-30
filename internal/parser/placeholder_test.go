package parser

import (
	"reflect"
	"testing"
)

func TestExtractPlaceholders(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Placeholder
	}{
		{
			name:  "simple required",
			input: "${API_SECRET}",
			want:  []Placeholder{{Name: "API_SECRET", HasDefault: false}},
		},
		{
			name:  "simple default with colons",
			input: "${DB_URL:jdbc:postgresql://localhost:5432/orders}",
			want:  []Placeholder{{Name: "DB_URL", Default: "jdbc:postgresql://localhost:5432/orders", HasDefault: true}},
		},
		{
			name:  "empty default",
			input: "${OPTIONAL_TOKEN:}",
			want:  []Placeholder{{Name: "OPTIONAL_TOKEN", Default: "", HasDefault: true}},
		},
		{
			name:  "multiple placeholders in one value",
			input: "jdbc:postgresql://${DB_HOST:localhost}:${DB_PORT:5432}/${DB_NAME}",
			want: []Placeholder{
				{Name: "DB_HOST", Default: "localhost", HasDefault: true},
				{Name: "DB_PORT", Default: "5432", HasDefault: true},
				{Name: "DB_NAME", HasDefault: false},
			},
		},
		{
			name:  "nested placeholders",
			input: "${PRIMARY_HOST:${FALLBACK_HOST:localhost}}",
			want: []Placeholder{
				{Name: "PRIMARY_HOST", Default: "${FALLBACK_HOST:localhost}", HasDefault: true},
				{Name: "FALLBACK_HOST", Default: "localhost", HasDefault: true},
			},
		},
		{
			name:  "no placeholders",
			input: "http://localhost:8080/health",
			want:  nil,
		},
		{
			name:  "unbalanced brace ignored",
			input: "${BROKEN",
			want:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractPlaceholders(tc.input)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ExtractPlaceholders(%q)\n got: %+v\nwant: %+v", tc.input, got, tc.want)
			}
		})
	}
}

func TestIsLikelyInternalSpringProp(t *testing.T) {
	defined := map[string]string{
		"custom.service.url": "http://localhost:8080",
	}

	cases := []struct {
		name string
		want bool
	}{
		{"DB_HOST", false},
		{"API_KEY_V2", false},
		{"STRIPE_SECRET", false},
		{"spring.application.name", true},
		{"server.port", true},
		{"management.endpoints.web.exposure.include", true},
		{"PID", true},
		{"custom.service.url", true},
		{"app.mail.host", true},
		{"java.io.tmpdir", true},
	}

	for _, tc := range cases {
		if got := IsLikelyInternalSpringProp(tc.name, defined); got != tc.want {
			t.Errorf("IsLikelyInternalSpringProp(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestExtractProfileFromFilename(t *testing.T) {
	cases := map[string]string{
		"src/main/resources/application.yml":           "default",
		"src/main/resources/application-dev.yml":       "dev",
		"src/main/resources/application-prod.yaml":     "prod",
		"src/main/resources/application-local.properties": "local",
		"bootstrap-k8s.yml":                            "k8s",
	}
	for file, want := range cases {
		if got := ExtractProfileFromFilename(file); got != want {
			t.Errorf("ExtractProfileFromFilename(%q) = %q, want %q", file, got, want)
		}
	}
}

func TestParseProfileExpression(t *testing.T) {
	got := ParseProfileExpression("dev, local | !test")
	want := []string{"dev", "local"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
