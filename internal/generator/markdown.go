package generator

import (
	"fmt"
	"strings"

	"github.com/Denowen/springenv/internal/model"
)

const (
	SpringEnvStartMarker = "<!-- springenv:start -->"
	SpringEnvEndMarker   = "<!-- springenv:end -->"
	EnvTableStartMarker  = "<!-- env-table:start -->"
	EnvTableEndMarker    = "<!-- env-table:end -->"
)

// MarkdownOptions configures Markdown table generation.
type MarkdownOptions struct {
	MaskSecrets bool
	StartMarker string
	EndMarker   string
}

// GenerateMarkdown renders a GitHub-Flavored Markdown table wrapped in HTML markers.
func GenerateMarkdown(vars []model.EnvVar, opts MarkdownOptions) string {
	start := opts.StartMarker
	end := opts.EndMarker
	if start == "" {
		start = SpringEnvStartMarker
	}
	if end == "" {
		end = SpringEnvEndMarker
	}

	var b strings.Builder
	b.WriteString(start)
	b.WriteByte('\n')

	if len(vars) == 0 {
		b.WriteString("_No environment variables detected._\n")
		b.WriteString(end)
		return b.String()
	}

	b.WriteString("| Variable | Required | Default | Profiles | Source | Description |\n")
	b.WriteString("| :--- | :---: | :--- | :--- | :--- | :--- |\n")

	for _, v := range vars {
		req := "No"
		if v.Required {
			req = "Yes"
		}

		defCell := "—"
		if v.HardcodedSecret && opts.MaskSecrets {
			defCell = "*(masked)*"
		} else if v.HasDefault {
			if v.Default == "" {
				defCell = "`\"\"`"
			} else {
				defCell = "`" + escapeMarkdownCode(v.Default) + "`"
			}
		}

		profCell := "`default`"
		if len(v.Profiles) > 0 {
			formatted := make([]string, len(v.Profiles))
			for i, p := range v.Profiles {
				formatted[i] = "`" + escapeMarkdownCode(p) + "`"
			}
			profCell = strings.Join(formatted, ", ")
		}

		srcCell := "—"
		if s := formatSourceSummary(v.Sources, true); s != "" {
			srcCell = "`" + escapeMarkdownCode(s) + "`"
		}

		descCell := "—"
		if v.Description != "" {
			descCell = escapeMarkdownText(v.Description)
		}

		fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %s | %s |\n",
			escapeMarkdownCode(v.Name), req, defCell, profCell, srcCell, descCell)
	}

	b.WriteString(end)
	return b.String()
}

// HasReadmeMarkers reports whether content contains a supported springenv marker pair.
func HasReadmeMarkers(content string) bool {
	_, _, ok := findMarkerPair(content)
	return ok
}

// UpdateReadmeContent replaces the content inside <!-- springenv:start -->...<!-- springenv:end -->
// (or <!-- env-table:start -->...<!-- env-table:end -->), preserving whichever marker pair exists.
// If no markers are found, it appends a new "## Environment Variables" section.
func UpdateReadmeContent(existing string, vars []model.EnvVar, maskSecrets bool) (updated string, hadMarkers bool) {
	norm := strings.ReplaceAll(existing, "\r\n", "\n")
	startMarker, endMarker, found := findMarkerPair(norm)
	if !found {
		table := GenerateMarkdown(vars, MarkdownOptions{
			MaskSecrets: maskSecrets,
			StartMarker: SpringEnvStartMarker,
			EndMarker:   SpringEnvEndMarker,
		})
		trimmed := strings.TrimRight(norm, "\n")
		if trimmed == "" {
			return "## Environment Variables\n\n" + table + "\n", false
		}
		return trimmed + "\n\n## Environment Variables\n\n" + table + "\n", false
	}

	table := GenerateMarkdown(vars, MarkdownOptions{
		MaskSecrets: maskSecrets,
		StartMarker: startMarker,
		EndMarker:   endMarker,
	})
	startIdx := strings.Index(norm, startMarker)
	endIdx := strings.Index(norm[startIdx:], endMarker)
	endIdx += startIdx + len(endMarker)

	result := norm[:startIdx] + table + norm[endIdx:]
	if !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	return result, true
}

func findMarkerPair(content string) (start, end string, ok bool) {
	pairs := [][2]string{
		{SpringEnvStartMarker, SpringEnvEndMarker},
		{EnvTableStartMarker, EnvTableEndMarker},
	}
	for _, pair := range pairs {
		si := strings.Index(content, pair[0])
		if si == -1 {
			continue
		}
		if ei := strings.Index(content[si+len(pair[0]):], pair[1]); ei != -1 {
			return pair[0], pair[1], true
		}
	}
	return "", "", false
}

func escapeMarkdownText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.TrimSpace(s)
}

func escapeMarkdownCode(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "`", `'`)
	return s
}
