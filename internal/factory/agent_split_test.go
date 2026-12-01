package factory

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// TestAgentCodeLivesInAgentFile proves the run.go split: everything that starts,
// parses or cleans up an agent process is declared in agent.go and in no other
// file of this package, so a move can neither drop a declaration nor duplicate it.
func TestAgentCodeLivesInAgentFile(t *testing.T) {
	want := []string{
		"defaultAgentCmd", "newSessionID",
		"returnRe", "parseReturn", "firstWord", "firstLine",
		"agent", "parseAgentOutput", "lastLines", "deleteSession", "killAll",
	}
	decls := map[string][]string{} // declaration name -> files declaring it at package level
	pkgs, err := parser.ParseDir(token.NewFileSet(), ".", nil, 0)
	if err != nil {
		t.Fatalf("parse package: %v", err)
	}
	for _, pkg := range pkgs {
		for path, f := range pkg.Files {
			for _, d := range f.Decls {
				switch d := d.(type) {
				case *ast.FuncDecl:
					decls[d.Name.Name] = append(decls[d.Name.Name], filepath.Base(path))
				case *ast.GenDecl:
					for _, sp := range d.Specs {
						var ids []*ast.Ident
						switch s := sp.(type) {
						case *ast.ValueSpec:
							ids = s.Names
						case *ast.TypeSpec:
							ids = []*ast.Ident{s.Name}
						}
						for _, id := range ids {
							decls[id.Name] = append(decls[id.Name], filepath.Base(path))
						}
					}
				}
			}
		}
	}
	for _, name := range want {
		where := decls[name]
		if len(where) != 1 {
			t.Errorf("%s: declared in %d files %v, want exactly 1", name, len(where), where)
			continue
		}
		if where[0] != "agent.go" {
			t.Errorf("%s: declared in %s, want agent.go", name, where[0])
		}
	}
}
