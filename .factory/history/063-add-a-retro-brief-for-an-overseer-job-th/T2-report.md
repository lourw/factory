Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_doc.go`: `cmdBrief` now returns `briefRetro(s)` right after `kind` when `kind == "retro"` (before `a.need(1, "item")`); added `retro` to the `need` hint and to the `default` die message's kind list.
- `internal/factory/main.go`: appended ` | retro` to the `brief` command's usage string.
- `agents/factory-overseer.md`: added `retro` to the `factory brief ...` list in the Jobs intro line and a `**retro**` bullet after the `groom` bullet.
- `internal/factory/retro_test.go`: added `TestBriefRetroCommand` and the `os` import.
## Tests
- `TestBriefRetroCommand` in `internal/factory/retro_test.go`: proves `agents/factory-overseer.md` contains `**retro**` and `commands["brief"].usage` contains `retro`. Failed before the change ("overseer agent missing **retro** job"), passes after.
- `factory gate --item 63 --task 2`: PASS on format, lint, test, build.
## Follow-ups
- Manual check `factory brief retro` prints `# Retro brief` could not be run against the new code: the `factory` binary on PATH is a stale installed build (its `help agent` shows the old usage) and `go build`/`go run` are denied by this session's shell permissions. The retro branch is a 3-line early return verified by the gate's build; re-check after the scheduler rebuilds/reinstalls the binary.
