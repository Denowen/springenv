package parser

import (
	"strings"
	"unicode"
)

var defaultSensitiveTokens = map[string]bool{
	"SECRET":       true,
	"SECRETS":      true,
	"PASS":         true,
	"PASSWORD":     true,
	"PASSWD":       true,
	"PWD":          true,
	"TOKEN":        true,
	"TOKENS":       true,
	"KEY":          true,
	"KEYS":         true,
	"PRIVATE":      true,
	"CREDENTIAL":   true,
	"CREDENTIALS":  true,
	"JWT":          true,
	"APIKEY":       true,
	"CLIENTSECRET": true,
	"AUTH":         true,
	"PASSPHRASE":   true,
	"SALT":         true,
	"CERT":         true,
	"CERTIFICATE":  true,
}

var safePlaceholderExact = map[string]bool{
	"":          true,
	"changeme":  true,
	"change-me": true,
	"change_me": true,
	"replaceme": true,
	"replace-me": true,
	"replace_me": true,
	"todo":      true,
	"xxx":       true,
	"xxxx":      true,
	"***":       true,
	"none":      true,
	"null":      true,
}

var safePlaceholderPrefixes = []string{
	"your_",
	"your-",
	"replace_",
	"replace-",
	"change_",
	"change-",
	"todo_",
	"todo-",
}

// IsSensitive reports whether an environment variable name likely holds a secret
// or credential based on built-in keywords and optional extra patterns.
func IsSensitive(name string, extraPatterns []string) bool {
	tokens := tokenizeName(name)
	for _, tok := range tokens {
		if defaultSensitiveTokens[tok] {
			return true
		}
		for _, extra := range extraPatterns {
			p := strings.ToUpper(strings.TrimSpace(extra))
			if p != "" && (tok == p || strings.Contains(strings.ToUpper(name), p)) {
				return true
			}
		}
	}
	return false
}

// IsPlaceholderDefault reports whether a default value is clearly an empty or symbolic
// placeholder rather than a real/hardcoded secret.
func IsPlaceholderDefault(val string) bool {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, "<") && strings.HasSuffix(trimmed, ">") {
		return true
	}
	if strings.HasPrefix(trimmed, "${") && strings.HasSuffix(trimmed, "}") {
		return true
	}
	if strings.Trim(trimmed, "*") == "" {
		return true
	}

	lower := strings.ToLower(trimmed)
	if safePlaceholderExact[lower] {
		return true
	}
	for _, prefix := range safePlaceholderPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func tokenizeName(name string) []string {
	var tokens []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, strings.ToUpper(cur.String()))
			cur.Reset()
		}
	}

	runes := []rune(name)
	for i, r := range runes {
		if r == '_' || r == '-' || r == '.' || unicode.IsSpace(r) {
			flush()
			continue
		}
		if unicode.IsUpper(r) && i > 0 {
			prev := runes[i-1]
			var next rune
			if i+1 < len(runes) {
				next = runes[i+1]
			}
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && unicode.IsLower(next)) {
				flush()
			}
		}
		cur.WriteRune(r)
	}
	flush()
	return tokens
}
