package model

// SourceKind identifies where an environment variable reference was discovered.
type SourceKind string

const (
	SourceYAML                   SourceKind = "yaml"
	SourceProperties             SourceKind = "properties"
	SourceJavaValue              SourceKind = "java-value"
	SourceKotlinValue            SourceKind = "kotlin-value"
	SourceJavaConfigProperties   SourceKind = "java-config-properties"
	SourceKotlinConfigProperties SourceKind = "kotlin-config-properties"
)

// WarningCode categorizes static analysis warnings emitted during scanning.
type WarningCode string

const (
	WarningHardcodedSecret     WarningCode = "HARDCODED_SECRET"
	WarningSpELExpression      WarningCode = "SPEL_EXPRESSION"
	WarningConflictingDefaults WarningCode = "CONFLICTING_DEFAULTS"
	WarningParseError          WarningCode = "PARSE_ERROR"
)

// SourceRef points to a single occurrence of an environment variable in source code or config.
type SourceRef struct {
	File        string     `json:"file"`
	Line        int        `json:"line"`
	Kind        SourceKind `json:"kind"`
	Profile     string     `json:"profile,omitempty"`
	PropertyKey string     `json:"propertyKey,omitempty"`
	HasDefault  bool       `json:"hasDefault"`
	Default     string     `json:"default,omitempty"`
}

// EnvVar represents a deduplicated environment variable extracted from a Spring Boot project.
type EnvVar struct {
	Name            string      `json:"name"`
	Default         string      `json:"default,omitempty"`
	HasDefault      bool        `json:"hasDefault"`
	Required        bool        `json:"required"`
	Sensitive       bool        `json:"sensitive"`
	HardcodedSecret bool        `json:"hardcodedSecret,omitempty"`
	Profiles        []string    `json:"profiles,omitempty"`
	PropertyKeys    []string    `json:"propertyKeys,omitempty"`
	Description     string      `json:"description,omitempty"`
	Sources         []SourceRef `json:"sources"`
}

// Warning reports a non-fatal issue found while scanning (for example, a hardcoded secret default or SpEL expression).
type Warning struct {
	Code     WarningCode `json:"code"`
	Message  string      `json:"message"`
	File     string      `json:"file"`
	Line     int         `json:"line"`
	Variable string      `json:"variable,omitempty"`
}

// RawFinding is an intermediate discovery produced by an individual parser before merging/deduplication.
type RawFinding struct {
	Name          string
	Default       string
	HasDefault    bool
	ExplicitReq   bool // True when annotated with @NotNull/@NotBlank/@NotEmpty (for @ConfigurationProperties)
	FromConfigPrp bool // True for @ConfigurationProperties-derived findings
	File          string
	Line          int
	Kind          SourceKind
	Profile       string
	PropertyKey   string
	Description   string
}

// ScanResult holds the final output of scanning a Spring Boot project.
type ScanResult struct {
	Variables         []EnvVar          `json:"variables"`
	Warnings          []Warning         `json:"warnings,omitempty"`
	ScannedFiles      int               `json:"scannedFiles"`
	DefinedProperties map[string]string `json:"-"`
}
