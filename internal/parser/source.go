package parser

import (
	"regexp"
	"strings"

	"github.com/Denowen/springenv/internal/model"
)

// SourceResult holds findings and warnings extracted from a Java or Kotlin source file.
type SourceResult struct {
	Findings []model.RawFinding
	Warnings []model.Warning
}

var (
	valueAnnotationRe  = regexp.MustCompile(`@Value\s*\(`)
	configPropsAnnRe   = regexp.MustCompile(`@ConfigurationProperties\b(?:\s*\(([^)]*)\))?`)
	configPropsNamedRe = regexp.MustCompile(`(?:prefix|value)\s*=\s*"([^"]*)"`)
	configPropsPosRe   = regexp.MustCompile(`^\s*"([^"]*)"\s*$`)
	defaultValueAnnRe  = regexp.MustCompile(`@(?:(?:field|param|get|property):)?DefaultValue\s*\(\s*"([^"]*)"\s*\)`)
	requiredAnnRe      = regexp.MustCompile(`@(?:(?:field|param|get|property):)?(?:jakarta\.validation\.constraints\.|javax\.validation\.constraints\.)?(?:NotNull|NotBlank|NotEmpty)\b`)

	javaRecordRe      = regexp.MustCompile(`\brecord\s+([A-Za-z_][A-Za-z0-9_]*)\s*(?:<[^>]*>\s*)?\(`)
	javaClassRe       = regexp.MustCompile(`\b(?:class|interface)\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	javaFieldRe       = regexp.MustCompile(`(?m)^[ \t]*(?:(?:private|protected|public)\s+)?(?:[A-Za-z0-9_<>,.\[\]?]+\s+)+([a-zA-Z_][A-Za-z0-9_]*)\s*(?:=\s*([^;]+))?;`)
	javaStaticFinalRe = regexp.MustCompile(`\b(?:static|final)\b`)
	javaLiteralRe     = regexp.MustCompile(`^"((?:\\.|[^"\\])*)"$`)
	javaScalarDefRe   = regexp.MustCompile(`^(?:true|false|-?\d+(?:\.\d+)?[lLfFdD]?)$`)
	javaNestedClassRe = regexp.MustCompile(`\bstatic\s+class\s+([A-Za-z_][A-Za-z0-9_]*)\b`)

	ktClassRe         = regexp.MustCompile(`\b(?:data\s+|open\s+|inner\s+)?class\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	ktPropRe          = regexp.MustCompile(`\b(?:val|var)\s+([a-zA-Z_][A-Za-z0-9_]*)\s*:\s*([A-Za-z0-9_<>,.?* ]+?)(?:\s*=\s*([^,\n)]+))?(?:[,\n)]|$)`)
	ktBodyPropRe      = regexp.MustCompile(`(?m)^[ \t]*(?:(?:private|protected|public|internal|override|open|lateinit)\s+)*(?:val|var)\s+([a-zA-Z_][A-Za-z0-9_]*)\s*:\s*([A-Za-z0-9_<>,.?* ]+?)(?:\s*=\s*([^\n]+))?$`)
	ktIgnoreTypes     = map[string]bool{"Logger": true, "Log": true}
	javaIgnoreTypes   = map[string]bool{"Logger": true, "Log": true}
	kotlinSimpleTypes = map[string]bool{
		"String": true, "Int": true, "Long": true, "Double": true,
		"Float": true, "Boolean": true, "Short": true, "Byte": true,
		"Duration": true, "URI": true, "URL": true,
	}
	javaSimpleTypes = map[string]bool{
		"String": true, "int": true, "Integer": true, "long": true, "Long": true,
		"double": true, "Double": true, "float": true, "Float": true,
		"boolean": true, "Boolean": true, "short": true, "Short": true,
		"byte": true, "Byte": true, "Duration": true, "URI": true, "URL": true,
		"BigDecimal": true, "BigInteger": true,
	}
)

// ParseSource statically scans a Java (.java) or Kotlin (.kt) file for @Value
// and @ConfigurationProperties definitions without compiling or executing code.
func ParseSource(relPath string, data []byte, isKotlin bool, scanConfigProps bool) *SourceResult {
	res := &SourceResult{}
	raw := strings.ReplaceAll(string(data), "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	cleaned, lineComments := stripCommentsPreserveLines(raw, isKotlin)

	extractValueAnnotations(relPath, cleaned, lineComments, isKotlin, res)
	if scanConfigProps {
		extractConfigProperties(relPath, cleaned, lineComments, isKotlin, res)
	}

	return res
}

// stripCommentsPreserveLines replaces // and /* */ comments with spaces while keeping
// newlines and string literals intact, and records cleaned comment text per 1-based line.
func stripCommentsPreserveLines(src string, isKotlin bool) (string, map[int]string) {
	var out strings.Builder
	out.Grow(len(src))
	comments := make(map[int]string)

	n := len(src)
	line := 1
	i := 0
	for i < n {
		// Kotlin / Java text-block triple-quoted string.
		if i+2 < n && src[i] == '"' && src[i+1] == '"' && src[i+2] == '"' {
			out.WriteString(`"""`)
			i += 3
			for i < n {
				if i+2 < n && src[i] == '"' && src[i+1] == '"' && src[i+2] == '"' {
					out.WriteString(`"""`)
					i += 3
					break
				}
				if src[i] == '\n' {
					line++
				}
				out.WriteByte(src[i])
				i++
			}
			continue
		}
		// Double-quoted string literal.
		if src[i] == '"' {
			out.WriteByte('"')
			i++
			for i < n {
				ch := src[i]
				out.WriteByte(ch)
				if ch == '\\' && i+1 < n {
					i++
					if src[i] == '\n' {
						line++
					}
					out.WriteByte(src[i])
					i++
					continue
				}
				if ch == '\n' {
					line++
				}
				i++
				if ch == '"' {
					break
				}
			}
			continue
		}
		// Char literal.
		if src[i] == '\'' {
			out.WriteByte('\'')
			i++
			for i < n {
				ch := src[i]
				out.WriteByte(ch)
				if ch == '\\' && i+1 < n {
					i++
					out.WriteByte(src[i])
					i++
					continue
				}
				i++
				if ch == '\'' || ch == '\n' {
					if ch == '\n' {
						line++
					}
					break
				}
			}
			continue
		}
		// Line comment //.
		if i+1 < n && src[i] == '/' && src[i+1] == '/' {
			startLine := line
			var cb strings.Builder
			i += 2
			out.WriteString("  ")
			for i < n && src[i] != '\n' {
				cb.WriteByte(src[i])
				out.WriteByte(' ')
				i++
			}
			if c := strings.TrimSpace(cb.String()); c != "" {
				comments[startLine] = c
			}
			continue
		}
		// Block / Javadoc comment /* ... */.
		if i+1 < n && src[i] == '/' && src[i+1] == '*' {
			var cb strings.Builder
			i += 2
			out.WriteString("  ")
			for i < n {
				if i+1 < n && src[i] == '*' && src[i+1] == '/' {
					out.WriteString("  ")
					i += 2
					break
				}
				if src[i] == '\n' {
					if c := cleanDocLine(cb.String()); c != "" {
						comments[line] = c
					}
					cb.Reset()
					out.WriteByte('\n')
					line++
				} else {
					cb.WriteByte(src[i])
					out.WriteByte(' ')
				}
				i++
			}
			if c := cleanDocLine(cb.String()); c != "" {
				comments[line] = c
			}
			continue
		}

		if src[i] == '\n' {
			line++
		}
		out.WriteByte(src[i])
		i++
	}
	return out.String(), comments
}

func cleanDocLine(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "*")
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "@") {
		return ""
	}
	return s
}

func lineNumberAt(src string, offset int) int {
	if offset < 0 {
		offset = 0
	}
	if offset > len(src) {
		offset = len(src)
	}
	return strings.Count(src[:offset], "\n") + 1
}

func precedingComment(comments map[int]string, targetLine int) string {
	var parts []string
	// Look up to 4 lines above to handle annotations between javadoc and field/property.
	for l := targetLine - 1; l >= targetLine-5 && l >= 1; l-- {
		c, ok := comments[l]
		if !ok {
			if len(parts) > 0 {
				break
			}
			continue
		}
		parts = append([]string{c}, parts...)
	}
	return strings.Join(parts, " ")
}

func extractValueAnnotations(relPath, src string, comments map[int]string, isKotlin bool, res *SourceResult) {
	kind := model.SourceJavaValue
	if isKotlin {
		kind = model.SourceKotlinValue
	}

	indices := valueAnnotationRe.FindAllStringIndex(src, -1)
	for _, idx := range indices {
		openParen := idx[1] - 1
		closeParen := findMatchingDelimiter(src, openParen, '(', ')')
		if closeParen == -1 {
			continue
		}
		arg := src[openParen+1 : closeParen]
		lineNo := lineNumberAt(src, idx[0])
		literals := extractStringLiterals(arg, isKotlin)
		if len(literals) == 0 {
			continue
		}
		combined := strings.Join(literals, "")
		if isKotlin {
			combined = strings.ReplaceAll(combined, `\${`, `${`)
			combined = strings.ReplaceAll(combined, `\#{`, `#{`)
		}

		if strings.Contains(combined, "#{") {
			res.Warnings = append(res.Warnings, model.Warning{
				Code:    model.WarningSpELExpression,
				Message: "SpEL expression detected in @Value; manual review required",
				File:    relPath,
				Line:    lineNo,
			})
		}

		phs := ExtractPlaceholders(combined)
		desc := precedingComment(comments, lineNo)
		for _, ph := range phs {
			res.Findings = append(res.Findings, model.RawFinding{
				Name:        ph.Name,
				Default:     ph.Default,
				HasDefault:  ph.HasDefault,
				File:        relPath,
				Line:        lineNo,
				Kind:        kind,
				Profile:     "default",
				Description: desc,
			})
		}
	}
}

func extractStringLiterals(s string, isKotlin bool) []string {
	var out []string
	n := len(s)
	i := 0
	for i < n {
		if i+2 < n && s[i] == '"' && s[i+1] == '"' && s[i+2] == '"' {
			start := i + 3
			i = start
			for i+2 < n && !(s[i] == '"' && s[i+1] == '"' && s[i+2] == '"') {
				i++
			}
			out = append(out, s[start:i])
			if i+2 < n {
				i += 3
			}
			continue
		}
		if s[i] == '"' {
			var b strings.Builder
			i++
			for i < n {
				ch := s[i]
				if ch == '\\' && i+1 < n {
					next := s[i+1]
					// Preserve Kotlin escaped \${ so caller can normalize it cleanly.
					if isKotlin && next == '$' {
						b.WriteString(`\$`)
					} else {
						switch next {
						case 'n':
							b.WriteByte('\n')
						case 't':
							b.WriteByte('\t')
						case 'r':
							b.WriteByte('\r')
						default:
							b.WriteByte(next)
						}
					}
					i += 2
					continue
				}
				if ch == '"' {
					i++
					break
				}
				b.WriteByte(ch)
				i++
			}
			out = append(out, b.String())
			continue
		}
		i++
	}
	return out
}

func findMatchingDelimiter(src string, openIdx int, openChar, closeChar byte) int {
	depth := 0
	n := len(src)
	for i := openIdx; i < n; i++ {
		if i+2 < n && src[i] == '"' && src[i+1] == '"' && src[i+2] == '"' {
			i += 3
			for i+2 < n && !(src[i] == '"' && src[i+1] == '"' && src[i+2] == '"') {
				i++
			}
			i += 2
			continue
		}
		if src[i] == '"' {
			i++
			for i < n {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if src[i] == '"' {
					break
				}
				i++
			}
			continue
		}
		if src[i] == openChar {
			depth++
		} else if src[i] == closeChar {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func extractConfigProperties(relPath, src string, comments map[int]string, isKotlin bool, res *SourceResult) {
	matches := configPropsAnnRe.FindAllStringSubmatchIndex(src, -1)
	for _, m := range matches {
		prefix := ""
		if m[2] >= 0 && m[3] >= 0 {
			arg := src[m[2]:m[3]]
			prefix = parseConfigPropsPrefix(arg)
		}
		afterAnn := src[m[1]:]

		if isKotlin {
			parseKotlinConfigClass(relPath, src, m[1], afterAnn, prefix, comments, res)
		} else {
			parseJavaConfigClass(relPath, src, m[1], afterAnn, prefix, comments, res)
		}
	}
}

func parseConfigPropsPrefix(arg string) string {
	if m := configPropsNamedRe.FindStringSubmatch(arg); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	if m := configPropsPosRe.FindStringSubmatch(arg); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func parseJavaConfigClass(relPath, src string, baseOffset int, afterAnn string, prefix string, comments map[int]string, res *SourceResult) {
	// Limit search for class/record declaration to the next 400 chars after annotation.
	searchWindow := afterAnn
	if len(searchWindow) > 400 {
		searchWindow = searchWindow[:400]
	}

	// Java record check first.
	if rm := javaRecordRe.FindStringSubmatchIndex(searchWindow); rm != nil {
		openParen := baseOffset + rm[1] - 1
		closeParen := findMatchingDelimiter(src, openParen, '(', ')')
		if closeParen != -1 {
			params := src[openParen+1 : closeParen]
			parseJavaRecordParams(relPath, src, openParen+1, params, prefix, comments, res)
		}
		return
	}

	cm := javaClassRe.FindStringSubmatchIndex(searchWindow)
	if cm == nil {
		return
	}
	openBraceRel := strings.IndexByte(afterAnn[cm[1]:], '{')
	if openBraceRel == -1 {
		return
	}
	openBrace := baseOffset + cm[1] + openBraceRel
	closeBrace := findMatchingDelimiter(src, openBrace, '{', '}')
	if closeBrace == -1 {
		return
	}
	parseJavaClassBody(relPath, src, openBrace+1, closeBrace, prefix, comments, res)
}

func parseJavaRecordParams(relPath, src string, paramsStart int, params string, prefix string, comments map[int]string, res *SourceResult) {
	parts := splitTopLevelComma(params)
	cursor := 0
	for _, part := range parts {
		idx := strings.Index(params[cursor:], part)
		partOffset := paramsStart + cursor
		if idx >= 0 {
			partOffset = paramsStart + cursor + idx
			cursor += idx + len(part)
		}
		leadingWS := len(part) - len(strings.TrimLeft(part, " \t\n\r"))
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		trimmedOffset := partOffset + leadingWS

		required := requiredAnnRe.MatchString(trimmed)
		defVal, hasDef := extractDefaultValueAnnotation(trimmed)

		// Remove annotations from declaration to extract type and name.
		noAnn := stripLeadingAnnotations(trimmed)
		fields := strings.Fields(noAnn)
		if len(fields) < 2 {
			continue
		}
		fieldType := baseTypeName(fields[len(fields)-2])
		fieldName := fields[len(fields)-1]
		if !javaSimpleTypes[fieldType] {
			continue
		}

		declOffset := trimmedOffset
		if di := strings.Index(trimmed, noAnn); di >= 0 {
			declOffset = trimmedOffset + di
		}
		commentLine := lineNumberAt(src, trimmedOffset)
		declLine := lineNumberAt(src, declOffset)
		emitConfigProp(relPath, prefix, fieldName, defVal, hasDef, required, declLine, model.SourceJavaConfigProperties, precedingComment(comments, commentLine), res)
	}
}

type textSpan struct{ s, e int }

type nestedClassInfo struct {
	name     string
	absOpen  int
	absClose int
}

func parseJavaClassBody(relPath, src string, start, end int, prefix string, comments map[int]string, res *SourceResult) {
	body := src[start:end]

	// First detect nested static classes so we can skip their bodies when scanning outer fields
	// and match them to their owning field name (e.g. "private SmtpConfig smtp;" -> prefix + ".smtp").
	var nestedSpans []textSpan
	var nestedClasses []nestedClassInfo
	for _, nm := range javaNestedClassRe.FindAllStringSubmatchIndex(body, -1) {
		nestedName := body[nm[2]:nm[3]]
		ob := strings.IndexByte(body[nm[1]:], '{')
		if ob == -1 {
			continue
		}
		absOpen := start + nm[1] + ob
		absClose := findMatchingDelimiter(src, absOpen, '{', '}')
		if absClose == -1 {
			continue
		}
		nestedSpans = append(nestedSpans, textSpan{s: absOpen - start, e: absClose - start})
		nestedClasses = append(nestedClasses, nestedClassInfo{
			name:     nestedName,
			absOpen:  absOpen,
			absClose: absClose,
		})
	}

	nestedFieldNames := make(map[string]string, len(nestedClasses))
	for _, nc := range nestedClasses {
		nestedFieldNames[nc.name] = nc.name
	}

	// Scan top-level field declarations inside this class body (depth == 0).
	depth := 0
	lineStart := 0
	var annBuf strings.Builder
	for i := 0; i <= len(body); i++ {
		if i < len(body) {
			ch := body[i]
			if ch == '{' {
				depth++
			} else if ch == '}' && depth > 0 {
				depth--
			}
			if ch != '\n' {
				continue
			}
		}
		lineText := body[lineStart:i]
		absLineStart := start + lineStart
		lineStart = i + 1

		if depth != 0 || insideAnySpan(absLineStart-start, nestedSpans) {
			annBuf.Reset()
			continue
		}

		trimmed := strings.TrimSpace(lineText)
		if trimmed == "" {
			annBuf.Reset()
			continue
		}
		if strings.HasPrefix(trimmed, "@") && !strings.Contains(trimmed, ";") {
			annBuf.WriteString(trimmed)
			annBuf.WriteByte(' ')
			continue
		}

		if !strings.HasSuffix(trimmed, ";") {
			// Skip methods, constructors, or multi-line statements not ending with ';'.
			if !strings.HasPrefix(trimmed, "@") {
				annBuf.Reset()
			}
			continue
		}

		if javaStaticFinalRe.MatchString(trimmed) {
			annBuf.Reset()
			continue
		}

		// Check if this field references a nested static class (allow "new SmtpConfig()").
		fullDecl := strings.TrimSpace(strings.SplitN(trimmed, "=", 2)[0])
		fullDecl = strings.TrimSuffix(fullDecl, ";")
		tokens := strings.Fields(stripLeadingAnnotations(fullDecl))
		if len(tokens) >= 2 {
			rawType := baseTypeName(tokens[len(tokens)-2])
			rawName := tokens[len(tokens)-1]
			if _, isNested := nestedFieldNames[rawType]; isNested {
				nestedFieldNames[rawType] = rawName
				annBuf.Reset()
				continue
			}
		}

		if strings.Contains(trimmed, "(") {
			annBuf.Reset()
			continue
		}

		fm := javaFieldRe.FindStringSubmatch(lineText)
		if fm == nil {
			annBuf.Reset()
			continue
		}

		// Check field type is a scalar/config-friendly type (skip Logger, complex beans).
		if len(tokens) < 2 {
			annBuf.Reset()
			continue
		}
		fieldType := baseTypeName(tokens[len(tokens)-2])
		fieldName := fm[1]
		if javaIgnoreTypes[fieldType] || !javaSimpleTypes[fieldType] {
			annBuf.Reset()
			continue
		}

		combinedAnns := annBuf.String() + " " + trimmed
		required := requiredAnnRe.MatchString(combinedAnns)
		defVal, hasDef := extractDefaultValueAnnotation(combinedAnns)
		if !hasDef && strings.TrimSpace(fm[2]) != "" {
			if lit, ok := parseJavaLiteral(strings.TrimSpace(fm[2])); ok {
				defVal = lit
				hasDef = true
			}
		}

		lineNo := lineNumberAt(src, absLineStart)
		desc := precedingComment(comments, lineNo)
		emitConfigProp(relPath, prefix, fieldName, defVal, hasDef, required, lineNo, model.SourceJavaConfigProperties, desc, res)
		annBuf.Reset()
	}

	// Now recurse into nested static classes using their matched field names.
	for _, nc := range nestedClasses {
		nestedPrefix := joinPrefixAndField(prefix, nestedFieldNames[nc.name])
		parseJavaClassBody(relPath, src, nc.absOpen+1, nc.absClose, nestedPrefix, comments, res)
	}
}

func insideAnySpan(pos int, spans []textSpan) bool {
	for _, sp := range spans {
		if pos >= sp.s && pos <= sp.e {
			return true
		}
	}
	return false
}

func parseKotlinConfigClass(relPath, src string, baseOffset int, afterAnn string, prefix string, comments map[int]string, res *SourceResult) {
	searchWindow := afterAnn
	if len(searchWindow) > 400 {
		searchWindow = searchWindow[:400]
	}
	cm := ktClassRe.FindStringSubmatchIndex(searchWindow)
	if cm == nil {
		return
	}

	// Check primary constructor (...).
	afterName := baseOffset + cm[1]
	rest := src[afterName:]
	trimStart := 0
	for trimStart < len(rest) && (rest[trimStart] == ' ' || rest[trimStart] == '\t' || rest[trimStart] == '\n') {
		trimStart++
	}
	// Skip optional "constructor" keyword.
	if strings.HasPrefix(rest[trimStart:], "constructor") {
		trimStart += len("constructor")
		for trimStart < len(rest) && (rest[trimStart] == ' ' || rest[trimStart] == '\t' || rest[trimStart] == '\n') {
			trimStart++
		}
	}

	bodySearchOffset := afterName + trimStart
	if trimStart < len(rest) && rest[trimStart] == '(' {
		openParen := afterName + trimStart
		closeParen := findMatchingDelimiter(src, openParen, '(', ')')
		if closeParen != -1 {
			ctor := src[openParen+1 : closeParen]
			parseKotlinParams(relPath, src, openParen+1, ctor, prefix, comments, res)
			bodySearchOffset = closeParen + 1
		}
	}

	// Also inspect optional class body {...}.
	bodyRest := src[bodySearchOffset:]
	trimBody := 0
	for trimBody < len(bodyRest) && (bodyRest[trimBody] == ' ' || bodyRest[trimBody] == '\t' || bodyRest[trimBody] == '\n') {
		trimBody++
	}
	if trimBody < len(bodyRest) && bodyRest[trimBody] == '{' {
		openBrace := bodySearchOffset + trimBody
		closeBrace := findMatchingDelimiter(src, openBrace, '{', '}')
		if closeBrace != -1 {
			parseKotlinBodyProps(relPath, src, openBrace+1, closeBrace, prefix, comments, res)
		}
	}
}

func parseKotlinParams(relPath, src string, start int, ctor string, prefix string, comments map[int]string, res *SourceResult) {
	parts := splitTopLevelComma(ctor)
	cursor := 0
	for _, part := range parts {
		idx := strings.Index(ctor[cursor:], part)
		partOffset := start + cursor
		if idx >= 0 {
			partOffset = start + cursor + idx
			cursor += idx + len(part)
		}
		leadingWS := len(part) - len(strings.TrimLeft(part, " \t\n\r"))
		trimmed := strings.TrimSpace(part)
		if trimmed == "" || (!strings.Contains(trimmed, "val ") && !strings.Contains(trimmed, "var ")) {
			continue
		}
		trimmedOffset := partOffset + leadingWS

		pmLoc := ktPropRe.FindStringSubmatchIndex(trimmed)
		if pmLoc == nil {
			continue
		}
		fieldName := trimmed[pmLoc[2]:pmLoc[3]]
		fieldType := baseTypeName(trimmed[pmLoc[4]:pmLoc[5]])
		if ktIgnoreTypes[fieldType] || !kotlinSimpleTypes[fieldType] {
			continue
		}

		required := requiredAnnRe.MatchString(trimmed)
		defVal, hasDef := extractDefaultValueAnnotation(trimmed)
		if !hasDef && pmLoc[6] >= 0 {
			rawDef := strings.TrimSpace(trimmed[pmLoc[6]:pmLoc[7]])
			if rawDef != "" {
				if lit, ok := parseJavaLiteral(rawDef); ok {
					defVal = lit
					hasDef = true
				}
			}
		}

		commentLine := lineNumberAt(src, trimmedOffset)
		declLine := lineNumberAt(src, trimmedOffset+pmLoc[0])
		emitConfigProp(relPath, prefix, fieldName, defVal, hasDef, required, declLine, model.SourceKotlinConfigProperties, precedingComment(comments, commentLine), res)
	}
}

func parseKotlinBodyProps(relPath, src string, start, end int, prefix string, comments map[int]string, res *SourceResult) {
	body := src[start:end]
	depth := 0
	lineStart := 0
	var annBuf strings.Builder
	for i := 0; i <= len(body); i++ {
		if i < len(body) {
			ch := body[i]
			if ch == '{' {
				depth++
			} else if ch == '}' && depth > 0 {
				depth--
			}
			if ch != '\n' {
				continue
			}
		}
		lineText := body[lineStart:i]
		absLineStart := start + lineStart
		lineStart = i + 1

		if depth != 0 {
			annBuf.Reset()
			continue
		}
		trimmed := strings.TrimSpace(lineText)
		if trimmed == "" {
			annBuf.Reset()
			continue
		}
		if strings.HasPrefix(trimmed, "@") && !strings.Contains(trimmed, "val ") && !strings.Contains(trimmed, "var ") {
			annBuf.WriteString(trimmed)
			annBuf.WriteByte(' ')
			continue
		}
		pm := ktBodyPropRe.FindStringSubmatch(lineText)
		if pm == nil {
			annBuf.Reset()
			continue
		}
		fieldName := pm[1]
		fieldType := baseTypeName(pm[2])
		if ktIgnoreTypes[fieldType] || !kotlinSimpleTypes[fieldType] {
			annBuf.Reset()
			continue
		}

		combinedAnns := annBuf.String() + " " + trimmed
		required := requiredAnnRe.MatchString(combinedAnns)
		defVal, hasDef := extractDefaultValueAnnotation(combinedAnns)
		if !hasDef && strings.TrimSpace(pm[3]) != "" {
			if lit, ok := parseJavaLiteral(strings.TrimSpace(pm[3])); ok {
				defVal = lit
				hasDef = true
			}
		}

		lineNo := lineNumberAt(src, absLineStart)
		emitConfigProp(relPath, prefix, fieldName, defVal, hasDef, required, lineNo, model.SourceKotlinConfigProperties, precedingComment(comments, lineNo), res)
		annBuf.Reset()
	}
}

func emitConfigProp(relPath, prefix, fieldName, defVal string, hasDef, required bool, lineNo int, kind model.SourceKind, desc string, res *SourceResult) {
	envName := PropertyToEnvVar(prefix, fieldName)
	if envName == "" {
		return
	}
	propKey := NormalizePropertyKey(prefix, fieldName)
	res.Findings = append(res.Findings, model.RawFinding{
		Name:          envName,
		Default:       defVal,
		HasDefault:    hasDef,
		ExplicitReq:   required && !hasDef,
		FromConfigPrp: true,
		File:          relPath,
		Line:          lineNo,
		Kind:          kind,
		Profile:       "default",
		PropertyKey:   propKey,
		Description:   desc,
	})
}

func extractDefaultValueAnnotation(s string) (string, bool) {
	if m := defaultValueAnnRe.FindStringSubmatch(s); len(m) == 2 {
		return m[1], true
	}
	return "", false
}

func parseJavaLiteral(expr string) (string, bool) {
	expr = strings.TrimSpace(expr)
	if m := javaLiteralRe.FindStringSubmatch(expr); len(m) == 2 {
		return m[1], true
	}
	if javaScalarDefRe.MatchString(expr) {
		return strings.TrimRight(expr, "lLfFdD"), true
	}
	return "", false
}

func baseTypeName(t string) string {
	t = strings.TrimSpace(t)
	t = strings.TrimSuffix(t, "?")
	if idx := strings.IndexByte(t, '<'); idx >= 0 {
		t = t[:idx]
	}
	if idx := strings.LastIndexByte(t, '.'); idx >= 0 {
		t = t[idx+1:]
	}
	return strings.TrimSpace(t)
}

func stripLeadingAnnotations(s string) string {
	i := 0
	n := len(s)
	for i < n {
		for i < n && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
			i++
		}
		if i < n && s[i] == '@' {
			i++
			for i < n && s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '(' {
				i++
			}
			if i < n && s[i] == '(' {
				if closeIdx := findMatchingDelimiter(s, i, '(', ')'); closeIdx != -1 {
					i = closeIdx + 1
				}
			}
			continue
		}
		break
	}
	return strings.TrimSpace(s[i:])
}

func splitTopLevelComma(s string) []string {
	var parts []string
	depth := 0
	inStr := false
	start := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inStr {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '(', '{', '[', '<':
			depth++
		case ')', '}', ']', '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}
