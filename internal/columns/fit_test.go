package columns

import (
	"math"
	"testing"
)

func TestFit(t *testing.T) {
	d := []Demand{{20, 20}, {140, 300}, {60, 100}}
	for _, width := range []float64{60, 70, 120, 181.2, 260, 380, 620, 2000} {
		ws, pad := Fit(d, width, 20, 10)
		if len(ws) != 3 || pad < 0 || pad > 10 {
			t.Fatalf("width %v: %v, pad %v", width, ws, pad)
		}
		var sum float64
		for _, w := range ws {
			if math.IsNaN(w) || w-2*pad < 20-1e-6 {
				t.Fatalf("unreadable: %v", ws)
			}
			sum += w
		}
		if math.Abs(sum-width) > 1e-6 || ws[1] < ws[2] || ws[2] < ws[0] {
			t.Fatalf("%v: %v", width, ws)
		}
		if width >= 300 && ws[1] < 160 {
			t.Fatalf("broke word when it could fit: %v", ws)
		}
	}
	if ws, _ := Fit(d, 59, 20, 10); ws != nil {
		t.Fatal(ws)
	}
	a, _ := Fit([]Demand{{20, 360}, {20, 20}}, 600, 20, 10)
	b, _ := Fit([]Demand{{20, 1e6}, {20, 20}}, 600, 20, 10)
	if a[0] != b[0] {
		t.Fatal("outlier not capped", a, b)
	}
}
