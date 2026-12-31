package example_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/echarts"
)

func TestEChartsGallery(t *testing.T) {
	src, err := os.ReadFile("echarts.md")
	if err != nil {
		t.Fatal(err)
	}
	// Keep the fixture usable with the bundled Latin-only font.
	src = bytes.Map(func(r rune) rune {
		if r > 127 {
			return 'X'
		}
		return r
	}, src)
	for _, width := range []int{420, 1000} {
		r, err := gmd.New(gmd.Options{Width: width, Strict: true, Extensions: []gmd.Extension{echarts.New()}})
		if err != nil {
			t.Fatal(err)
		}
		d, err := r.Layout(src)
		if err != nil {
			t.Fatal(err)
		}
		checkPNG(t, d, 0)
		var svg bytes.Buffer
		if err = d.WriteSVG(&svg); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"131.16 MiB", "263.36 MiB", "48%", "76%", "Jan", "Thu", "#5470c6"} {
			if !strings.Contains(svg.String(), want) {
				t.Errorf("width %d missing %q", width, want)
			}
		}
		if strings.Contains(svg.String(), "<image") {
			t.Error("expected vector output")
		}
	}
}

func TestEChartsOptions(t *testing.T) {
	r, err := gmd.New(gmd.Options{Width: 760, Strict: true, Extensions: []gmd.Extension{echarts.New()}})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		"option = {}", `{}`, `{"series":{"type":"map","data":[1]}}`,
		`{"series":{"type":"bar","xAxisIndex":-1,"data":[1]}}`,
		`{"series":{"type":"line","data":[[1]]}}`,
		`{"series":{"type":"pie","radius":["80%","20%"],"data":[2]}}`,
		`{"series":{"type":"pie","data":[-1,5]}}`,
		`{"series":{"type":"gauge","data":[2],"foo":true}}`,
		`{"xAxis":{"data":["X"]},"yAxis":{"min":5,"max":1},"series":{"type":"bar","data":[1]}}`,
		`{"series":{"type":"heatmap","data":[[0,0,3]]}}`,
		`{"series":{"type":"radar","data":[[1,2]]}}`,
	} {
		if _, err := r.Layout([]byte("~~~echarts\n" + bad + "\n~~~")); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	d, err := r.Layout([]byte(`~~~echarts
 {"xAxis":{"data":["A","B","C"]},"series":[
 {"name":"first","type":"bar","stack":"a","data":[-4,2,null]},
 {"name":"second","type":"bar","stack":"a","data":[-6,3,{"value":8,"itemStyle":{"color":"#123abc"}}],"label":{"show":true,"formatter":"{a}/{b}/{c}"}}
 ]}
 ~~~`))
	if err != nil {
		t.Fatal(err)
	}
	var svg bytes.Buffer
	if err = d.WriteSVG(&svg); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"second/A/-6", "second/B/3", "#123abc", "-10"} {
		if !strings.Contains(svg.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
}
