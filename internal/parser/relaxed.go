package parser

import (
	"strings"
	"unicode"
)

// PropertyToEnvVar converts a Spring Boot configuration prefix and field name
// to its canonical relaxed-binding environment variable name.
//
// Examples:
//
//	PropertyToEnvVar("app.mail", "smtpHost")        -> "APP_MAIL_SMTP_HOST"
//	PropertyToEnvVar("app.api", "apiURL")           -> "APP_API_API_URL"
//	PropertyToEnvVar("spring.oauth", "oauth2ClientId") -> "SPRING_OAUTH_OAUTH2_CLIENT_ID"
//	PropertyToEnvVar("app-feature", "enable-beta")  -> "APP_FEATURE_ENABLE_BETA"
func PropertyToEnvVar(prefix, field string) string {
	combined := joinPrefixAndField(prefix, field)
	if combined == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(combined) + 8)
	runes := []rune(combined)
	for i, r := range runes {
		if r == '.' || r == '-' || r == '_' {
			writeSingleUnderscore(&b)
			continue
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		if unicode.IsUpper(r) && i > 0 {
			prev := runes[i-1]
			var next rune
			if i+1 < len(runes) {
				next = runes[i+1]
			}
			// Split on lowercase/digit -> uppercase (e.g. smtpHost, oauth2Client)
			// or acronym boundary uppercase -> uppercase+lowercase (e.g. URLHost).
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && unicode.IsLower(next)) {
				writeSingleUnderscore(&b)
			}
		}
		b.WriteRune(unicode.ToUpper(r))
	}

	return strings.Trim(b.String(), "_")
}

// NormalizePropertyKey converts a Spring Boot prefix and field name to canonical
// lowercase kebab-case dotted notation (e.g. "app.mail", "smtpHost" -> "app.mail.smtp-host").
func NormalizePropertyKey(prefix, field string) string {
	combined := joinPrefixAndField(prefix, field)
	if combined == "" {
		return ""
	}

	parts := strings.Split(combined, ".")
	for i, part := range parts {
		parts[i] = toKebabCase(part)
	}
	return strings.Join(parts, ".")
}

func joinPrefixAndField(prefix, field string) string {
	p := strings.Trim(strings.TrimSpace(prefix), ".")
	f := strings.Trim(strings.TrimSpace(field), ".")
	switch {
	case p == "":
		return f
	case f == "":
		return p
	default:
		return p + "." + f
	}
}

func writeSingleUnderscore(b *strings.Builder) {
	s := b.String()
	if len(s) == 0 || s[len(s)-1] == '_' {
		return
	}
	b.WriteByte('_')
}

func toKebabCase(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)
	runes := []rune(s)
	for i, r := range runes {
		if r == '_' || r == '-' {
			if b.Len() > 0 && b.String()[b.Len()-1] != '-' {
				b.WriteByte('-')
			}
			continue
		}
		if unicode.IsUpper(r) && i > 0 {
			prev := runes[i-1]
			var next rune
			if i+1 < len(runes) {
				next = runes[i+1]
			}
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && unicode.IsLower(next)) {
				if b.Len() > 0 && b.String()[b.Len()-1] != '-' {
					b.WriteByte('-')
				}
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return strings.Trim(b.String(), "-")
}
