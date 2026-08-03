package main

// 【为便于运行补充】官网代码假定 go-assets-builder 已生成 Assets。
// 这里仅提供同形状的最小教学桩；真实项目应运行生成器，或优先使用 go:embed。
import "strings"

type assetFile struct {
	*strings.Reader
	directory bool
}

func (f *assetFile) IsDir() bool { return f.directory }

var Assets = struct {
	Files map[string]*assetFile
}{
	Files: map[string]*assetFile{
		"/html/index.tmpl": {
			Reader: strings.NewReader(`{{ define "/html/index.tmpl" }}<html><h1>Third-party assets template</h1></html>{{ end }}`),
		},
	},
}
