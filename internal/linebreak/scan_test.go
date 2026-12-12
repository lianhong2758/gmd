package linebreak

import (
	"slices"
	"testing"
)

func TestNext(t *testing.T) {
	for _, tc := range []struct {
		input string
		split bool
		want  []string
	}{
		{"Go_19.中e\u0301文\t\n!", false, []string{"Go_19", ".", "中", "e\u0301", "文", "\t", "\n", "!"}},
		{"字段。正文！”", false, []string{"字", "段。", "正", "文！”"}},
		{"字。", true, []string{"字", "。"}},
		{"AZ\u0301a", true, []string{"A", "Z\u0301", "a"}},
		{"\xffX\u0301\u0302", false, []string{"\xff", "X\u0301\u0302"}},
	} {
		var got []string
		for s := tc.input; s != ""; {
			part, tail := Next(s, tc.split)
			if len(part) == 0 || part+tail != s {
				t.Fatalf("no progress on %q", s)
			}
			got = append(got, part)
			s = tail
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
	if part, rest := Next("", false); part != "" || rest != "" {
		t.Fatal(part, rest)
	}
}
