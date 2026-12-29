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
	switch fields[0] {
	case "flowchart", "graph":
		return parseFlow(lines, warn)
	case "xychart", "xychart-beta":
		return parseXY(lines)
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
