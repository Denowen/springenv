package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Denowen/springenv/internal/config"
	"github.com/Denowen/springenv/internal/model"
	"github.com/Denowen/springenv/internal/parser"
)

// Options customizes a project scan.
type Options struct {
	Config  config.Config
	Profile string
}

var defaultSkipDirs = map[string]bool{
	".git":         true,
	".gradle":      true,
	".idea":        true,
	".mvn":         true,
	".vscode":      true,
	"build":        true,
	"dist":         true,
	"node_modules": true,
	"out":          true,
	"target":       true,
	"vendor":       true,
}

// Scan recursively scans rootDir for Spring Boot environment variable references.
// It never opens .env or .env.* files.
func Scan(rootDir string, opts Options) (*model.ScanResult, error) {
	info, err := os.Stat(rootDir)
	if err != nil {
		return nil, fmt.Errorf("stat %q: %w", rootDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", rootDir)
	}

	var rawFindings []model.RawFinding
	var warnings []model.Warning
	definedProps := make(map[string]string)
	scannedFiles := 0

	err = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if relSlash == "." {
			return nil
		}

		name := d.Name()
		if d.IsDir() {
			if defaultSkipDirs[name] {
				return filepath.SkipDir
			}
			if !opts.Config.IncludeTests && isTestDir(relSlash, name) {
				return filepath.SkipDir
			}
			if matchesAnyGlob(relSlash, opts.Config.IgnorePaths) || matchesAnyGlob(name, opts.Config.IgnorePaths) {
				return filepath.SkipDir
			}
			return nil
		}

		// Explicitly never read real .env files.
		if name == ".env" || strings.HasPrefix(name, ".env.") {
			return nil
		}

		if matchesAnyGlob(relSlash, opts.Config.IgnorePaths) || matchesAnyGlob(name, opts.Config.IgnorePaths) {
			return nil
		}

		lower := strings.ToLower(name)
		switch {
		case isSpringYAML(lower):
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			scannedFiles++
			res, parseErr := parser.ParseYAML(relSlash, data)
			warnings = append(warnings, res.Warnings...)
			if parseErr == nil {
				rawFindings = append(rawFindings, res.Findings...)
				mergeProps(definedProps, res.DefinedProperties)
			}
		case isSpringProperties(lower):
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			scannedFiles++
			res := parser.ParseProperties(relSlash, data)
			rawFindings = append(rawFindings, res.Findings...)
			mergeProps(definedProps, res.DefinedProperties)
		case strings.HasSuffix(lower, ".java"):
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			scannedFiles++
			res := parser.ParseSource(relSlash, data, false, opts.Config.ConfigPropertiesEnabled())
			rawFindings = append(rawFindings, res.Findings...)
			warnings = append(warnings, res.Warnings...)
		case strings.HasSuffix(lower, ".kt"):
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			scannedFiles++
			res := parser.ParseSource(relSlash, data, true, opts.Config.ConfigPropertiesEnabled())
			rawFindings = append(rawFindings, res.Findings...)
			warnings = append(warnings, res.Warnings...)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	vars, mergeWarnings := mergeFindings(rawFindings, definedProps, opts)
	warnings = append(warnings, mergeWarnings...)

	sort.Slice(warnings, func(i, j int) bool {
		if warnings[i].File != warnings[j].File {
			return warnings[i].File < warnings[j].File
		}
		if warnings[i].Line != warnings[j].Line {
			return warnings[i].Line < warnings[j].Line
		}
		return warnings[i].Code < warnings[j].Code
	})

	return &model.ScanResult{
		Variables:         vars,
		Warnings:          warnings,
		ScannedFiles:      scannedFiles,
		DefinedProperties: definedProps,
	}, nil
}

func isSpringConfigBase(base string) bool {
	if base == "application" || base == "bootstrap" {
		return true
	}
	if strings.HasPrefix(base, "application-") && len(base) > len("application-") {
		return true
	}
	if strings.HasPrefix(base, "bootstrap-") && len(base) > len("bootstrap-") {
		return true
	}
	return false
}

func isSpringYAML(lowerName string) bool {
	switch {
	case strings.HasSuffix(lowerName, ".yaml"):
		return isSpringConfigBase(strings.TrimSuffix(lowerName, ".yaml"))
	case strings.HasSuffix(lowerName, ".yml"):
		return isSpringConfigBase(strings.TrimSuffix(lowerName, ".yml"))
	default:
		return false
	}
}

func isSpringProperties(lowerName string) bool {
	if !strings.HasSuffix(lowerName, ".properties") {
		return false
	}
	return isSpringConfigBase(strings.TrimSuffix(lowerName, ".properties"))
}

func isTestDir(relSlash, name string) bool {
	if relSlash == "src/test" || strings.HasSuffix(relSlash, "/src/test") {
		return true
	}
	return name == "test" && !strings.Contains(relSlash, "src/main")
}

func mergeProps(dst, src map[string]string) {
	for k, v := range src {
		if _, exists := dst[k]; !exists {
			dst[k] = v
		}
	}
}

func matchesAnyGlob(s string, patterns []string) bool {
	for _, p := range patterns {
		if p == "" {
			continue
		}
		if ok, _ := filepath.Match(p, s); ok {
			return true
		}
		if s == p || strings.HasPrefix(s, strings.TrimSuffix(p, "/")+"/") {
			return true
		}
	}
	return false
}

func mergeFindings(raw []model.RawFinding, definedProps map[string]string, opts Options) ([]model.EnvVar, []model.Warning) {
	// Filter by active profile BEFORE indexing and merging so inactive profile
	// sources and defaults never leak into the result.
	if opts.Profile != "" {
		filtered := make([]model.RawFinding, 0, len(raw))
		for _, f := range raw {
			prof := f.Profile
			if prof == "" {
				prof = "default"
			}
			if prof == "default" || prof == opts.Profile {
				filtered = append(filtered, f)
			}
		}
		raw = filtered
	}

	// Index explicit YAML/properties placeholder bindings by normalized Spring property key
	// so @ConfigurationProperties fields do not duplicate already-bound ${ENV_VAR} entries.
	explicitByPropKey := make(map[string][]string)
	explicitSet := make(map[string]map[string]bool)
	for _, f := range raw {
		if f.FromConfigPrp || f.PropertyKey == "" {
			continue
		}
		if !opts.Config.IncludeSpringProps && parser.IsLikelyInternalSpringProp(f.Name, definedProps) {
			continue
		}
		normKey := parser.NormalizePropertyKey("", f.PropertyKey)
		if explicitSet[normKey] == nil {
			explicitSet[normKey] = make(map[string]bool)
		}
		if !explicitSet[normKey][f.Name] {
			explicitSet[normKey][f.Name] = true
			explicitByPropKey[normKey] = append(explicitByPropKey[normKey], f.Name)
		}
	}

	type accumulator struct {
		name             string
		sources          []model.SourceRef
		profiles         map[string]bool
		propKeys         map[string]bool
		descriptions     []string
		hasExplicitRef   bool
		explicitMissing  bool // true if any explicit ${VAR} has no default
		configPropReq    bool // true if @ConfigurationProperties has @NotNull/@NotBlank/@NotEmpty without default
		defaultsByProf   map[string]map[string]model.SourceRef
		firstDefault     string
		firstDefaultProf string
		hasAnyDefault    bool
		defaultSource    model.SourceRef
	}

	accMap := make(map[string]*accumulator)
	getAcc := func(name string) *accumulator {
		if a, ok := accMap[name]; ok {
			return a
		}
		a := &accumulator{
			name:           name,
			profiles:       make(map[string]bool),
			propKeys:       make(map[string]bool),
			defaultsByProf: make(map[string]map[string]model.SourceRef),
		}
		accMap[name] = a
		return a
	}

	var warnings []model.Warning

	for _, f := range raw {
		// Filter out internal Spring/JVM property placeholders unless opted in.
		if !f.FromConfigPrp && !opts.Config.IncludeSpringProps && parser.IsLikelyInternalSpringProp(f.Name, definedProps) {
			continue
		}

		// Apply ignoreVars filter.
		if matchesAnyGlob(f.Name, opts.Config.IgnoreVars) {
			continue
		}

		targetNames := []string{f.Name}
		defVal := f.Default
		hasDef := f.HasDefault
		explicitReq := f.ExplicitReq

		if f.FromConfigPrp && f.PropertyKey != "" {
			normKey := parser.NormalizePropertyKey("", f.PropertyKey)
			if boundNames := explicitByPropKey[normKey]; len(boundNames) > 0 {
				// Attach metadata to the explicit env var(s) bound to this property key.
				targetNames = boundNames
			} else if yamlDef, ok := definedProps[normKey]; ok {
				// Inherit literal default from application*.yml / .properties.
				defVal = yamlDef
				hasDef = true
				explicitReq = false
			}
		}

		for _, targetName := range targetNames {
			if matchesAnyGlob(targetName, opts.Config.IgnoreVars) {
				continue
			}
			a := getAcc(targetName)
			prof := f.Profile
			if prof == "" {
				prof = "default"
			}
			a.profiles[prof] = true
			if f.PropertyKey != "" {
				a.propKeys[f.PropertyKey] = true
			}
			if f.Description != "" && !containsString(a.descriptions, f.Description) {
				a.descriptions = append(a.descriptions, f.Description)
			}

			ref := model.SourceRef{
				File:        f.File,
				Line:        f.Line,
				Kind:        f.Kind,
				Profile:     prof,
				PropertyKey: f.PropertyKey,
				HasDefault:  hasDef,
				Default:     defVal,
			}
			a.sources = append(a.sources, ref)

			if f.FromConfigPrp {
				if explicitReq {
					a.configPropReq = true
				}
			} else {
				a.hasExplicitRef = true
				if !hasDef {
					a.explicitMissing = true
				}
			}

			if hasDef {
				if a.defaultsByProf[prof] == nil {
					a.defaultsByProf[prof] = make(map[string]model.SourceRef)
				}
				if _, seen := a.defaultsByProf[prof][defVal]; !seen {
					a.defaultsByProf[prof][defVal] = ref
				}

				shouldReplaceDefault := false
				if !a.hasAnyDefault {
					shouldReplaceDefault = true
				} else if opts.Profile != "" {
					// When targeting a specific profile, prefer its overrides over "default".
					shouldReplaceDefault = a.firstDefaultProf != opts.Profile && prof == opts.Profile
				} else {
					shouldReplaceDefault = a.firstDefaultProf != "default" && prof == "default"
				}
				if shouldReplaceDefault {
					a.hasAnyDefault = true
					a.firstDefault = defVal
					a.firstDefaultProf = prof
					a.defaultSource = ref
				}
			}
		}
	}

	vars := make([]model.EnvVar, 0, len(accMap))
	for _, a := range accMap {
		// Sort sources deterministically and deduplicate identical entries.
		sort.Slice(a.sources, func(i, j int) bool {
			if a.sources[i].File != a.sources[j].File {
				return a.sources[i].File < a.sources[j].File
			}
			if a.sources[i].Line != a.sources[j].Line {
				return a.sources[i].Line < a.sources[j].Line
			}
			if a.sources[i].Profile != a.sources[j].Profile {
				return a.sources[i].Profile < a.sources[j].Profile
			}
			return a.sources[i].Kind < a.sources[j].Kind
		})
		a.sources = dedupeSourceRefs(a.sources)

		profiles := sortedProfiles(a.profiles)
		propKeys := sortedKeys(a.propKeys)

		required := false
		if a.hasExplicitRef {
			required = a.explicitMissing
		} else {
			required = a.configPropReq && !a.hasAnyDefault
		}

		// Detect conflicting non-empty defaults within the same profile.
		for prof, defs := range a.defaultsByProf {
			var nonEmpty []string
			for d := range defs {
				if d != "" {
					nonEmpty = append(nonEmpty, d)
				}
			}
			if len(nonEmpty) > 1 {
				sort.Strings(nonEmpty)
				ref := defs[nonEmpty[0]]
				warnings = append(warnings, model.Warning{
					Code:     model.WarningConflictingDefaults,
					Message:  fmt.Sprintf("%s has conflicting defaults in profile %q: %s", a.name, prof, strings.Join(nonEmpty, " vs ")),
					File:     ref.File,
					Line:     ref.Line,
					Variable: a.name,
				})
			}
		}

		sensitive := parser.IsSensitive(a.name, opts.Config.SensitivePatterns)
		hardcodedSecret := false
		if sensitive {
			type secretLoc struct {
				file string
				line int
			}
			warnedLocs := make(map[secretLoc]bool)
			for _, ref := range a.sources {
				if !ref.HasDefault || parser.IsPlaceholderDefault(ref.Default) {
					continue
				}
				hardcodedSecret = true
				loc := secretLoc{file: ref.File, line: ref.Line}
				if warnedLocs[loc] {
					continue
				}
				warnedLocs[loc] = true
				warnings = append(warnings, model.Warning{
					Code:     model.WarningHardcodedSecret,
					Message:  fmt.Sprintf("%s appears sensitive and has a hardcoded default value", a.name),
					File:     ref.File,
					Line:     ref.Line,
					Variable: a.name,
				})
			}
		}

		desc := ""
		if len(a.descriptions) > 0 {
			desc = a.descriptions[0]
		}

		vars = append(vars, model.EnvVar{
			Name:            a.name,
			Default:         a.firstDefault,
			HasDefault:      a.hasAnyDefault,
			Required:        required,
			Sensitive:       sensitive,
			HardcodedSecret: hardcodedSecret,
			Profiles:        profiles,
			PropertyKeys:    propKeys,
			Description:     desc,
			Sources:         a.sources,
		})
	}

	sort.Slice(vars, func(i, j int) bool {
		return vars[i].Name < vars[j].Name
	})

	return vars, warnings
}

func dedupeSourceRefs(refs []model.SourceRef) []model.SourceRef {
	if len(refs) <= 1 {
		return refs
	}
	out := refs[:1]
	for _, r := range refs[1:] {
		prev := out[len(out)-1]
		if prev.File == r.File && prev.Line == r.Line && prev.Profile == r.Profile && prev.Kind == r.Kind {
			continue
		}
		out = append(out, r)
	}
	return out
}

func sortedProfiles(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for p := range m {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i] == "default" {
			return true
		}
		if out[j] == "default" {
			return false
		}
		return out[i] < out[j]
	})
	return out
}

func sortedKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func containsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}
