package binder_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// JsonOpt re-reads the body to see which keys were sent. ShouldBindJson
// consumes it first, so every field reads as absent and the update saves
// nothing with a 200.
func TestJsonOptHandlersBufferTheBody(t *testing.T) {
	root := filepath.Join("..", "..", "src", "handler")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(src)
		if strings.Contains(text, "binder.JsonOpt(") && strings.Contains(text, "binder.ShouldBindJson(") {
			t.Errorf("%s: uses JsonOpt after ShouldBindJson; bind with ShouldBindBufferedJson", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
