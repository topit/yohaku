package mathnote

import (
	"regexp"
	"strings"
)

// RenamePaste allocates names in block order. A reference reads the most
// recent assignment above it, including on the RHS of a reassignment.
func RenamePaste(text, prefix string, used map[string]bool) string {
	// A description may already be in the editor. Parse it with the paste,
	// but never rename an assignment that begins outside the pasted text.
	all := strings.Split(prefix+text, "\n")
	lines := all
	if _, start, _ := LineVariableSpan(all[0]); start < len(prefix) {
		lines = lines[1:]
	}
	// Reserve non-conflicting definitions before allocating any replacements.
	reserved := map[string]bool{}
	for _, line := range lines {
		if name := LineVariable(line); name != "" {
			reserved[name] = true
		}
	}
	renames := map[string]string{}
	for i, line := range lines {
		name, start, rhs := LineVariableSpan(line)
		if name == "" {
			lines[i] = renameReferences(line, renames)
			continue
		}
		value := renameReferences(line[rhs:], renames)
		next := name
		if used[name] {
			if previous := renames[name]; previous != "" {
				next = previous
			}
			for used[next] || reserved[next] {
				next = incrementName(next)
			}
			renames[name] = next
		}
		used[next] = true
		lines[i] = line[:start] + next + line[start+len(name):rhs] + value
	}
	return strings.Join(all, "\n")[len(prefix):]
}

// Increment the decimal suffix without dropping padding or overflowing an int.
func incrementName(name string) string {
	b := []byte(name)
	i := len(b) - 1
	for b[i] == '9' {
		b[i] = '0'
		i--
	}
	if b[i] >= '0' && b[i] <= '8' {
		b[i]++
		return string(b)
	}
	return name[:i+1] + "1" + string(b[i+1:])
}

var pasteWord = regexp.MustCompile(`[\pL\pN_$]+`)
var beforeReference = regexp.MustCompile(`(?:[+*/^%(×÷-]|\b[xX])$`)
var afterReference = regexp.MustCompile(`^(?:[+*/^%)×÷-]|[xX]\b)`)

func renameReferences(line string, names map[string]string) string {
	if len(names) == 0 {
		return line
	}
	code, _, _ := strings.Cut(line, "#")
	code, _, annotated := strings.Cut(code, "=")
	if strings.ContainsAny(code, "\"'") || strings.Contains(code, "://") {
		return line
	}
	var out strings.Builder
	last := 0
	for _, span := range pasteWord.FindAllStringIndex(code, -1) {
		start, end := span[0], span[1]
		next := names[code[start:end]]
		if next == "" {
			continue
		}
		// A word in a description isn't a reference. Require a standalone
		// expression or an adjacent operator, argument separator or bracket.
		left, right := strings.TrimSpace(code[:start]), strings.TrimSpace(code[end:])
		// Only the last operator and its word boundary matter, even on long lines.
		operand := beforeReference.MatchString(left[max(0, len(left)-2):]) || afterReference.MatchString(right)
		argument := strings.HasSuffix(left, ",") && strings.Contains(left, "(") ||
			strings.HasPrefix(right, ",") && strings.Contains(right, ")")
		if !operand && !argument && !(right == "" && (left == "" || annotated)) {
			continue
		}
		out.WriteString(line[last:start])
		out.WriteString(next)
		last = end
	}
	out.WriteString(line[last:])
	return out.String()
}
