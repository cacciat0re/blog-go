// Package view 持有站点的模板和静态资源。
//
// 它只做两件事，没有渲染抽象：启动时把每个页面解析成一套独立的原始
// html/template 模板集；把嵌入的静态资源按模板里引用的地址发布出去。
// 页面文件本身就是完整文档（自己的 <head> 元信息自己写），partials 是
// 唯一共享物，所以每个页面需要独立的一套模板。
package view

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
)

// 页面名。handler 只用这个名字，不需要知道背后的文件。
const (
	HomeView          = "home"
	ArticleListView   = "article-list"
	ArticleDetailView = "article-detail"
	GalleryView       = "gallery"
	AboutView         = "about"
	ErrorView         = "error"
)

// pageFiles 把页面名映射到页面文件。加新页面 = 这里登记一行。
var pageFiles = map[string]string{
	HomeView:          "home.html",
	ArticleListView:   "article-list.html",
	ArticleDetailView: "article-detail.html",
	GalleryView:       "gallery.html",
	AboutView:         "about.html",
	ErrorView:         "error.html",
}

//go:embed templates
var tmplFS embed.FS

// sets 每个页面一套独立模板（partials + 该页面文件）。
// 不能把多个页面塞进同一套——它们各自的文档根会互相冲突。
var sets = map[string]*template.Template{}

func init() {
	for name, page := range pageFiles {
		sets[name] = template.Must(template.ParseFS(tmplFS,
			"templates/partials/*.html",
			"templates/"+page,
		))
	}
}

// Execute 把一个页面渲染到 w。data 就是页面模板直接使用的数据，没有包装。
// 如果 w 是 http.ResponseWriter（正常情况都是），顺手把 Content-Type 定死，
// 不依赖浏览器的嗅探。
func Execute(w io.Writer, name string, data any) error {
	if rw, ok := w.(http.ResponseWriter); ok {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	t, ok := sets[name]
	if !ok {
		return fmt.Errorf("view: unknown page %q", name)
	}
	return t.ExecuteTemplate(w, pageFiles[name], data)
}
