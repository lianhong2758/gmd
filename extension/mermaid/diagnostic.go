package mermaid

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lianhong2758/gmd"
)

// SyntaxError identifies a Mermaid statement. Line and Column are one-based
// within the fence, with columns counted in Unicode code points.
type SyntaxError struct {
	Line, Column int
	Err          error
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("line %d, column %d: %v", e.Line, e.Column, e.Err)
}

func (e *SyntaxError) Unwrap() error { return e.Err }

func (l sourceLine) errorf(format string, args ...any) error {
	return &SyntaxError{l.number, l.column, fmt.Errorf(format, args...)}
}

func diagnostic(ctx *gmd.RenderContext, src string, err error) error {
	var pos *SyntaxError
	if !errors.As(err, &pos) {
		return err
	}
	// Warnings may be reused by a parsed Diagram. Keep the exported error
	// supplied to each caller independent of the stored diagnostic.
	copyPos := *pos
	err = &copyPos
	n := 0
	for line := range strings.Lines(src) {
		n++
		if n == pos.Line {
			return fmt.Errorf("at Markdown line %d (%.120s): %w", ctx.SourceLine(n), strings.TrimSpace(line), err)
		}
	}
	return err
}
