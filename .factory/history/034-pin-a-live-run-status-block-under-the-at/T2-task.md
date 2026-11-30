## Goal
The attached view shows the log scrolling above a block that updates every second.

## Read first (only these; use the line ranges)
- `internal/factory/attach.go` (cmdAttach, attachOut, lineWriter)
- `internal/factory/detach.go` (detachRun)
- `internal/tui/live.go` (NewLive, Log, Set, Stop): from item 005

## Do
- In attach.go, change attachOut to `attachOut(s *Store, pid int) (io.Writer, func())`. When styled:
  - `live := tui.NewLive(os.Stdout, termCols())`
  - writer: `&lineWriter{w: io.Discard, fn: func(l string) string { live.Log(styleLogLine(l)); return "" }}`. Simpler and equivalent: give lineWriter an optional `emit func(string)` that, when set, is called instead of writing to w.
  - start a goroutine with `time.NewTicker(time.Second)` that calls `live.Set(runStatusLines(s, pid, time.Now()))` (and once immediately), and exits when a stop channel closes.
  - the returned func flushes the lineWriter, closes the stop channel, and calls `live.Stop()`.
- Update the two callers (cmdAttach, detachRun) to pass s and pid. Make sure the Ctrl-C detach path calls the returned func before printing `detached; ...`.

## Verify
- Add `TestAttachOutLive` in attach_test.go: withStyled(t, true); store with run meta set; inside captureStdout, get `w, done := attachOut(s, 42)`, write "12:00:01 x\n", then done(). Assert the output contains "x", contains "slots busy", and ends with the erase sequence "\r\x1b[J".
- `go test ./internal/factory/ -run TestAttachOut`; the e2e suite must pass unchanged (not styled there).

## Constraints
- ~50 lines across 3 files. Non-styled output stays byte-identical.
