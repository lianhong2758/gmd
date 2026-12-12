package theme

import (
	"encoding/json"
	"testing"
)

func TestSections(t *testing.T) {
	if len(builtinThemeConfigs) != 3 {
		t.Fatal("unexpected preset count")
	}
	for _, name := range Names() {
		base, err := Preset(name)
		if err != nil {
			t.Fatal(err)
		}
		sections := base.Sections()
		if sections.Theme() != base {
			t.Fatal("conversion changed preset", name)
		}
		sections.Code.Text = "#123abc"
		if sections.Theme().CodeText == base.CodeText {
			t.Fatal("not a copy")
		}
		for _, v := range []any{base, base.Sections()} {
			data, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Parse(data)
			if err != nil || got != base {
				t.Fatal("round trip", name, err)
			}
		}
	}
}

func TestGroupedJSON(t *testing.T) {
	got, err := Parse([]byte(`{"base":"github","Page":{"Padding":0},"Padding":15,"Table":{"Border":"#123456"},"Code":{"Highlight":"none"},"Typography":{"BaseFontSize":16},"Quote":{"BarWidth":0}}`))
	want, _ := Preset(GitHub)
	want.Padding = 0
	want.TableBorder = "#123456"
	want.Highlight = "none"
	want.BaseFontSize = 16
	want.QuoteBarWidth = 0
	if err != nil || got != want {
		t.Fatal(got, err)
	}
	for _, bad := range []string{`{"Page":null}`, `{"Code":{"Typo":"#111111"}}`, `{"Quote":{"Fill":"bad"}}`, `{"Table":{"CellPadding":-1}}`, `{"Typography":{"HeadingScale":[1]}}`, `{"Code":{"Highlight":"not-a-style"}}`} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Error("accepted", bad)
		}
	}
}
