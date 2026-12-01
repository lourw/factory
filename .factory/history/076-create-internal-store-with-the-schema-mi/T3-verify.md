Verdict: PASS

## AC check
- AC3: ✅ TestStorePackageLayering scans non-test *.go files in the package dir, t.Fatal's on an empty list (store.go present and found, so no vacuous pass), errors on exact import paths `factory/internal/gitx`, `factory/internal/tui`, `os/exec`, and errors on any CallExpr whose Fun is a SelectorExpr `os.Exit`. Full parse (mode 0) so both checks see real content. Focused test passes; full gate (format/lint/test/build) passes. Test is not tautological: it reads live files, so adding a forbidden import or os.Exit call to store.go makes it fail.

## Findings
- [nit] `internal/store/layering_test.go:47-56`: os.Exit detection matches only the identifier `os`; `import stdos "os"; stdos.Exit(1)` would slip through. This is exactly the logic the packet specified, so it is spec-compliant, not a defect.
- [nit] `internal/store/layering_test.go:38`: `strings.Trim(imp.Path.Value, "\"")` works for all valid import paths; `strconv.Unquote` would be marginally more robust. Cosmetic.

Scope: single new file, 62 lines (packet ~60); store.go, store_test.go and internal/factory untouched per commit stat. No leftover debug code.
