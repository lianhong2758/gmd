package mermaid

import (
	"fmt"
	"regexp"
	"strings"
)

type event struct {
	from, to                int
	fragment                string
	depth                   int
	text, arrow, activation string
}
type sequenceDiagram struct {
	labels []string
	ids    map[string]int
	events []event
}

func (d *sequenceDiagram) participant(id string) int {
	if i, ok := d.ids[id]; ok {
		return i
	}
	i := len(d.labels)
	d.ids[id] = i
	d.labels = append(d.labels, id)
	return i
}

var (
	declaration = regexp.MustCompile("^(?:participant|actor)\\s+([^\\s:,]+)(?:\\s+as\\s+(.+))?$")
	message     = regexp.MustCompile("^([^\\s:]+?)\\s*(--?>>?)\\s*([+-]?)\\s*([^\\s:]+)\\s*:\\s*(.+)$")
	note        = regexp.MustCompile("(?i)^note\\s+over\\s+([^\\s,:]+)(?:\\s*,\\s*([^\\s,:]+))?\\s*:\\s*(.+)$")
)

func parseSequence(src string) (*sequenceDiagram, error) {
	d := &sequenceDiagram{ids: map[string]int{}}
	var stack []string
	header := false
	number := 0
	active := map[int]int{}
	for i, line := range strings.Split(src, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		if !header {
			if s != "sequenceDiagram" {
				return nil, fmt.Errorf("expected sequenceDiagram")
			}
			header = true
			continue
		}
		if len(s) > 1024 {
			return nil, fmt.Errorf("line %d too long", i+1)
		}
		key := strings.Fields(s)[0]
		switch key {
		case "alt", "opt", "loop", "par", "critical", "break", "else", "and", "option", "end":
			depth := len(stack)
			switch key {
			case "end", "else", "and", "option":
				if depth == 0 {
					return nil, fmt.Errorf("line %d: unexpected %s", i+1, key)
				}
				depth--
				if key == "end" {
					if s != "end" {
						return nil, fmt.Errorf("line %d: expected end", i+1)
					}
					stack = stack[:depth]
				} else if stack[depth] != map[string]string{"else": "alt", "and": "par", "option": "critical"}[key] {
					return nil, fmt.Errorf("line %d: unexpected %s in %s", i+1, key, stack[depth])
				}
			default:
				if depth >= 12 {
					return nil, fmt.Errorf("line %d: too many nested fragments", i+1)
				}
				stack = append(stack, key)
			}
			d.events = append(d.events, event{fragment: key, depth: depth, text: s})
		default:
			switch {
			case s == "autonumber":
				number = 1
			case declaration.MatchString(s):
				m := declaration.FindStringSubmatch(s)
				id := d.participant(m[1])
				if m[2] != "" {
					d.labels[id] = m[2]
				}
			case note.MatchString(s):
				m := note.FindStringSubmatch(s)
				a := d.participant(m[1])
				z := a
				if m[2] != "" {
					z = d.participant(m[2])
				}
				d.events = append(d.events, event{from: a, to: z, text: m[3]})
			case message.MatchString(s):
				m := message.FindStringSubmatch(s)
				a, z := d.participant(m[1]), d.participant(m[4])
				text := m[5]
				if number > 0 {
					text = fmt.Sprintf("%d. %s", number, text)
					number++
				}
				switch m[3] {
				case "+":
					active[z]++
				case "-":
					active[a]--
					if active[a] < 0 {
						return nil, fmt.Errorf("line %d: inactive sender", i+1)
					}
				}
				d.events = append(d.events, event{from: a, to: z, text: text, arrow: m[2], activation: m[3]})
			default:
				return nil, fmt.Errorf("line %d: unsupported sequence statement", i+1)
			}
		}
		if len(d.labels) > 24 || len(d.events) > 256 {
			return nil, fmt.Errorf("too many participants or messages")
		}
	}
	if len(stack) > 0 {
		return nil, fmt.Errorf("line %d: missing end for %s", len(strings.Split(src, "\n")), stack[len(stack)-1])
	}
	if len(d.labels) == 0 {
		return nil, fmt.Errorf("empty sequence")
	}
	return d, nil
}
