package parser

import (
	"regexp"
	"strings"
)

// Placeholder represents a single Spring `${NAME:default}` expression.
type Placeholder struct {
	Name       string
	Default    string
	HasDefault bool
}

var (
	envVarNameRe = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	validNameRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.\-]*$`)
)

// builtinSpringPrefixes lists common Spring Boot / JVM property namespaces that are
// internal framework properties rather than external OS environment variables.
var builtinSpringPrefixes = []string{
	"spring.",
	"server.",
	"management.",
	"logging.",
	"info.",
	"random.",
	"java.",
	"user.",
	"os.",
	"file.",
	"line.",
	"path.",
	"sun.",
	"jdk.",
	"catalina.",
	"tomcat.",
	"local.",
}

var builtinSpringExact = map[string]bool{
	"PID": true,
}

// ExtractPlaceholders extracts all Spring `${VAR}` and `${VAR:default}` placeholders
// from input using balanced-brace scanning.
//
// It handles:
//   - multiple placeholders in one string
//   - colons inside default values (e.g., jdbc:postgresql://localhost:5432/app)
//   - empty defaults (e.g., ${PORT:})
//   - nested placeholders inside defaults (e.g., ${PRIMARY:${FALLBACK:localhost}})
func ExtractPlaceholders(input string) []Placeholder {
	var out []Placeholder
	extractPlaceholdersInto(input, &out)
	return out
}

func extractPlaceholdersInto(input string, out *[]Placeholder) {
	n := len(input)
	for i := 0; i < n-1; i++ {
		if input[i] == '$' && input[i+1] == '{' {
			end := findMatchingBrace(input, i+2)
			if end == -1 {
				// Unbalanced brace; stop attempting this occurrence.
				continue
			}
			inner := input[i+2 : end]
			ph, ok := splitPlaceholder(inner)
			if ok {
				*out = append(*out, ph)
				if ph.HasDefault && strings.Contains(ph.Default, "${") {
					extractPlaceholdersInto(ph.Default, out)
				}
			}
			i = end
		}
	}
}

// findMatchingBrace returns the index of the '}' matching the '${' opened just before start.
// Returns -1 if unbalanced.
func findMatchingBrace(s string, start int) int {
	depth := 1
	for i := start; i < len(s); i++ {
		if i+1 < len(s) && s[i] == '$' && s[i+1] == '{' {
			depth++
			i++
			continue
		}
		if s[i] == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// splitPlaceholder splits the body inside `${...}` on the first ':' at brace depth 0.
func splitPlaceholder(inner string) (Placeholder, bool) {
	depth := 0
	colonIdx := -1
	for i := 0; i < len(inner); i++ {
		if i+1 < len(inner) && inner[i] == '$' && inner[i+1] == '{' {
			depth++
			i++
			continue
		}
		if inner[i] == '}' && depth > 0 {
			depth--
			continue
		}
		if inner[i] == ':' && depth == 0 {
			colonIdx = i
			break
		}
	}

	var name, def string
	var hasDef bool
	if colonIdx >= 0 {
		name = strings.TrimSpace(inner[:colonIdx])
		def = inner[colonIdx+1:]
		hasDef = true
	} else {
		name = strings.TrimSpace(inner)
	}

	if name == "" || !validNameRe.MatchString(name) {
		return Placeholder{}, false
	}
	return Placeholder{
		Name:       name,
		Default:    def,
		HasDefault: hasDef,
	}, true
}

// IsLikelyInternalSpringProp reports whether name refers to an internal Spring/JVM
// property key (e.g. spring.application.name, server.port, app.name) rather than an
// environment variable. Uppercase ENV_VAR names always return false.
func IsLikelyInternalSpringProp(name string, definedProps map[string]string) bool {
	if builtinSpringExact[name] {
		return true
	}
	if envVarNameRe.MatchString(name) {
		return false
	}

	lower := strings.ToLower(name)
	for _, prefix := range builtinSpringPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}

	if strings.Contains(name, ".") {
		if _, ok := definedProps[name]; ok {
			return true
		}
		if _, ok := definedProps[NormalizePropertyKey("", name)]; ok {
			return true
		}
		// Pure lowercase dotted notation (e.g. app.custom.host) is conventionally
		// an internal Spring property key, not an OS env var.
		if name == lower {
			return true
		}
	}

	return false
}

// ExtractProfileFromFilename derives a Spring profile name from resource filenames such as
// application-dev.yml, application-prod.properties, or bootstrap-staging.yaml.
// Returns "default" when no profile suffix is present.
func ExtractProfileFromFilename(filename string) string {
	base := filename
	if idx := strings.LastIndexAny(base, `/\`); idx >= 0 {
		base = base[idx+1:]
	}
	// Strip extension.
	for _, ext := range []string{".yaml", ".yml", ".properties"} {
		if strings.HasSuffix(strings.ToLower(base), ext) {
			base = base[:len(base)-len(ext)]
			break
		}
	}
	lower := strings.ToLower(base)
	for _, prefix := range []string{"application-", "bootstrap-"} {
		if strings.HasPrefix(lower, prefix) {
			prof := base[len(prefix):]
			if prof != "" {
				return prof
			}
		}
	}
	return "default"
}

// ParseProfileExpression splits a Spring profile activation value (e.g. "dev, local",
// "prod | staging", "!test") into normalized profile names.
func ParseProfileExpression(expr string) []string {
	if strings.TrimSpace(expr) == "" {
		return nil
	}
	replacer := strings.NewReplacer(",", " ", "|", " ", "&", " ", "(", " ", ")", " ")
	tokens := strings.Fields(replacer.Replace(expr))
	var profiles []string
	seen := make(map[string]bool)
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" || strings.HasPrefix(tok, "!") {
			continue
		}
		if !seen[tok] {
			seen[tok] = true
			profiles = append(profiles, tok)
		}
	}
	return profiles
}
