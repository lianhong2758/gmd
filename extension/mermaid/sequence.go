package mermaid

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lianhong2758/gmd"
)

type event struct {
	from, to                int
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
	declaration = regexp.MustCompile("^participant\\s+([^\\s:,]+)(?:\\s+as\\s+(.+))?$")
	message     = regexp.MustCompile("^([^\\s:]+?)\\s*(--?>>?)\\s*([+-]?)\\s*([^\\s:]+)\\s*:\\s*(.+)$")
	note        = regexp.MustCompile("(?i)^note\\s+over\\s+([^\\s,:]+)(?:\\s*,\\s*([^\\s,:]+))?\\s*:\\s*(.+)$")
)

func parseSequence(src string) (*sequenceDiagram, error) {
	d := &sequenceDiagram{ids: map[string]int{}}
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
			d.events = append(d.events, event{a, z, text, m[2], m[3]})
		default:
			return nil, fmt.Errorf("line %d: unsupported sequence statement", i+1)
		}
		if len(d.labels) > 24 || len(d.events) > 256 {
			return nil, fmt.Errorf("too many participants or messages")
		}
	}
	if len(d.labels) == 0 {
		return nil, fmt.Errorf("empty sequence")
	}
	return d, nil
}

func renderSequence(ctx *gmd.RenderContext, src string) (*gmd.Block, error) {
	d, err := parseSequence(src)
	if err != nil {
		return nil, err
	}
	return d.draw(ctx)
}
