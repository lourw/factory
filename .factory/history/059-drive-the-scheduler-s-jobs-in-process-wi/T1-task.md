## Goal
Add test helpers that set up a temp git repo with a factory store, a trivial gate, and `FACTORY_AGENT_CMD` pointing at the e2e stub agent with a freshly built `factory` binary on PATH. Prove it with a smoke test.

## Read first (only these; use the line ranges)
- `test/e2e/run.sh:1-35`: the setup to mirror (build, env vars, git init, `factory init`, plan_backlog off, gate config, `mk`)
- `test/e2e/stub-agent.sh:1-12`: how the stub parses its args (needs `factory` on PATH)
- `internal/factory/next_test.go:9-25`: git-in-temp-dir pattern on `newTestStore`'s root
- `internal/factory/factory_test.go:462-471`: `newTestStore`, `addItem`
- `internal/factory/cmd_pm.go:44-46`: `ensureExclude(root)`
- `internal/factory/cmd_gate.go:323-325`: the `gate` table insert (`name,cmd,ord,known_failing`)

## Do
1. New file `internal/factory/runtest_helpers_test.go`.
2. Add `var factoryBinDir string` and `var factoryBinOnce sync.Once`, plus `func TestMain(m *testing.M) { code := m.Run(); if factoryBinDir != "" { os.RemoveAll(factoryBinDir) }; os.Exit(code) }`. (No other TestMain exists in the package.)
3. Add `func factoryBin(t *testing.T) string`: `t.Helper()`; inside `factoryBinOnce.Do`, `os.MkdirTemp("", "factory-bin-")`, then `exec.Command("go", "build", "-o", filepath.Join(dir, "factory"), "./cmd/factory")` with `cmd.Dir = "../.."`; on error set a package-level `factoryBinErr` string with the combined output. If `factoryBinErr != ""`, `t.Skipf("can't build factory: %s", ...)`. Return `factoryBinDir`.
4. Add `func newRunRepo(t *testing.T) *Store`:
   - `if testing.Short() { t.Skip("in-process run test skipped under -short") }`
   - `bin := factoryBin(t)`; `stub, _ := filepath.Abs("../../test/e2e/stub-agent.sh")`
   - `t.Setenv` for `PATH` (`bin + ":" + os.Getenv("PATH")`), `XDG_DATA_HOME`, `OPENCODE_CONFIG_DIR`, `CLAUDE_CONFIG_DIR` (each a `t.TempDir()`), and `FACTORY_AGENT_CMD` = `stub + " {agent} {title} {message}"`.
   - `s := newTestStore(t)`; in `s.root` run `git init -q -b main`, `config user.email t@t`, `config user.name t`, write `base.txt`, `add -A`, `commit -qm init` (fail the test on error, as next_test.go does).
   - `ensureExclude(s.root)`; `s.setCfg("plan_backlog", "off")`; insert gate row `('test', 'true', 0, 0)`.
   - `t.Chdir(s.root)`; return `s`.
5. Add `func readyFeature(t *testing.T, s *Store, title string, ntasks int) Item`: `it := addItem(s, title)`; `UPDATE items SET kind='feat', scope='core'`; `s.putDoc("spec", "## Problem\nx\n\n## Acceptance criteria\n- **AC1**: works\n", it.ID, 0)`; for n in 1..ntasks insert a task (`covers` `AC1` on T1, `deps` `T<n-1>` for n>1) and `s.putDoc("task", "## Goal\npacket\n", it.ID, n)`; `s.setStatus(s.item(id), "ready", "")`; return the reloaded item.
6. Smoke test `TestRunRepoHelper`: `s := newRunRepo(t)`; `it := readyFeature(t, s, "Smoke", 2)`; assert `readyProblems(s, it)` is empty and `exec.Command("factory", "show", strconv.Itoa(it.ID))` (cwd = repo) succeeds and its output contains `Smoke`.

## Verify
- `TestRunRepoHelper` in `internal/factory/runtest_helpers_test.go` passes; `go test -short ./internal/factory` skips it.
- `factory test internal/factory` must pass, then the full gate.

## Constraints
- Expected size: ~80 changed lines in 1 new file. If it's much bigger, stop and report.
- Test-only change; don't touch non-test code or `test/e2e/`.

## Out of scope
- The run-to-merge test itself (T2).
