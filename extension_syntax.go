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
	Accept      func(body, after string) bool
}

// InlineExtension returns a baseline-aligned box for a single-line span.
// 行内扩展返回按基线对齐的单行内容。
type InlineExtension interface {
	Delimiters() []Delimiter
	RenderInline(*RenderContext, string) (*InlineBox, error)
}

// BlockExtension renders delimited, possibly multiline content on its own line.
// 独立块扩展将分隔符中的内容单独居中排版，允许跨行。
type BlockExtension interface {
	BlockDelimiters() []Delimiter
	RenderBlock(*RenderContext, string) (*Block, error)
}

type renderFunc func(*RenderContext, string) (*Block, error)
type syntaxRule struct {
	Delimiter
	display bool
	render  renderFunc
}

type extensionRegistry struct {
	fences   map[string]FenceExtension
	rules    map[byte][]syntaxRule
	triggers []byte
}

func registerExtensions(list []Extension) (extensionRegistry, error) {
	var reg extensionRegistry
	var fences []FenceExtension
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
		if ext == nil || reflect.ValueOf(ext).Kind() == reflect.Pointer && reflect.ValueOf(ext).IsNil() {
			return reg, fmt.Errorf("gmd: nil extension")
		}
		f, fok := ext.(FenceExtension)
		in, iok := ext.(InlineExtension)
		block, bok := ext.(BlockExtension)
		if !fok && !iok && !bok {
			return reg, fmt.Errorf("gmd: unsupported extension %T", ext)
		}
		if fok {
			fences = append(fences, f)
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
	var err error
	reg.fences, err = registerFences(fences)
	return reg, err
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
		ln, pos := r.Position()
		r.Advance(len(rule.Open))
		var body strings.Builder
		for body.Len() < 65536 {
			line, _ = r.PeekLine()
			if len(line) == 0 {
				break
			}
			for i := 0; i < len(line); i++ {
				if bytes.HasPrefix(line[i:], []byte(rule.Close)) {
					candidate := body.String() + string(line[:i])
					if rule.Accept == nil || rule.Accept(candidate, string(line[i+len(rule.Close):])) {
						r.Advance(i + len(rule.Close))
						return &extensionNode{rule: rule, src: candidate}
					}
				}
				if line[i] == '\\' {
					i++
				}
			}
			if !rule.display {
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
