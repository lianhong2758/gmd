package draw

import (
	"strconv"
	"strings"
)

var named = map[string]string{"red": "#ff0000", "green": "#008000", "blue": "#0000ff", "white": "#ffffff", "black": "#000000", "gray": "#808080", "grey": "#808080", "orange": "#ffa500", "yellow": "#ffff00", "purple": "#800080", "pink": "#ffc0cb", "lightblue": "#add8e6", "lightgreen": "#90ee90"}

func CSSColor(s string) string {
	s = strings.ToLower(s)
	if !strings.HasPrefix(s, "#") {
		return named[s]
	}
	if len(s) == 4 {
		s = "#" + strings.Repeat(s[1:2], 2) + strings.Repeat(s[2:3], 2) + strings.Repeat(s[3:4], 2)
	}
	if len(s) != 7 {
		return ""
	}
	if _, err := strconv.ParseUint(s[1:], 16, 24); err != nil {
		return ""
	}
	return s
}

var pieColors = []string{"#2563b8", "#087e76", "#a45a16", "#7754b3", "#be435c", "#426380", "#537d2b", "#9d476e"}
var xyColors = []string{"", "#e67e36", "#269981", "#9666ce", "#c95273", "#659c37", "#b38b2d", "#458fbf"}

func PieColor(i int) string { return pieColors[i%len(pieColors)] }

func XYColor(i int, accent string) string {
	col := xyColors[i%len(xyColors)]
	if col == "" {
		return accent
	}
	return col
}
