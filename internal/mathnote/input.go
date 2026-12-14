package mathnote

import (
	"regexp"
	"strings"
	"unicode"
)

var assignment = regexp.MustCompile(`^([A-Za-z_][A-Za-z_0-9]*)\s*=\s*`)

// A month in the documented "1 月消费" label isn't a second amount.
var describedFormula = regexp.MustCompile(`^((?:(?:[1-9]|1[0-2])\s*月)?[\p{L}_:：]+(?:\s+[\p{L}_:：]+)*?\s+)` +
	`([+-]?)\s*(?:[0-9.(]|x[0-9]+\b|prev\b|[a-zA-Z_]\w*\()`)
var separateAmounts = regexp.MustCompile(`[0-9)]\s+(?:[A-Za-z_]+\s+)*(?:[0-9.]|x[0-9]+\b)`)
var brokenOperator = regexp.MustCompile(`[+*/^-]\s*(?:[*/^]|$)`)
var numberToken = regexp.MustCompile(`^[0-9][0-9,]*(\.[0-9]*)?([eE][+-]?[0-9]*)?`)
var groupedNumber = regexp.MustCompile(`^[0-9]{1,3}(,[0-9]{3})+(\.[0-9]*)?([eE][+-]?[0-9]*)?$`)

// LineVariable recognizes a visible scalar assignment, not a hidden line ID.
// The prefix travels with ordinary edits, undo, copy and session recovery.
func LineVariable(line string) string {
	name, _, _ := LineVariableSpan(line)
	return name
}

// LineVariableSpan returns the byte range of the editable assignment prefix.
func LineVariableSpan(line string) (name string, start, end int) {
	left, _, ok := strings.Cut(line, "=")
	if !ok || strings.Contains(left, "#") {
		return "", 0, 0
	}
	start = len(line) - len(strings.TrimLeftFunc(line, unicode.IsSpace))
	start += labelLength(line[start:])
	m := assignment.FindStringSubmatch(line[start:])
	if m == nil || strings.HasPrefix(line[start+len(m[0]):], "=") {
		return "", 0, 0
	}
	return m[1], start, start + len(m[0])
}

func labelLength(text string) int {
	m := describedFormula.FindStringSubmatch(text)
	if m == nil {
		return 0
	}
	// As in evaluate.js, "price + 1" is arithmetic, not a signed amount.
	if m[2] != "" && !strings.ContainsFunc(m[1], func(r rune) bool { return r > unicode.MaxASCII }) {
		return 0
	}
	return len(m[1])
}

// FormulaStart locates a single expression for the gutter action. Don't
// search past a number or operator to rescue a later, unrelated amount.
func FormulaStart(line string, variables map[string]bool) (int, bool) {
	code, _, _ := strings.Cut(line, "#")
	code, annotation, _ := strings.Cut(code, "=")
	text := strings.TrimSpace(code)
	if text == "" || strings.Contains(annotation, "=") {
		return 0, false
	}
	label := labelLength(text)
	// A known operand takes precedence over a description (e.g. x 2).
	first := strings.Fields(text)[0]
	known := variables[first] || first == "prev" || first == "pi" || first == "e" || first == "i"
	if known {
		label = 0
	} else if label == 0 && !strings.ContainsAny(text, "0123456789+-*/^%()×÷") {
		return 0, false
	}
	formula := text[label:]
	input := normalize(ungroupNumbers(formula))
	if separateAmounts.MatchString(input) || brokenOperator.MatchString(input) {
		return 0, false
	}
	depth := 0
	for _, r := range input {
		switch r {
		case ';', '，', '；':
			return 0, false
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return 0, false
			}
		case ',':
			if depth == 0 {
				return 0, false
			}
		default:
			if unicode.Is(unicode.Han, r) {
				return 0, false
			}
		}
	}
	return strings.Index(code, text) + label, depth == 0
}

// ungroupNumbers accepts complete thousands groups outside function arguments.
// Inside calls commas always separate arguments: max(1,234) still has two.
// Parenthesized arithmetic, e.g. (1,234 + 5), may use grouped numbers.
func ungroupNumbers(s string) string {
	var out strings.Builder
	var calls []bool
	inCall := false
	previous := rune(0)
	for i := 0; i < len(s); {
		c := s[i]
		if c == '#' || c == '\'' || c == '"' {
			out.WriteString(s[i:])
			break
		}
		if c == '(' {
			calls = append(calls, inCall)
			inCall = inCall || unicode.IsLetter(previous) || previous == '_'
		} else if c == ')' && len(calls) > 0 {
			inCall, calls = calls[len(calls)-1], calls[:len(calls)-1]
		}
		identifier := i > 0 && (s[i-1] >= 0x80 || s[i-1] == '_' ||
			s[i-1] >= 'a' && s[i-1] <= 'z' || s[i-1] >= 'A' && s[i-1] <= 'Z' ||
			s[i-1] >= '0' && s[i-1] <= '9')
		if c >= '0' && c <= '9' && !inCall && !identifier {
			value := numberToken.FindString(s[i:])
			if groupedNumber.MatchString(value) {
				out.WriteString(strings.ReplaceAll(value, ",", ""))
			} else {
				out.WriteString(value)
			}
			i += len(value)
			previous = '0'
			continue
		}
		out.WriteByte(c)
		if c != ' ' && c != '\t' {
			previous = rune(c)
		}
		i++
	}
	return out.String()
}
