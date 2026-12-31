package mermaid

import (
	"fmt"
	"strings"
)

func parseDiagram(src string, warn func(error)) (diagramRoot, error) {
	if len(src) > 65536 {
		return nil, fmt.Errorf("diagram exceeds 64 KiB")
	}
	lines, err := scanSource(src)
	if err != nil {
		return nil, err
	}
	header, _, _ := strings.Cut(lines[0].text, ";")
	fields := strings.Fields(header)
	if len(fields) == 0 {
		return nil, lines[0].errorf("missing Mermaid declaration")
	}
	title := ""
	if lines[0].number > 1 {
		for _, line := range strings.SplitN(src, "\n", lines[0].number)[:lines[0].number-1] {
			if strings.HasPrefix(line, "title:") {
				title = chartLabel(line[6:])
			}
		}
	}
	switch fields[0] {
	case "gitGraph", "gitGraph:":
		return parseHistory(lines, title)
	case "sankey", "sankey-beta":
		return parseSankey(lines, title)
	case "timeline", "journey", "kanban", "packet", "packet-beta", "treemap", "treemap-beta", "radar", "radar-beta", "quadrantChart":
		if len(fields) != 1 || header != lines[0].text {
			return nil, lines[0].errorf("unexpected declaration suffix")
		}
		switch fields[0] {
		case "timeline", "journey", "kanban":
			return parseCards(lines, title)
		case "radar", "radar-beta", "quadrantChart":
			return parsePlot(lines, title)
		default:
			return parseTiles(lines, title)
		}
	case "flowchart", "graph":
		return parseFlow(lines, warn)
	case "xychart", "xychart-beta":
		q, err := parseXY(lines)
		if err != nil {
			return nil, err
		}
		if q.title == "" {
			q.title = title
		}
		q.configure(src, lines[0].number, warn)
		return q, nil
	case "erDiagram":
		return parseER(lines)
	case "mindmap":
		return parseMindmap(lines)
	case "classDiagram", "stateDiagram", "stateDiagram-v2":
		return parseUML(lines)
	case "sequenceDiagram":
		return parseSequence(lines)
	case "pie":
		return parsePie(lines)
	case "gantt":
		return parseGantt(lines)
	default:
		return nil, lines[0].errorf("unsupported Mermaid diagram %q", fields[0])
	}
}
