package contract_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The P3 repair is a reference patch against the R11 candidate. Compile the
// initializer against the evolved struct so an unkeyed two-field literal fails.
func TestR11P3FileInfoEvolutionCompiles(t *testing.T) {
	patch, err := os.ReadFile(filepath.Join(repoRoot(t), "tests/benchmark/m5/public/p3/r11_fileinfo_repair.patch"))
	if err != nil {
		t.Fatal(err)
	}
	line := "+\tstructural, rewritten, err := ix.applyFile(ctx, tx, id, fileInfo{mtime: info.ModTime().UnixNano(), size: info.Size()}, old, &st)"
	if !strings.Contains(string(patch), line) {
		t.Fatal("P3 repair lost named fileInfo fields")
	}
	source := `package p3
 type fileInfo struct { mtime,size int64; hash string }
 var _ = fileInfo{mtime: 1, size: 2}
 `
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "p3.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = (&types.Config{}).Check("p3", files, []*ast.File{file}, nil); err != nil {
		t.Fatal(err)
	}
}
