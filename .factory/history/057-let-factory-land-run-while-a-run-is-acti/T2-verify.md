Verdict: PASS

## AC check
- AC3: ✅ `TestMaybeServeLandSkipsWhileMerging` (land_request_test.go:58-68) sets `r.running[1] = "merge"` and asserts `maybeServeLand()` is false and `land_request` stays pending. Not tautological: deleting the `mergeRunning()` guard (run.go:442-444) makes `serveLandRequest` find the nonce, clear `land_request`, and return true — both assertions fail (or the test panics). The no-race claim holds: `r.running[id] = label` is set on the main goroutine in launch (run.go:545) before `go r.runJob` (run.go:551), and `maybeServeLand` runs at the loop top (run.go:246), so in-flight merges are seen and none can start mid-serve.

## Evidence
- Focused: `factory test internal/factory/land_request_test.go` → PASS.
- Full gate: `factory gate --item 57 --task 2` → PASS (format, lint, test, build).
- cmdLand (git.go:381-410) matches the packet verbatim: queues via `requestLand`, waits up to 30m, `errRunEnded` → direct land, error → die, success → `landed = true`; `--push` still runs in the CLI process in both landing paths.
- Ticker moved out of the `if r.live != nil` block (run.go:242-244); reload logic (run.go:248-261), `landFactory`, `syncFactory`, `mergeJob` untouched (`git diff --stat HEAD~1 HEAD`: only git.go +20/-3, land_request_test.go +12, run.go +30/-6).
- No `git push` in run.go (only the "Never pushes" comment). No leftover debug code. Size ~53 insertions vs ~57 expected — no scope creep.

## Findings
- [nit] run.go:246: serving a land request runs setup/gate (inside `landFactory`) on the main goroutine, so stop signals are buffered in `sigc` and no jobs are activated until the land finishes (can be minutes). This is exactly what the packet prescribed ("Main goroutine only, so no merge can start while it runs"), so no change requested — just note the Ctrl-C latency trade-off.
