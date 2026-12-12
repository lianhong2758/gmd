package theme

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Load accepts a built-in name or a JSON file overlaying a Base preset.
//
// 按名称加载内置主题，或读取 JSON 文件并在 Base 预设上应用自定义配置。
func Load(name string) (Theme, error) {
	if !strings.HasSuffix(strings.ToLower(name), ".json") {
		return Preset(name)
	}
	b, e := os.ReadFile(name)
	if e != nil {
		return Theme{}, e
	}
	return Parse(b)
}

// Parse applies Base, flat fields and finally section overrides, independent
// of JSON key order. Unknown keys are rejected at both levels.
//
// 按基础主题、扁平字段、分组字段的顺序合并配置，与 JSON 键的顺序无关。
// 顶层或分组中出现未知字段都会返回错误。
func Parse(b []byte) (Theme, error) {
	b = bytes.TrimSpace(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}))
	var header struct{ Base string }
	if len(b) == 0 || b[0] != '{' {
		return Theme{}, fmt.Errorf("theme must be a JSON object")
	}
	if err := json.Unmarshal(b, &header); err != nil {
		return Theme{}, err
	}
	t, err := Preset(header.Base)
	if err != nil {
		return Theme{}, err
	}
	dst := struct {
		Base string
		*Theme
		Page, Typography, Quote, Code, Table json.RawMessage
	}{Theme: &t}
	if err := decode(b, &dst); err != nil {
		return Theme{}, err
	}
	groups := t.Sections()
	for _, g := range []struct {
		name   string
		data   json.RawMessage
		target any
	}{
		{"Page", dst.Page, &groups.Page},
		{"Typography", dst.Typography, &groups.Typography},
		{"Quote", dst.Quote, &groups.Quote},
		{"Code", dst.Code, &groups.Code},
		{"Table", dst.Table, &groups.Table},
	} {
		if g.data == nil {
			continue
		}
		if g.data[0] != '{' {
			return Theme{}, fmt.Errorf("%s must be a JSON object", g.name)
		}
		if err := decode(g.data, g.target); err != nil {
			return Theme{}, fmt.Errorf("%s: %w", g.name, err)
		}
	}
	t = groups.Theme()
	return t, t.Validate()
}

func decode(data []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(dst)
}
