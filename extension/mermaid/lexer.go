package mermaid

import (
	"iter"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A source line retains both indentation for mindmaps and a one-based rune
// column for diagnostics. Tokens refer to the original text when possible.
type sourceLine struct {
	text                   string
	number, column, indent int
	continues              bool
}

func scanSource(src string) ([]sourceLine, error) {
	lines := make([]sourceLine, 0, min(256, strings.Count(src, "\n")+1))
	var opening sourceLine
	var terminator string
	number := 0
	flow, quoted := false, false
	for raw := range strings.Lines(src) {
		number++
		left := strings.TrimLeftFunc(raw, unicode.IsSpace)
		text := strings.TrimSpace(left)
		if terminator != "" {
			if (terminator == "---" && text == "---") || (terminator == "}%%" && strings.HasSuffix(text, terminator)) {
				terminator = ""
			}
			continue
		}
		if text == "" && !quoted {
			continue
		}
		prefix := raw[:len(raw)-len(left)]
		col := utf8.RuneCountInString(prefix) + 1
		line := sourceLine{text: text, number: number, column: col, indent: col - 1 + 3*strings.Count(prefix, "\t")}
		if quoted {
			quoted = !openQuote(text)
			line.continues = quoted
			lines = append(lines, line)
			continue
		}
		switch {
		case len(lines) == 0 && text == "---":
			opening, terminator = line, "---"
		case strings.HasPrefix(text, "%%{"):
			if !strings.HasSuffix(text, "}%%") {
				opening, terminator = line, "}%%"
			}
		case strings.HasPrefix(text, "%%"):
			continue
		default:
			if len(lines) == 0 {
				flow = strings.HasPrefix(text, "flowchart") || strings.HasPrefix(text, "graph")
			}
			quoted = flow && openQuote(text)
			line.continues = quoted
			lines = append(lines, line)
		}
	}
	if terminator != "" {
		return nil, opening.errorf("unclosed Mermaid metadata")
	}
	if len(lines) == 0 {
		return nil, sourceLine{number: 1, column: 1}.errorf("missing Mermaid declaration")
	}
	return lines, nil
}

var br = regexp.MustCompile(`(?i)<br\s*/?>`)

var unescapeLabel = strings.NewReplacer("\\\"", "\"", "\\n", "\n", "\\;", ";", "\\]", "]")

func labelText(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	if strings.Contains(s, "\\") {
		s = unescapeLabel.Replace(s)
	}
	if strings.Contains(s, "<") {
		s = br.ReplaceAllString(s, "\n")
	}
	return s
}

// Ignore separators within quoted strings, escaped text and node delimiters.
func cutOutside(s, sep string) (string, string, bool) {
	quote := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && !strings.HasPrefix(s[i:], sep) {
			i++
			continue
		}
		if s[i] == '"' {
			quote = !quote
			continue
		}
		if !quote && strings.HasPrefix(s[i:], sep) {
			return s[:i], s[i+len(sep):], true
		}
	}
	return s, "", false
}

func statements(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == ';' {
			out = append(out, s[start:i])
			start = i + 1
			continue
		}
		var end string
		switch s[i] {
		case '"', '|':
			end = s[i : i+1]
		case '[':
			end = "]"
		case '(':
			end = ")"
		case '{':
			end = "}"
		default:
			continue
		}
		if end == "\"" {
			for i++; i < len(s); i++ {
				if s[i] == '\\' {
					i++
					continue
				}
				if s[i] == '"' {
					break
				}
			}
		} else if _, tail, ok := cutOutside(s[i+1:], end); ok {
			i = len(s) - len(tail) - 1
		}
	}
	return append(out, s[start:])
}

func openQuote(s string) bool {
	open := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == '"' {
			open = !open
		}
	}
	return open
}

// Only flowcharts use semicolons as statement separators. Preserve offsets
// across continuation lines, including non-ASCII text and quoted semicolons.
func flowStatements(lines []sourceLine) iter.Seq[sourceLine] {
	return func(yield func(sourceLine) bool) {
		for i := 0; i < len(lines); i++ {
			pos := lines[i]
			text := pos.text
			start := i
			for lines[i].continues && i+1 < len(lines) && len(text) < 4096 {
				i++
				text += "\n" + lines[i].text
			}
			if !strings.Contains(text, ";") {
				pos.text = text
				if !yield(pos) {
					return
				}
				continue
			}
			for _, raw := range statements(text) {
				leading := strings.TrimLeftFunc(raw, unicode.IsSpace)
				pos.column += utf8.RuneCountInString(raw[:len(raw)-len(leading)])
				pos.text = strings.TrimSpace(raw)
				if pos.text != "" && !yield(pos) {
					return
				}
				if n := strings.Count(raw, "\n"); n != 0 {
					start += n
					pos = lines[start]
					leading = raw[strings.LastIndexByte(raw, '\n')+1:]
				}
				pos.column += utf8.RuneCountInString(leading) + 1
			}
		}
	}
}
