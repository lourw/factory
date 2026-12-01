package factory

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// exitingCalls lists calls in file that can exit the process: die, check, os.Exit,
// or any function or method declared in cmd_must.go.
func exitingCalls(t *testing.T, file string) []string {
	t.Helper()
	fset := token.NewFileSet()
	mf, err := parser.ParseFile(fset, "cmd_must.go", nil, 0)
	if err != nil {
		t.Fatalf("parse cmd_must.go: %v", err)
	}
	names := map[string]bool{}
	for _, d := range mf.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			names[fd.Name.Name] = true
		}
	}
	tf, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	var hits []string
	ast.Inspect(tf, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		line := fset.Position(ce.Pos()).Line
		switch fn := ce.Fun.(type) {
		case *ast.Ident:
			if fn.Name == "die" || fn.Name == "check" || names[fn.Name] {
				hits = append(hits, fmt.Sprintf("%s:%d %s", file, line, fn.Name))
			}
		case *ast.SelectorExpr:
			sel := fn.Sel.Name
			if sel == "Exit" {
				if id, ok := fn.X.(*ast.Ident); ok && id.Name == "os" {
					hits = append(hits, fmt.Sprintf("%s:%d os.Exit", file, line))
				}
			} else if names[sel] {
				hits = append(hits, fmt.Sprintf("%s:%d %s", file, line, sel))
			}
		}
		return true
	})
	return hits
}

func TestOnlyCommandsExit(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob *.go: %v", err)
	}
	var hits []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || strings.HasPrefix(file, "cmd_") || file == "main.go" {
			continue
		}
		hits = append(hits, exitingCalls(t, file)...)
	}
	if len(hits) > 0 {
		t.Errorf("only command files and main.go may exit the process, found:\n%s", strings.Join(hits, "\n"))
	}
}
