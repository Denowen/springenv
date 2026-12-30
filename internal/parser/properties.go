package parser

import (
	"strings"

	"github.com/Denowen/springenv/internal/model"
)

// PropertiesResult contains findings and literal properties extracted from a .properties file.
type PropertiesResult struct {
	Findings          []model.RawFinding
	DefinedProperties map[string]string
}

type propEntry struct {
	key     string
	value   string
	line    int
	comment string
}

// ParseProperties parses a Spring Boot .properties file supporting:
//   - multi-document separators (#--- and !---)
//   - per-document profile activation (spring.config.activate.on-profile / spring.profiles)
//   - line continuations ending with unescaped '\'
//   - '=' / ':' / whitespace key-value separators
//   - contiguous comment lines immediately above properties as descriptions
func ParseProperties(relPath string, data []byte) *PropertiesResult {
	res := &PropertiesResult{
		DefinedProperties: make(map[string]string),
	}

	fileProfile := ExtractProfileFromFilename(relPath)
	raw := strings.ReplaceAll(string(data), "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	lines := strings.Split(raw, "\n")

	var docs [][]propEntry
	var curDoc []propEntry
	var pendingComments []string

	flushDoc := func() {
		if len(curDoc) > 0 {
			docs = append(docs, curDoc)
			curDoc = nil
		}
		pendingComments = nil
	}

	for i := 0; i < len(lines); i++ {
		lineNo := i + 1
		trimmed := strings.TrimSpace(lines[i])

		if trimmed == "" {
			pendingComments = nil
			continue
		}

		if trimmed == "#---" || trimmed == "!---" {
			flushDoc()
			continue
		}

		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "!") {
			c := strings.TrimSpace(strings.TrimLeft(trimmed, "#!"))
			if c != "" {
				pendingComments = append(pendingComments, c)
			}
			continue
		}

		// Accumulate continuation lines ending with an odd number of backslashes.
		logical := strings.TrimLeft(lines[i], " \t\f")
		for hasTrailingContinuation(logical) && i+1 < len(lines) {
			logical = logical[:len(logical)-1]
			i++
			logical += strings.TrimLeft(lines[i], " \t\f")
		}

		key, val := splitPropertyLine(logical)
		if key == "" {
			pendingComments = nil
			continue
		}

		curDoc = append(curDoc, propEntry{
			key:     key,
			value:   unescapeProperties(val),
			line:    lineNo,
			comment: strings.Join(pendingComments, " "),
		})
		pendingComments = nil
	}
	flushDoc()

	for _, doc := range docs {
		var profiles []string
		for _, entry := range doc {
			if entry.key == "spring.config.activate.on-profile" || entry.key == "spring.profiles" {
				profiles = ParseProfileExpression(entry.value)
				break
			}
		}
		if len(profiles) == 0 {
			profiles = []string{fileProfile}
		}

		for _, entry := range doc {
			if strings.Contains(entry.value, "${") {
				phs := ExtractPlaceholders(entry.value)
				for _, ph := range phs {
					for _, prof := range profiles {
						res.Findings = append(res.Findings, model.RawFinding{
							Name:        ph.Name,
							Default:     ph.Default,
							HasDefault:  ph.HasDefault,
							File:        relPath,
							Line:        entry.line,
							Kind:        model.SourceProperties,
							Profile:     prof,
							PropertyKey: entry.key,
							Description: entry.comment,
						})
					}
				}
			} else {
				normKey := NormalizePropertyKey("", entry.key)
				if _, exists := res.DefinedProperties[normKey]; !exists || containsProfile(profiles, "default") {
					res.DefinedProperties[normKey] = entry.value
				}
				if _, exists := res.DefinedProperties[entry.key]; !exists || containsProfile(profiles, "default") {
					res.DefinedProperties[entry.key] = entry.value
				}
			}
		}
	}

	return res
}

func hasTrailingContinuation(s string) bool {
	backslashes := 0
	for i := len(s) - 1; i >= 0 && s[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func splitPropertyLine(line string) (key, val string) {
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '=' || ch == ':' || ch == ' ' || ch == '\t' || ch == '\f' {
			key = strings.TrimSpace(line[:i])
			rest := strings.TrimLeft(line[i:], " \t\f")
			if strings.HasPrefix(rest, "=") || strings.HasPrefix(rest, ":") {
				rest = strings.TrimLeft(rest[1:], " \t\f")
			}
			return unescapeProperties(key), rest
		}
	}
	return unescapeProperties(strings.TrimSpace(line)), ""
}

func unescapeProperties(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '\\', ':', '=', '#', '!':
				b.WriteByte(s[i+1])
			default:
				b.WriteByte(s[i+1])
			}
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
