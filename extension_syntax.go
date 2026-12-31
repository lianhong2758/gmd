package gmd

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Delimiter starts with ASCII punctuation. Accept can reject a closing
// candidate using the untrimmed body and the rest of that line.
// 分隔符以 ASCII 标点开头，Accept 可根据原文与行内剩余内容拒绝候选结束符。
type Delimiter struct {
	Open, Close string
	// OwnLine reserves a display pair for lines without surrounding prose.
	OwnLine bool
	Accept  func(body, after string) bool
	// Inline guards borrow read-only slices. A false result abandons this opener.
	// 行内检查只在调用期间借用只读切片，返回 false 时放弃本次起始符。
	CanOpen  func(after []byte) bool
	CanClose func(body, after []byte) bool
}

// InlineExtension returns a baseline-aligned box for a single-line span.
// 行内扩展返回按基线对齐的单行内容。
type InlineExtension interface {
	Extension
	Delimiters() []Delimiter
	RenderInline(*RenderContext, string) (*InlineBox, error)
}

// BlockExtension renders delimited, possibly multiline content on its own line.
// 独立块扩展将分隔符中的内容单独居中排版，允许跨行。
type BlockExtension interface {
	Extension
	BlockDelimiters() []Delimiter
	RenderBlock(*RenderContext, string) (*Block, error)
}

type renderFunc func(*RenderContext, string) (*Block, error)

const maxSyntaxBytes = 64 << 10

type syntaxRule struct {
	Delimiter
	display bool
	render  renderFunc
}

type extensionRegistry struct {
	containers map[string]ContainerExtension
	fences     map[string]FenceExtension
	rules      map[byte][]syntaxRule
	triggers   []byte
}

func registerExtensions(list []Extension) (extensionRegistry, error) {
	var reg extensionRegistry

	add := func(ds []Delimiter, display bool, render renderFunc) error {
		if len(ds) == 0 {
			return fmt.Errorf("gmd: no delimiters")
		}
		if reg.rules == nil {
			reg.rules = make(map[byte][]syntaxRule)
		}
		for _, d := range ds {
			if d.Open == "" || d.Close == "" || !util.IsPunct(d.Open[0]) || strings.ContainsAny(d.Open+d.Close, "\r\n") {
				return fmt.Errorf("gmd: invalid delimiter %q", d.Open)
			}
			key := d.Open[0]
			rules := reg.rules[key]
			for _, rule := range rules {
				if rule.Open == d.Open {
					return fmt.Errorf("gmd: duplicate delimiter %q", d.Open)
				}
			}
			if len(rules) == 0 {
				reg.triggers = append(reg.triggers, key)
			}
			reg.rules[key] = append(rules, syntaxRule{d, display, render})
		}
		return nil
	}
	for _, ext := range list {
		v := reflect.ValueOf(ext)
		if ext == nil || v.Kind() == reflect.Pointer && v.IsNil() {
			return reg, fmt.Errorf("gmd: nil extension")
		}
		if strings.TrimSpace(ext.Name()) == "" {
			return reg, fmt.Errorf("gmd: empty extension name")
		}
		f, fok := ext.(FenceExtension)
		in, iok := ext.(InlineExtension)
		block, bok := ext.(BlockExtension)
		container, cok := ext.(ContainerExtension)
		if cok {
			if err := reg.addContainers(container); err != nil {
				return reg, err
			}
		}
		if !fok && !iok && !bok && !cok {
			return reg, fmt.Errorf("gmd: unsupported extension %T", ext)
		}
		if fok {
			if err := reg.addFences(f); err != nil {
				return reg, fmt.Errorf("%s: %w", ext.Name(), err)
			}
		}
		if iok {
			if err := add(in.Delimiters(), false, in.RenderInline); err != nil {
				return reg, err
			}
		}
		if bok {
			if err := add(block.BlockDelimiters(), true, block.RenderBlock); err != nil {
				return reg, err
			}
		}
	}
	for _, rules := range reg.rules {
		sort.Slice(rules, func(i, j int) bool { return len(rules[i].Open) > len(rules[j].Open) })
	}
	return reg, nil
}

type extensionNode struct {
	ast.BaseInline
	rule     syntaxRule
	src      string
	measured *renderedBlock
}

var kindExtension = ast.NewNodeKind("Extension")

func (*extensionNode) Kind() ast.NodeKind { return kindExtension }
func (n *extensionNode) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"source": n.src}, nil)
}

func (reg extensionRegistry) Trigger() []byte { return reg.triggers }
func (reg extensionRegistry) Parse(_ ast.Node, r text.Reader, _ parser.Context) ast.Node {
	line, _ := r.PeekLine()
	if len(line) == 0 {
		return nil
	}
	for _, rule := range reg.rules[line[0]] {
		if !bytes.HasPrefix(line, []byte(rule.Open)) {
			continue
		}
		if rule.OwnLine && r.LineOffset() != 0 {
			continue
		}
		if !rule.display && rule.CanOpen != nil && !rule.CanOpen(line[len(rule.Open):]) {
			return nil
		}
		ln, pos := r.Position()
		r.Advance(len(rule.Open))
		var body strings.Builder
	lines:
		for {
			line, _ = r.PeekLine()
			if len(line) == 0 {
				break
			}
			remaining := maxSyntaxBytes - body.Len()
			for i := 0; i < len(line) && i <= remaining; i++ {
				if bytes.HasPrefix(line[i:], []byte(rule.Close)) {
					end := i + len(rule.Close)
					if rule.OwnLine && len(bytes.TrimSpace(line[end:])) > 0 {
						break lines
					}
					if !rule.display && rule.CanClose != nil && !rule.CanClose(line[:i], line[end:]) {
						break lines
					}
					candidate := body.String() + string(line[:i])
					if rule.Accept == nil || rule.Accept(candidate, string(line[end:])) {
						r.Advance(end)
						return &extensionNode{rule: rule, src: candidate}
					}
				}
				if line[i] == '\\' {
					i++
				}
			}
			if !rule.display || len(line) > remaining {
				break
			}
			body.Write(line)
			r.AdvanceLine()
		}
		r.SetPosition(ln, pos)
		return nil
	}
	return nil
}

// Keep the unscaled result for the table's second pass.
// 缓存未缩放的结果，表格正式排版时根据最终列宽缩放。
func (p *flow) extension(n *extensionNode, s style) {
	if n.measured == nil {
		c := &RenderContext{Width: p.result.w, FontSize: s.size, Theme: p.theme, l: p.layout}
		result, err := n.rule.render(c, n.src)
		raw, err := c.unpack(result, err)
		if err != nil {
			p.issue(fmt.Errorf("gmd: %s: %w", n.rule.Open, err))
		}
		n.measured = &raw
	}
	if n.measured.content.w == 0 {
		if p.err == nil {
			p.codeSpan(strings.ReplaceAll(n.src, "\n", " "), s)
		}
		return
	}
	b := n.measured.fit(p.result.w)
	if n.rule.display {
		p.display(b)
	} else {
		p.put(b)
	}
}
