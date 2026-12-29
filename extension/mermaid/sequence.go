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
	declaration = regexp.MustCompile(`^(?:participant|actor)\s+([^\s:,]+)(?:\s+as\s+(.+))?$`)
	message     = regexp.MustCompile(`^([^\s:]+?)\s*(--?>>?)\s*([+-]?)\s*([^\s:]+)\s*:\s*(.+)$`)
	note        = regexp.MustCompile(`(?i)^note\s+over\s+([^\s,:]+)(?:\s*,\s*([^\s,:]+))?\s*:\s*(.+)$`)
)

func parseSequence(lines []sourceLine) (*sequenceDiagram, error) {
	d := &sequenceDiagram{ids: map[string]int{}}
	var stack []sourceLine
	header := false
	number := 0
	active := map[int]int{}
	for _, ln := range lines {
		s := ln.text

		if !header {
			if s != "sequenceDiagram" {
				return nil, ln.errorf("expected sequenceDiagram")
			}
			header = true
			continue
		}
		if len(s) > 1024 {
			return nil, ln.errorf("line too long")
		}
		key := strings.Fields(s)[0]
		switch key {
		case "alt", "opt", "loop", "par", "critical", "break", "else", "and", "option", "end":
			depth := len(stack)
			switch key {
			case "end", "else", "and", "option":
				if depth == 0 {
					return nil, ln.errorf("unexpected %s", key)
				}
				depth--
				if key == "end" {
					if s != "end" {
						return nil, ln.errorf("expected end")
					}
					stack = stack[:depth]
				} else if strings.Fields(stack[depth].text)[0] != map[string]string{"else": "alt", "and": "par", "option": "critical"}[key] {
					return nil, ln.errorf("unexpected %s in %s", key, stack[depth].text)
				}
			default:
				if depth >= 12 {
					return nil, ln.errorf("too many nested fragments")
				}
				stack = append(stack, ln)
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
						return nil, ln.errorf("inactive sender")
					}
				}
				d.events = append(d.events, event{from: a, to: z, text: text, arrow: m[2], activation: m[3]})
			default:
				return nil, ln.errorf("unsupported sequence statement")
			}
		}
		if len(d.labels) > 24 || len(d.events) > 256 {
			return nil, ln.errorf("too many participants or messages")
		}
	}
	if len(stack) > 0 {
		return nil, stack[len(stack)-1].errorf("missing end for %s", stack[len(stack)-1].text)
	}
	if len(d.labels) == 0 {
		return nil, lines[0].errorf("empty sequence")
	}
	return d, nil
}
