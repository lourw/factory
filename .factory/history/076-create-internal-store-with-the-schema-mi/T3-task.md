## Goal
Add `TestStorePackageLayering` in `internal/store/layering_test.go`: a go/parser check that keeps package store free of git/UI dependencies — it must fail if any non-test file in internal/store imports `factory/internal/gitx`, `factory/internal/tui` or `os/exec`, or calls `os.Exit`. It passes today.

## Read first (only these)
- `internal/store/store.go`: the only non-test file currently in the package (imports stdlib + modernc.org/sqlite)
- `internal/store/store_test.go`: test style to match (package `store`)

## Do
New file `internal/store/layering_test.go`, package `store`. `TestStorePackageLayering`:
1. `os.ReadDir(".")`; collect every `*.go` file whose name does NOT end in `_test.go`. Fail if the list is empty (a vacuous pass is not acceptable — store.go must be found).
2. For each file, `parser.ParseFile` (mode `parser.ImportsOnly` is enough for imports; use full parse or `ast.Inspect` for the call check).
3. Reject (t.Errorf naming file + offense) if any import path is exactly `factory/internal/gitx`, `factory/internal/tui` or `os/exec`.
4. Walk the AST: reject any `*ast.CallExpr` whose `Fun` is a `*ast.SelectorExpr` with `Sel.Name == "Exit"` and `X` an `*ast.Ident` named `os`.
Keep it ~60 lines, stdlib only (`ast`, `os`, `path/filepath` if needed, `go/parser`, `strings`, `testing`).

## Verify
- Add test `TestStorePackageLayering` in `internal/store/layering_test.go` as above; it must PASS now.
- Sanity-check it is real: temporarily add `import "os/exec"` usage... do NOT commit that; just confirm your logic keys on the import path before removing the scratch change (or verify by reading the code carefully if a scratch run is awkward).
- `factory test internal/store/layering_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~60 new lines in 1 new file. Stop and report if much bigger.
- Do NOT modify store.go, store_test.go or anything under internal/factory.
- The test file itself may import whatever it needs (it is excluded from the scan).
- gofmt clean.

## Out of scope
- Checking test files; checking other packages; any change to store.go imports.
