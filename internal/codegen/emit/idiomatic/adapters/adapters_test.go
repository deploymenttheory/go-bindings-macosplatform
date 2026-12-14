package adapters

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every checked-in adapter must be generated from the corresponding template.
func TestGeneratedAdapters(t *testing.T) {
	for _, tree := range []string{"frameworks", "libraries"} {
		entries, err := files.ReadDir(tree)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			packageName := strings.TrimSuffix(entry.Name(), ".go.txt")
			t.Run(tree+"/"+packageName, func(t *testing.T) {
				src, err := Source(tree, packageName)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := parser.ParseFile(token.NewFileSet(), entry.Name(), src, parser.AllErrors); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join("..", "..", "..", "..", "..", "bindings", tree, packageName, packageName+"_adapters_generated.go")
				actual, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(src, actual) {
					t.Fatalf("regenerate %s with generate idiomatic", path)
				}
			})
		}
	}
	if src, err := Source("frameworks", "nonexistent"); err != nil || src != nil {
		t.Fatalf("unknown package: got %d bytes and error %v", len(src), err)
	}
}
