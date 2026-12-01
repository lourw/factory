package factory

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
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

func TestStoreGoDoesNotExit(t *testing.T) {
	if hits := exitingCalls(t, "store.go"); len(hits) > 0 {
		t.Errorf("store.go must not call exiting functions, found:\n%s", strings.Join(hits, "\n"))
	}
}

func TestLibraryGitFilesDoNotExit(t *testing.T) {
	for _, file := range []string{"git.go", "stale.go", "install.go", "history.go", "history_project.go"} {
		if hits := exitingCalls(t, file); len(hits) > 0 {
			t.Errorf("%s must not call exiting functions, found:\n%s", file, strings.Join(hits, "\n"))
		}
	}
}

func TestRunnerFilesDoNotExit(t *testing.T) {
	for _, file := range []string{"runner.go", "scheduler.go", "agent.go", "jobs.go", "merge.go", "recover.go", "integration.go"} {
		if hits := exitingCalls(t, file); len(hits) > 0 {
			t.Errorf("%s must not call exiting functions, found:\n%s", file, strings.Join(hits, "\n"))
		}
	}
}
