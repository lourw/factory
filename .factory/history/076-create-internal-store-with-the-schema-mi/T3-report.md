Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/store/layering_test.go`: new `TestStorePackageLayering` (package `store`, ~63 lines, stdlib only). Reads `.`, collects non-`_test.go` `.go` files (fails if none — no vacuous pass), parses each with `go/parser` and rejects import paths exactly `factory/internal/gitx`, `factory/internal/tui` or `os/exec`, then `ast.Inspect`s for `*ast.CallExpr` whose Fun is a `*ast.SelectorExpr` `Sel.Name == "Exit"` on an `*ast.Ident` named `os`. `t.Errorf` names file + offense.
## Tests
- `TestStorePackageLayering` in `internal/store/layering_test.go`: passes on the clean package; proven non-vacuous with two temporary scratch files (created, run, deleted — not committed): one importing `os/exec` → "forbidden import \"os/exec\"", one calling `os.Exit(1)` (only `os` imported) → "forbidden call os.Exit".
## Follow-ups
- None. store.go, store_test.go and internal/factory untouched.
