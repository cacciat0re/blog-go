package view

import (
	"bytes"
	"testing"
)

// Verifies every page template set renders a complete document shell.
// init already guarantees parsing succeeds at package load; this guarantees
// execution does not fail either.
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
