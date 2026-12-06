package view

import (
	"embed"
	"io/fs"
	"strings"
)

// 嵌入的静态资源。index.css 是 Tailwind 的编译产物，input.css 是源文件——
// 源文件是构建输入，不该出现在这个 FS 里，所以逐项列出而不是整个目录嵌入。
//
//go:embed assets/css/index.css assets/css/katex
//go:embed assets/img
var assetFiles embed.FS

// Assets 以模板里引用的地址发布静态资源：/assets/index.css、/assets/katex/…、
// /assets/img/…。配合 http.StripPrefix("/assets/") 使用。
//
// 磁盘上按类型分组（Tailwind 源和产物放在一起），URL 空间更扁平、更稳定：
//
//	/assets/index.css   ← assets/css/index.css
//	/assets/katex/…     ← assets/css/katex/…
//	/assets/img/…       ← assets/img/…
func Assets() fs.FS { return assetFS{files: assetFiles} }

// assetFS 把 URL 空间映射回嵌入路径。用映射表而不是目录遍历：一个路径要么
// 对应一个文件要么不存在，未知路径不允许意外解析到树里碰巧存在的别的东西。
type assetFS struct {
	files fs.FS // 根在包目录，路径形如 "assets/css/…"
}

// publish 把 /assets 下的 URL 路径映射为嵌入路径。
func (a assetFS) publish(name string) []string {
	switch {
	case name == "index.css":
		return []string{"assets/css/index.css"}
	case strings.HasPrefix(name, "katex/"):
		return []string{"assets/css/" + name}
	case strings.HasPrefix(name, "img/"):
		return []string{"assets/" + name}
	}
	return nil
}

// Open 实现 fs.FS。不发布目录：/assets 只有文件，请求目录返回 404 而不是列表。
func (a assetFS) Open(name string) (fs.File, error) {
	for _, candidate := range a.publish(name) {
		if f, err := a.files.Open(candidate); err == nil {
			return f, nil
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}
