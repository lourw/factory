# 034 T1: Add runStatusLines in internal/factory/runstatus.go
status: todo | covers: AC1 | deps: -

## Goal
A pure-ish renderer of the attach status block from DB state.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:258-265` (meta getter `s.meta(key) string`)
- `internal/factory/store.go:418-453` (runningJob, addRunningJob, runningJobs)
- `internal/factory/run.go:106` (tag() format)
- `internal/factory/run.go:176-177` (run_slots / run_started meta: run_started is unix seconds as a string)
- `internal/factory/run.go:231-263` (existing fmtElapsed; statusLines as the style to copy)
- `internal/factory/ui.go` (st, styled)

## Do
- `fmtElapsed` already exists in run.go: reuse it, do not redefine it.
- New file `internal/factory/runstatus.go`:
  - `var spinFrames = []string{"⠋","⠙","⠹","⠸","⠼","⠴","⠦","⠧","⠇","⠏"}`; frame = `spinFrames[now.UnixMilli()/250%10]`.
  - `func runStatusLines(s *Store, pid int, now time.Time) []string`: `slots, _ := strconv.Atoi(s.meta("run_slots"))`; `sec, _ := strconv.ParseFloat(s.meta("run_started"), 64)`; started = `time.Unix(int64(sec), 0)` (if sec==0 use now). `jobs := s.runningJobs()`.
  - Header: `st(tui.Bold, "factory run") + fmt.Sprintf(" · pid %d · %d/%d slots busy · up %s", pid, len(jobs), slots, fmtElapsed(now.Sub(started)))`.
  - Per job: `it := s.item(strconv.Itoa(j.ItemID))`; started time from `j.Started` (unix seconds float, `time.Unix(0, int64(j.Started*1e9))`); line `"  " + st(tui.Cyan, frame) + " " + st(tui.Cyan, tag(it)) + " " + j.Label + st(tui.Gray, " · "+j.Agent+" · "+fmtElapsed(now.Sub(js)))`.
  - No jobs: append `"  " + st(tui.Gray, "idle")`.

## Verify
- Add `internal/factory/runstatus_test.go`:
  - `TestRunStatusLines`: newTestStore, `it := addItem(s, "Demo")`, `s.setMeta("run_slots","3")`, `s.setMeta("run_started", strconv.FormatInt(time.Now().Add(-120*time.Second).Unix(),10))`, withStyled(t,false). First with no jobs: len==2, line 1 == "  idle". Then `s.addRunningJob(it.ID, "build T1", "builder")`; lines := runStatusLines(s, 42, time.Now()): line 0 contains "pid 42", "1/3 slots busy", "up 2m0" (allow 2m00s/2m01s); line 1 contains "[001 demo] build T1 · builder · ".
- `go test ./internal/factory/ -run TestRunStatusLines`; `gofmt -l .` empty.

## Constraints
- ~50 lines across 2 files. Don't touch run.go's statusLines or fmtElapsed.

## Out of scope
- Wiring into attach (T2).
