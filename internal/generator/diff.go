package generator

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// NormalizeLineEndings converts CRLF and CR line endings to LF so checks are consistent across OSes.
func NormalizeLineEndings(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// CheckFile compares the contents of path against expected after normalizing line endings.
// Returns drifted=true with a human-readable summary if missing or different.
func CheckFile(path, expected string, isEnvFile bool) (drifted bool, diffSummary string, err error) {
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		if errors.Is(readErr, os.ErrNotExist) {
			return true, fmt.Sprintf("%s does not exist (run `springenv generate` to create it)", path), nil
		}
		return false, "", readErr
	}

	actualNorm := NormalizeLineEndings(string(data))
	expectedNorm := NormalizeLineEndings(expected)
	if actualNorm == expectedNorm {
		return false, "", nil
	}

	if isEnvFile {
		return true, DiffEnv(actualNorm, expectedNorm), nil
	}
	return true, DiffLines(actualNorm, expectedNorm), nil
}

// DiffEnv reports added, removed, and changed variable assignments between actual and expected .env files.
func DiffEnv(actual, expected string) string {
	actVars := parseEnvKeyValues(actual)
	expVars := parseEnvKeyValues(expected)

	var added, removed, changed []string
	for k, expVal := range expVars {
		actVal, ok := actVars[k]
		if !ok {
			added = append(added, k)
		} else if actVal != expVal {
			changed = append(changed, k)
		}
	}
	for k := range actVars {
		if _, ok := expVars[k]; !ok {
			removed = append(removed, k)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	sort.Strings(changed)

	var b strings.Builder
	for _, k := range added {
		fmt.Fprintf(&b, "  + %s (missing from file)\n", k)
	}
	for _, k := range removed {
		fmt.Fprintf(&b, "  - %s (no longer referenced in code/config)\n", k)
	}
	for _, k := range changed {
		fmt.Fprintf(&b, "  ~ %s (default or formatting changed)\n", k)
	}

	if b.Len() == 0 {
		return DiffLines(actual, expected)
	}
	return strings.TrimRight(b.String(), "\n")
}

// DiffLines produces a concise line-by-line diff summary between actual and expected text.
func DiffLines(actual, expected string) string {
	aLines := strings.Split(actual, "\n")
	eLines := strings.Split(expected, "\n")

	maxLen := len(aLines)
	if len(eLines) > maxLen {
		maxLen = len(eLines)
	}

	var b strings.Builder
	shown := 0
	const maxDiffLines = 20
	for i := 0; i < maxLen; i++ {
		var a, e string
		hasA := i < len(aLines)
		hasE := i < len(eLines)
		if hasA {
			a = aLines[i]
		}
		if hasE {
			e = eLines[i]
		}
		if hasA && hasE && a == e {
			continue
		}
		if shown >= maxDiffLines {
			fmt.Fprintf(&b, "  ... (diff truncated)\n")
			break
		}
		if hasA {
			fmt.Fprintf(&b, "  - L%d: %s\n", i+1, a)
			shown++
		}
		if hasE {
			fmt.Fprintf(&b, "  + L%d: %s\n", i+1, e)
			shown++
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func parseEnvKeyValues(content string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(NormalizeLineEndings(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		idx := strings.IndexByte(trimmed, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:idx])
		val := trimmed[idx+1:]
		out[key] = val
	}
	return out
}
