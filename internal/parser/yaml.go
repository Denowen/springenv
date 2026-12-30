package parser

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/Denowen/springenv/internal/model"
)

// YAMLResult contains findings and literal properties extracted from a YAML file.
type YAMLResult struct {
	Findings          []model.RawFinding
	DefinedProperties map[string]string
	Warnings          []model.Warning
}

// ParseYAML parses a single- or multi-document Spring YAML file preserving line numbers,
// document profiles (spring.config.activate.on-profile / spring.profiles), and comments.
func ParseYAML(relPath string, data []byte) (*YAMLResult, error) {
	res := &YAMLResult{
		DefinedProperties: make(map[string]string),
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return res, nil
	}

	fileProfile := ExtractProfileFromFilename(relPath)
	dec := yaml.NewDecoder(bytes.NewReader(data))

	docIdx := 0
	for {
		var doc yaml.Node
		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			res.Warnings = append(res.Warnings, model.Warning{
				Code:    model.WarningParseError,
				Message: fmt.Sprintf("YAML parse error (document %d): %v", docIdx+1, err),
				File:    relPath,
				Line:    1,
			})
			return res, err
		}
		docIdx++
		if doc.Kind == 0 || len(doc.Content) == 0 {
			continue
		}

		root := doc.Content[0]
		profiles := detectYAMLProfiles(root)
		if len(profiles) == 0 {
			profiles = []string{fileProfile}
		}

		walkYAMLNode(relPath, root, "", profiles, "", res)
	}

	return res, nil
}

func detectYAMLProfiles(root *yaml.Node) []string {
	if root == nil || root.Kind != yaml.MappingNode {
		return nil
	}
	if node := lookupYAMLDottedPath(root, "", "spring.config.activate.on-profile"); node != nil {
		return extractProfileNode(node)
	}
	if node := lookupYAMLDottedPath(root, "", "spring.profiles"); node != nil {
		return extractProfileNode(node)
	}
	return nil
}

// lookupYAMLDottedPath resolves a dotted property key across nested, flat dotted,
// or mixed YAML mapping structures (e.g. "spring.config.activate.on-profile").
func lookupYAMLDottedPath(node *yaml.Node, prefix, targetPath string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		k := node.Content[i]
		v := node.Content[i+1]
		fullKey := k.Value
		if prefix != "" {
			fullKey = prefix + "." + k.Value
		}
		if fullKey == targetPath {
			return v
		}
		if strings.HasPrefix(targetPath, fullKey+".") {
			if found := lookupYAMLDottedPath(v, fullKey, targetPath); found != nil {
				return found
			}
		}
	}
	return nil
}

func extractProfileNode(node *yaml.Node) []string {
	switch node.Kind {
	case yaml.ScalarNode:
		return ParseProfileExpression(node.Value)
	case yaml.SequenceNode:
		var out []string
		seen := make(map[string]bool)
		for _, item := range node.Content {
			if item.Kind == yaml.ScalarNode {
				for _, p := range ParseProfileExpression(item.Value) {
					if !seen[p] {
						seen[p] = true
						out = append(out, p)
					}
				}
			}
		}
		return out
	default:
		return nil
	}
}

func walkYAMLNode(relPath string, node *yaml.Node, prefix string, profiles []string, comment string, res *YAMLResult) {
	if node == nil {
		return
	}
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			k := node.Content[i]
			v := node.Content[i+1]
			keyPath := k.Value
			if prefix != "" {
				keyPath = prefix + "." + k.Value
			}
			c := pickYAMLComment(k, v)
			walkYAMLNode(relPath, v, keyPath, profiles, c, res)
		}
	case yaml.SequenceNode:
		for i, item := range node.Content {
			itemPath := fmt.Sprintf("%s[%d]", prefix, i)
			c := comment
			if item.HeadComment != "" || item.LineComment != "" {
				c = pickYAMLComment(item, item)
			}
			walkYAMLNode(relPath, item, itemPath, profiles, c, res)
		}
	case yaml.ScalarNode:
		val := node.Value
		if strings.Contains(val, "${") {
			phs := ExtractPlaceholders(val)
			for _, ph := range phs {
				for _, prof := range profiles {
					res.Findings = append(res.Findings, model.RawFinding{
						Name:        ph.Name,
						Default:     ph.Default,
						HasDefault:  ph.HasDefault,
						File:        relPath,
						Line:        node.Line,
						Kind:        model.SourceYAML,
						Profile:     prof,
						PropertyKey: prefix,
						Description: comment,
					})
				}
			}
		} else if prefix != "" && node.Tag != "!!null" {
			normKey := NormalizePropertyKey("", prefix)
			if _, exists := res.DefinedProperties[normKey]; !exists || containsProfile(profiles, "default") {
				res.DefinedProperties[normKey] = val
			}
			if _, exists := res.DefinedProperties[prefix]; !exists || containsProfile(profiles, "default") {
				res.DefinedProperties[prefix] = val
			}
		}
	}
}

func containsProfile(profiles []string, target string) bool {
	for _, p := range profiles {
		if p == target {
			return true
		}
	}
	return false
}

func pickYAMLComment(keyNode, valNode *yaml.Node) string {
	// Prefer inline comment on the value or key, then head comment above the key.
	if valNode != nil && valNode.LineComment != "" {
		return cleanComment(valNode.LineComment)
	}
	if keyNode != nil && keyNode.LineComment != "" {
		return cleanComment(keyNode.LineComment)
	}
	if keyNode != nil && keyNode.HeadComment != "" {
		return cleanComment(keyNode.HeadComment)
	}
	if valNode != nil && valNode.HeadComment != "" {
		return cleanComment(valNode.HeadComment)
	}
	return ""
}

func cleanComment(raw string) string {
	lines := strings.Split(raw, "\n")
	var cleaned []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "#")
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "---") {
			cleaned = append(cleaned, line)
		}
	}
	return strings.Join(cleaned, " ")
}
