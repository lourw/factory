## Goal
Docs, scripts and the push no longer refer to tags.

## Read first (only these; use the line ranges; refs are at tip d8ef28d3ec54)
- `internal/factory/git.go:406-413`: the `if a.Bools["push"]` block in `cmdLand`; line 409 is `gitRun(s.root, "push", "--follow-tags", remote, mb)` (drop `--follow-tags`).
- `README.md:149-150`: the `remote` line ("with `--follow-tags`") and the `tagging` bullet; `rg -n -i tag README.md` confirms these are the only two mentions.
- `test/e2e/tags.sh` (delete) and `test/e2e/phase3.sh:2` (header line says "tagging"; `rg -n -i tag test/e2e/phase3.sh` confirms that line is the only mention — there are no tagging steps).
- `rg -n "tags.sh" test internal README.md`: currently no references; the Go tests that read e2e script text (`internal/factory/factory_test.go:160-189` TestE2EScriptsExitOnFailure, and the glob at `:444`) use `test/e2e/*.sh` globs, so deleting the script needs no other edit.

## Do
1. Push becomes `gitRun(s.root, "push", remote, mb)`.
2. README: remove the tagging bullet and "with `--follow-tags`".
3. Delete test/e2e/tags.sh; remove the word "tagging" from phase3.sh line 2.

## Verify
- `factory gate` (Go tests that read e2e script text must still pass).
- `rg -n -i "follow-tags|tagging" .` returns nothing outside .factory/.

## Constraints
- ~30 lines changed plus the deleted script.
- T1 (already on this branch) deleted tags.go and its Go call sites; do not touch Go code beyond the `--follow-tags` flag.
