package echarts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type components[T any] []T

func decode(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func (c *components[T]) UnmarshalJSON(b []byte) error {
	if b[0] == '[' {
		return decode(b, (*[]T)(c))
	}
	var v T
	if err := decode(b, &v); err != nil {
		return err
	}
	*c = []T{v}
	return nil
}

type length struct {
	n            float64
	percent, set bool
}

func (l *length) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	l.percent = strings.HasSuffix(s, "%")
	n, e := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	if e != nil || !(n >= -10000 && n <= 10000) {
		return fmt.Errorf("invalid length %q", s)
	}
	*l = length{n, l.percent, true}
	return nil
}

func (l length) of(total, def float64) float64 {
	if !l.set {
		return def
	}
	if l.percent {
		return total * l.n / 100
	}
	return l.n
}

type style struct {
	Color                         string
	FontSize, Width, BorderRadius float64
	Opacity                       *float64
}

type label struct {
	Show                       *bool
	Position, Formatter, Color string
	FontSize                   float64
}

type toggle struct {
	Show      *bool
	LineStyle style
}

type axis struct {
	Type, Name, Position          string
	GridIndex                     int
	Data                          []any
	Min, Max                      *float64
	SplitNumber                   int
	Show, BoundaryGap             *bool
	Inverse                       bool
	AxisLabel                     label
	AxisLine, SplitLine, AxisTick toggle
}

type grid struct {
	Left, Right, Top, Bottom, Width, Height length
	ContainLabel                            bool
}

type heading struct {
	Show                    *bool
	Text, Subtext           string
	Left                    any
	Top                     length
	TextStyle, SubtextStyle style
}

type legend struct {
	Show      *bool
	Data      []string
	Left      any
	Top       length
	TextStyle style
}

type datum struct {
	AreaStyle *style
	Name      string
	Value     any
	ItemStyle style
	Label     label
}

func (v *datum) UnmarshalJSON(b []byte) error {
	type plain datum
	if b[0] == '{' {
		return decode(b, (*plain)(v))
	}
	return json.Unmarshal(b, &v.Value)
}

type series struct {
	Name, Type, Stack, Symbol                     string
	XAxisIndex, YAxisIndex                        int
	Data                                          []datum
	ItemStyle, LineStyle, BackgroundStyle         style
	AreaStyle                                     *style
	Label                                         label
	ShowBackground, ConnectNulls, Smooth          bool
	ShowSymbol, Clockwise                         *bool
	SymbolSize                                    float64
	BarWidth, BarMaxWidth, BarGap, BarCategoryGap length
	Radius                                        components[length]
	Center                                        []length
	StartAngle, EndAngle, Min, Max                *float64
	Detail                                        label
	SplitNumber                                   int
}

type radar struct {
	Indicator []struct {
		Name     string
		Min, Max float64
	}
	Center []length
	Radius length
	Shape  string
}

type visualMap struct {
	Show     *bool
	Type     string
	Min, Max float64
	InRange  struct{ Color []string }
}

type option struct {
	Radar              radar
	VisualMap          *visualMap
	Color              []string
	BackgroundColor    string
	Title              heading
	Legend             *legend
	Grid               components[grid]
	XAxis, YAxis       components[axis]
	Series             components[series]
	Tooltip, Animation json.RawMessage
}

func shown(v *bool, def bool) bool { return v == nil && def || v != nil && *v }

func number(v float64) string { return strconv.FormatFloat(v, 'g', 12, 64) }

func (l label) format(a, b, c, d string) string {
	if l.Formatter == "" {
		return c
	}
	return strings.NewReplacer("{a}", a, "{b}", b, "{c}", c, "{d}", d, "{value}", c).Replace(l.Formatter)
}
