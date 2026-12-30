package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Denowen/springenv/internal/config"
	"github.com/Denowen/springenv/internal/generator"
	"github.com/Denowen/springenv/internal/model"
	"github.com/Denowen/springenv/internal/scanner"
)

var (
	buildVersion = "dev"
	buildCommit  = "none"
	buildDate    = "unknown"
)

// SetBuildInfo sets version metadata injected via ldflags.
func SetBuildInfo(version, commit, date string) {
	if version != "" {
		buildVersion = version
	}
	if commit != "" {
		buildCommit = commit
	}
	if date != "" {
		buildDate = date
	}
}

type commonFlags struct {
	envOut            string
	envOutSet         bool
	noEnv             bool
	updateReadme      bool
	readmePath        string
	readmePathSet     bool
	checkMode         bool
	stdout            bool
	format            string
	profile           string
	groupBy           string
	groupBySet        bool
	includeTests      bool
	includeTestsSet   bool
	noConfigProps     bool
	includeSpringPrps bool
	includeSpringSet  bool
	noMask            bool
	strictSecrets     bool
	strictSecretsSet  bool
	configPath        string
	ghAnnotations     bool
	quiet             bool
}

// Run executes the springenv CLI and returns a process exit code:
// 0 = success, 1 = drift or strict-secrets violation, 2 = usage or runtime error.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "generate", "gen":
		return runGenerateOrCheck(rest, false, stdout, stderr)
	case "check":
		return runGenerateOrCheck(rest, true, stdout, stderr)
	case "scan":
		return runScan(rest, stdout, stderr)
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "springenv %s (commit %s, built %s)\n", buildVersion, buildCommit, buildDate)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "springenv: unknown command %q\n\n", cmd)
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `springenv — Static Spring Boot environment variable generator & CI drift checker

Usage:
  springenv <command> [flags] [path]

Commands:
  generate   Generate .env.example and optionally update README.md table
  check      Verify .env.example (and README.md markers) are up to date (exit 1 on drift)
  scan       Print discovered environment variables to stdout without writing files
  version    Print version information
  help       Show this help message

Examples:
  springenv generate
  springenv generate --update-readme
  springenv generate --stdout --format markdown
  springenv check --strict-secrets
  springenv scan --format json ./my-spring-app

Run "springenv <command> --help" for command-specific flags.
`)
}

func bindCommonFlags(fs *flag.FlagSet, f *commonFlags) {
	fs.StringVar(&f.envOut, "env-out", "", "Output path for .env.example (default: .env.example)")
	fs.BoolVar(&f.noEnv, "no-env", false, "Skip generating or checking .env.example")
	fs.BoolVar(&f.updateReadme, "update-readme", false, "Update or append the environment variable table in README.md")
	fs.StringVar(&f.readmePath, "readme", "", "Path to README file (default: README.md)")
	fs.BoolVar(&f.checkMode, "check", false, "Check for drift instead of writing files (exit 1 if outdated)")
	fs.BoolVar(&f.stdout, "stdout", false, "Write generated output to stdout instead of files")
	fs.StringVar(&f.format, "format", "env", "Output format for --stdout / scan: env, markdown, json")
	fs.StringVar(&f.profile, "profile", "", "Filter output to variables active in default or the specified Spring profile")
	fs.StringVar(&f.groupBy, "group-by", "", "Grouping for .env.example: required, prefix, profile, none")
	fs.BoolVar(&f.includeTests, "include-tests", false, "Include src/test and test directories when scanning")
	fs.BoolVar(&f.noConfigProps, "no-config-properties", false, "Disable @ConfigurationProperties static scanning")
	fs.BoolVar(&f.includeSpringPrps, "include-spring-props", false, "Include internal Spring/JVM property placeholders")
	fs.BoolVar(&f.noMask, "no-mask", false, "Do not mask hardcoded sensitive default values")
	fs.BoolVar(&f.strictSecrets, "strict-secrets", false, "Exit 1 if any hardcoded sensitive default is detected")
	fs.StringVar(&f.configPath, "config", "", "Path to optional .springenv.yml config file")
	fs.BoolVar(&f.ghAnnotations, "github-annotations", false, "Emit GitHub Actions workflow annotations for warnings/errors")
	fs.BoolVar(&f.quiet, "quiet", false, "Suppress informational output")
}

func trackExplicitFlags(fs *flag.FlagSet, f *commonFlags) {
	fs.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "env-out":
			f.envOutSet = true
		case "readme":
			f.readmePathSet = true
		case "group-by":
			f.groupBySet = true
		case "include-tests":
			f.includeTestsSet = true
		case "include-spring-props":
			f.includeSpringSet = true
		case "strict-secrets":
			f.strictSecretsSet = true
		}
	})
}

func resolveConfigAndScan(rootDir string, f *commonFlags) (config.Config, *model.ScanResult, error) {
	cfg, err := config.Load(rootDir, f.configPath)
	if err != nil {
		return cfg, nil, err
	}

	if f.envOutSet {
		cfg.EnvFile = f.envOut
	}
	if f.readmePathSet {
		cfg.ReadmeFile = f.readmePath
	}
	if f.groupBySet {
		cfg.GroupBy = f.groupBy
	}
	if f.includeTestsSet {
		cfg.IncludeTests = f.includeTests
	}
	if f.noConfigProps {
		disabled := false
		cfg.ConfigProperties = &disabled
	}
	if f.includeSpringSet {
		cfg.IncludeSpringProps = f.includeSpringPrps
	}
	if f.noMask {
		disabled := false
		cfg.MaskSecrets = &disabled
	}
	if f.strictSecretsSet {
		cfg.StrictSecrets = f.strictSecrets
	}

	if err := cfg.Validate(); err != nil {
		return cfg, nil, err
	}

	res, err := scanner.Scan(rootDir, scanner.Options{
		Config:  cfg,
		Profile: f.profile,
	})
	if err != nil {
		return cfg, nil, err
	}
	return cfg, res, nil
}

func runGenerateOrCheck(args []string, forceCheck bool, stdout, stderr io.Writer) int {
	name := "generate"
	if forceCheck {
		name = "check"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)

	var f commonFlags
	bindCommonFlags(fs, &f)
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	trackExplicitFlags(fs, &f)

	if forceCheck {
		f.checkMode = true
	}

	rootDir := "."
	if fs.NArg() > 1 {
		fmt.Fprintf(stderr, "springenv %s: expected at most one directory argument, got %d\n", name, fs.NArg())
		return 2
	}
	if fs.NArg() == 1 {
		rootDir = fs.Arg(0)
	}

	cfg, res, err := resolveConfigAndScan(rootDir, &f)
	if err != nil {
		fmt.Fprintf(stderr, "springenv %s: %v\n", name, err)
		return 2
	}

	useGH := f.ghAnnotations || os.Getenv("GITHUB_ACTIONS") == "true"
	emitWarnings(res.Warnings, useGH, f.quiet, stderr)

	if f.stdout {
		out, err := renderFormat(res, cfg, f.format)
		if err != nil {
			fmt.Fprintf(stderr, "springenv %s: %v\n", name, err)
			return 2
		}
		_, _ = io.WriteString(stdout, out)
		if hasStrictSecretViolation(cfg, res) {
			return 1
		}
		return 0
	}

	envContent := generator.GenerateEnv(res.Variables, generator.EnvOptions{
		GroupBy:     cfg.GroupBy,
		MaskSecrets: cfg.MaskSecretsEnabled(),
	})

	envTarget := resolveOutputPath(rootDir, cfg.EnvFile)
	readmeTarget := resolveOutputPath(rootDir, cfg.ReadmeFile)

	// In check mode, also validate README if it already contains springenv markers.
	shouldCheckReadme := f.updateReadme
	var existingReadme string
	var readmeExists bool
	if data, err := os.ReadFile(readmeTarget); err == nil {
		existingReadme = string(data)
		readmeExists = true
		if f.checkMode && !shouldCheckReadme && generator.HasReadmeMarkers(existingReadme) {
			shouldCheckReadme = true
		}
	}

	if f.checkMode {
		drifted := false
		if !f.noEnv {
			d, diff, err := generator.CheckFile(envTarget, envContent, true)
			if err != nil {
				fmt.Fprintf(stderr, "springenv check: %v\n", err)
				return 2
			}
			if d {
				drifted = true
				fmt.Fprintf(stderr, "DRIFT detected in %s:\n%s\n", cfg.EnvFile, diff)
				if useGH {
					fmt.Fprintf(stderr, "::error file=%s::%s is out of date. Run `springenv generate`.\n", cfg.EnvFile, cfg.EnvFile)
				}
			}
		}

		if shouldCheckReadme {
			if !readmeExists {
				drifted = true
				fmt.Fprintf(stderr, "DRIFT detected in %s:\n  %s does not exist\n", cfg.ReadmeFile, cfg.ReadmeFile)
				if useGH {
					fmt.Fprintf(stderr, "::error file=%s::%s does not exist.\n", cfg.ReadmeFile, cfg.ReadmeFile)
				}
			} else {
				updated, _ := generator.UpdateReadmeContent(existingReadme, res.Variables, cfg.MaskSecretsEnabled())
				if generator.NormalizeLineEndings(existingReadme) != generator.NormalizeLineEndings(updated) {
					drifted = true
					diff := generator.DiffLines(generator.NormalizeLineEndings(existingReadme), generator.NormalizeLineEndings(updated))
					fmt.Fprintf(stderr, "DRIFT detected in %s:\n%s\n", cfg.ReadmeFile, diff)
					if useGH {
						fmt.Fprintf(stderr, "::error file=%s::%s environment table is out of date. Run `springenv generate --update-readme`.\n", cfg.ReadmeFile, cfg.ReadmeFile)
					}
				}
			}
		}

		strictFail := hasStrictSecretViolation(cfg, res)
		if drifted {
			fmt.Fprintln(stderr, "\nRun `springenv generate` (with `--update-readme` if applicable) to fix drift.")
			return 1
		}
		if strictFail {
			fmt.Fprintln(stderr, "springenv check: failed due to --strict-secrets violation(s)")
			return 1
		}
		if !f.quiet {
			fmt.Fprintf(stdout, "OK: %d variable(s) checked across %d file(s), no drift detected.\n", len(res.Variables), res.ScannedFiles)
		}
		return 0
	}

	// Write mode.
	var written []string
	if !f.noEnv {
		if err := os.MkdirAll(filepath.Dir(envTarget), 0o755); err != nil {
			fmt.Fprintf(stderr, "springenv generate: %v\n", err)
			return 2
		}
		if err := os.WriteFile(envTarget, []byte(envContent), 0o644); err != nil {
			fmt.Fprintf(stderr, "springenv generate: %v\n", err)
			return 2
		}
		written = append(written, cfg.EnvFile)
	}

	if f.updateReadme {
		updated, _ := generator.UpdateReadmeContent(existingReadme, res.Variables, cfg.MaskSecretsEnabled())
		if err := os.MkdirAll(filepath.Dir(readmeTarget), 0o755); err != nil {
			fmt.Fprintf(stderr, "springenv generate: %v\n", err)
			return 2
		}
		if err := os.WriteFile(readmeTarget, []byte(updated), 0o644); err != nil {
			fmt.Fprintf(stderr, "springenv generate: %v\n", err)
			return 2
		}
		written = append(written, cfg.ReadmeFile)
	}

	if !f.quiet {
		fmt.Fprintf(stdout, "Scanned %d file(s), found %d variable(s), %d warning(s).\n", res.ScannedFiles, len(res.Variables), len(res.Warnings))
		for _, w := range written {
			fmt.Fprintf(stdout, "Updated %s\n", w)
		}
	}

	if hasStrictSecretViolation(cfg, res) {
		return 1
	}
	return 0
}

func runScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var f commonFlags
	bindCommonFlags(fs, &f)
	// Default format for scan is "table" unless user sets --format explicitly.
	f.format = "table"
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	trackExplicitFlags(fs, &f)

	rootDir := "."
	if fs.NArg() > 1 {
		fmt.Fprintf(stderr, "springenv scan: expected at most one directory argument, got %d\n", fs.NArg())
		return 2
	}
	if fs.NArg() == 1 {
		rootDir = fs.Arg(0)
	}

	cfg, res, err := resolveConfigAndScan(rootDir, &f)
	if err != nil {
		fmt.Fprintf(stderr, "springenv scan: %v\n", err)
		return 2
	}

	useGH := f.ghAnnotations || os.Getenv("GITHUB_ACTIONS") == "true"
	emitWarnings(res.Warnings, useGH, f.quiet, stderr)

	switch strings.ToLower(f.format) {
	case "table":
		printScanTable(stdout, res, cfg)
	default:
		out, err := renderFormat(res, cfg, f.format)
		if err != nil {
			fmt.Fprintf(stderr, "springenv scan: %v\n", err)
			return 2
		}
		_, _ = io.WriteString(stdout, out)
	}

	if hasStrictSecretViolation(cfg, res) {
		return 1
	}
	return 0
}

func renderFormat(res *model.ScanResult, cfg config.Config, format string) (string, error) {
	switch strings.ToLower(format) {
	case "env":
		return generator.GenerateEnv(res.Variables, generator.EnvOptions{
			GroupBy:     cfg.GroupBy,
			MaskSecrets: cfg.MaskSecretsEnabled(),
		}), nil
	case "markdown", "md":
		return generator.GenerateMarkdown(res.Variables, generator.MarkdownOptions{
			MaskSecrets: cfg.MaskSecretsEnabled(),
		}) + "\n", nil
	case "json":
		return generator.GenerateJSON(res)
	default:
		return "", fmt.Errorf("unsupported format %q (expected env, markdown, or json)", format)
	}
}

func printScanTable(w io.Writer, res *model.ScanResult, cfg config.Config) {
	if len(res.Variables) == 0 {
		fmt.Fprintf(w, "Scanned %d file(s). No environment variables found.\n", res.ScannedFiles)
		return
	}

	nameW, defW, profW := len("VARIABLE"), len("DEFAULT"), len("PROFILES")
	for _, v := range res.Variables {
		if len(v.Name) > nameW {
			nameW = len(v.Name)
		}
		def := displayDefault(v, cfg.MaskSecretsEnabled())
		if len(def) > defW {
			defW = len(def)
		}
		prof := strings.Join(v.Profiles, ",")
		if len(prof) > profW {
			profW = len(prof)
		}
	}
	if defW > 32 {
		defW = 32
	}

	fmt.Fprintf(w, "%-*s  %-8s  %-*s  %-*s  %s\n", nameW, "VARIABLE", "REQUIRED", defW, "DEFAULT", profW, "PROFILES", "SOURCE")
	fmt.Fprintf(w, "%s  %s  %s  %s  %s\n",
		strings.Repeat("-", nameW),
		strings.Repeat("-", 8),
		strings.Repeat("-", defW),
		strings.Repeat("-", profW),
		strings.Repeat("-", 24),
	)
	for _, v := range res.Variables {
		req := "no"
		if v.Required {
			req = "yes"
		}
		def := displayDefault(v, cfg.MaskSecretsEnabled())
		if len(def) > defW {
			def = def[:defW-3] + "..."
		}
		prof := strings.Join(v.Profiles, ",")
		src := ""
		if len(v.Sources) > 0 {
			src = fmt.Sprintf("%s:%d", v.Sources[0].File, v.Sources[0].Line)
			if len(v.Sources) > 1 {
				src += fmt.Sprintf(" (+%d)", len(v.Sources)-1)
			}
		}
		fmt.Fprintf(w, "%-*s  %-8s  %-*s  %-*s  %s\n", nameW, v.Name, req, defW, def, profW, prof, src)
	}
	fmt.Fprintf(w, "\nScanned %d file(s): %d variable(s), %d warning(s).\n", res.ScannedFiles, len(res.Variables), len(res.Warnings))
}

func displayDefault(v model.EnvVar, mask bool) string {
	if v.HardcodedSecret && mask {
		return "(masked)"
	}
	if !v.HasDefault {
		return "-"
	}
	if v.Default == "" {
		return `""`
	}
	return v.Default
}

func emitWarnings(warnings []model.Warning, useGH, quiet bool, w io.Writer) {
	if quiet && !useGH {
		return
	}
	for _, warn := range warnings {
		if useGH {
			fmt.Fprintf(w, "::warning file=%s,line=%d::[%s] %s\n", warn.File, warn.Line, warn.Code, warn.Message)
		} else {
			fmt.Fprintf(w, "WARN [%s] %s:%d: %s\n", warn.Code, warn.File, warn.Line, warn.Message)
		}
	}
}

func hasStrictSecretViolation(cfg config.Config, res *model.ScanResult) bool {
	if !cfg.StrictSecrets {
		return false
	}
	for _, w := range res.Warnings {
		if w.Code == model.WarningHardcodedSecret {
			return true
		}
	}
	return false
}

func resolveOutputPath(rootDir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(rootDir, p)
}

// reorderArgs moves flags before positional arguments so invocations like
// "springenv generate ./my-app --update-readme" work with Go's standard flag package.
func reorderArgs(fs *flag.FlagSet, args []string) []string {
	type boolFlagger interface{ IsBoolFlag() bool }
	boolFlags := make(map[string]bool)
	fs.VisitAll(func(fl *flag.Flag) {
		if bf, ok := fl.Value.(boolFlagger); ok && bf.IsBoolFlag() {
			boolFlags[fl.Name] = true
		}
	})

	flags := make([]string, 0, len(args))
	positionals := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i:]...)
			break
		}
		if len(arg) > 1 && arg[0] == '-' {
			flags = append(flags, arg)
			trimmed := strings.TrimLeft(arg, "-")
			if trimmed == "" || strings.Contains(trimmed, "=") {
				continue
			}
			// Limit leading dash stripping to at most two dashes.
			name := arg[1:]
			if strings.HasPrefix(arg, "--") {
				name = arg[2:]
			}
			if name == "h" || name == "help" || boolFlags[name] {
				continue
			}
			if i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positionals = append(positionals, arg)
	}

	return append(flags, positionals...)
}
