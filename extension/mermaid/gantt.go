package mermaid

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type task struct {
	source                                      sourceLine
	name, group, id, startSpec, endSpec, status string
	milestone                                   bool
	start, end                                  time.Time
	visiting                                    bool
}
type chart struct {
	title, axis  string
	tasks        []*task
	ids          map[string]*task
	first, last  time.Time
	skipWeekends bool
}

func parseGantt(lines []sourceLine) (*chart, error) {
	c := &chart{ids: map[string]*task{}, axis: "01-02"}
	header := false
	group := ""
	for _, ln := range lines {
		s := ln.text

		if !header {
			if s != "gantt" {
				return nil, ln.errorf("expected gantt")
			}
			header = true
			continue
		}
		if len(s) > 1024 {
			return nil, ln.errorf("line too long")
		}
		fields := strings.Fields(s)
		value := strings.TrimSpace(s[len(fields[0]):])
		switch fields[0] {
		case "title":
			c.title = value
		case "dateFormat":
			if value != "YYYY-MM-DD" {
				return nil, ln.errorf("only YYYY-MM-DD dates are supported")
			}
		case "excludes":
			if value != "weekends" {
				return nil, ln.errorf("unsupported excludes %q", value)
			}
			c.skipWeekends = true
		case "axisFormat":
			switch value {
			case "%m-%d":
				c.axis = "01-02"
			case "%Y-%m-%d":
				c.axis = time.DateOnly
			case "%m/%d":
				c.axis = "01/02"
			case "%d":
				c.axis = "02"
			default:
				return nil, ln.errorf("unsupported axisFormat %q", value)
			}
		case "section":
			group = value
		default:
			name, spec, ok := strings.Cut(s, ":")
			if !ok || strings.TrimSpace(name) == "" {
				return nil, ln.errorf("expected task")
			}
			t := &task{source: ln, name: strings.TrimSpace(name), group: group}
			var parts []string
			for _, p := range strings.Split(spec, ",") {
				p = strings.TrimSpace(p)
				switch p {
				case "active", "done", "crit":
					t.status = p
				case "milestone":
					t.milestone = true
				default:
					parts = append(parts, p)
				}
			}
			if len(parts) == 3 {
				t.id = parts[0]
				if len(strings.Fields(t.id)) != 1 || c.ids[t.id] != nil {
					return nil, ln.errorf("invalid or duplicate task ID %q", t.id)
				}
				c.ids[t.id] = t
				parts = parts[1:]
			}
			if len(parts) != 2 {
				return nil, ln.errorf("expected start and end or duration")
			}
			t.startSpec, t.endSpec = parts[0], parts[1]
			c.tasks = append(c.tasks, t)
			if len(c.tasks) > 256 {
				return nil, ln.errorf("too many tasks")
			}
		}
	}
	if len(c.tasks) == 0 {
		return nil, lines[0].errorf("empty gantt chart")
	}
	for _, t := range c.tasks {
		if err := c.resolve(t); err != nil {
			return nil, t.source.errorf("%s: %w", t.name, err)
		}
		if c.first.IsZero() || t.start.Before(c.first) {
			c.first = t.start
		}
		if t.end.After(c.last) {
			c.last = t.end
		}
	}
	if c.first.Equal(c.last) {
		c.last = c.first.AddDate(0, 0, 1)
	}
	if c.last.Sub(c.first) > 36525*24*time.Hour {
		return nil, lines[0].errorf("date range exceeds 100 years")
	}
	return c, nil
}

// Finish dependencies first, including references to later declarations.
// 优先求解依赖，允许引用后面声明的任务。
func (c *chart) resolve(t *task) error {
	if t.visiting {
		return fmt.Errorf("cyclic dependency")
	}
	if !t.end.IsZero() {
		return nil
	}
	t.visiting = true
	var err error
	if ids, ok := strings.CutPrefix(t.startSpec, "after "); ok {
		for _, id := range strings.Fields(ids) {
			dep := c.ids[id]
			if dep == nil {
				return fmt.Errorf("unknown dependency %q", id)
			}
			if err := c.resolve(dep); err != nil {
				return err
			}
			if dep.end.After(t.start) {
				t.start = dep.end
			}
		}
	} else {
		t.start, err = time.Parse(time.DateOnly, t.startSpec)
	}
	if err != nil || t.start.IsZero() {
		return fmt.Errorf("invalid start %q", t.startSpec)
	}
	s := t.endSpec
	if strings.HasSuffix(s, "d") || strings.HasSuffix(s, "w") {
		n, err := strconv.Atoi(s[:len(s)-1])
		if err != nil || n < 0 || n > 36525 {
			return fmt.Errorf("invalid duration %q", s)
		}
		if strings.HasSuffix(s, "w") {
			n *= 7
		}
		if c.skipWeekends {
			switch t.start.Weekday() {
			case time.Saturday:
				t.start = t.start.AddDate(0, 0, 2)
			case time.Sunday:
				t.start = t.start.AddDate(0, 0, 1)
			}
			// Count full working weeks, including a weekend crossed by the last day.
			n += 2 * ((int(t.start.Weekday()) - 1 + n) / 5)
		}
		t.end = t.start.AddDate(0, 0, n)
	} else {
		t.end, err = time.Parse(time.DateOnly, s)
	}
	if err != nil || t.end.Before(t.start) || (!t.milestone && t.end.Equal(t.start)) {
		return fmt.Errorf("expected positive task duration or non-negative milestone duration")
	}
	t.visiting = false
	return nil
}
