// Package example provides the Markdown sample embedded in the gmd command.
//
// example 包提供编译进 gmd 命令的 Markdown 示例。
package example

import _ "embed"

//go:embed sample.md
var sampleMarkdown string

// Markdown returns the sample used when the CLI receives no input file.
//
// Markdown 返回未指定输入文件时使用的内置示例。
func Markdown() string { return sampleMarkdown }
