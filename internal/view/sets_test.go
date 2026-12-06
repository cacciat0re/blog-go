package view

import (
	"bytes"
	"testing"
)

// 验证每套页面模板都能完整渲染出文档外壳。
// init 在包加载时已保证模板解析成功，这里保证执行也不出错。
func TestSetsRender(t *testing.T) {
	for name := range pageFiles {
		var buf bytes.Buffer
		if err := Execute(&buf, name, nil); err != nil {
			t.Fatalf("render %q: %v", name, err)
		}
		for _, want := range []string{"<!DOCTYPE html>", "BLOG.ARORMS.CN", "SHENG ZIHAN"} {
			if !bytes.Contains(buf.Bytes(), []byte(want)) {
				t.Errorf("render %q: missing %q in output", name, want)
			}
		}
	}
}
