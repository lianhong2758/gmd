// Package linebreak scans possible wrap points without building a token slice.
//
// linebreak 包逐段扫描可换行位置，无需预先构建片段切片。
package linebreak

import (
	"unicode"
	"unicode/utf8"
)

func word(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

// Keep common CJK closing punctuation off the start of a wrapped line.
//
// 尽量避免常见的中日韩句末标点和右括号出现在行首。
func closing(r rune) bool {
	switch r {
	case '。', '，', '、', '；', '：', '！', '？', '）', '】', '》', '」', '』', '”', '’':
		return true
	}
	return false
}

// Next keeps ASCII identifiers together unless split is set (overlong word).
// Combining marks stay with their base even in split mode.
//
// 默认保持 ASCII 标识符完整。只有超长单词需要启用 split，拆分时组合标记仍跟随基础字符。
func Next(s string, split bool) (piece, rest string) {
	if s == "" {
		return "", ""
	}
	_, n := utf8.DecodeRuneInString(s)
	if !split && word(s[0]) {
		for n < len(s) && word(s[n]) {
			n++
		}
	}
	if s[0] != '\n' && s[0] != '\t' {
		for n < len(s) && s[n] >= utf8.RuneSelf {
			r, k := utf8.DecodeRuneInString(s[n:])
			if !unicode.IsMark(r) && (split || s[0] == ' ' || !closing(r)) {
				break
			}
			n += k
		}
	}
	return s[:n], s[n:]
}
