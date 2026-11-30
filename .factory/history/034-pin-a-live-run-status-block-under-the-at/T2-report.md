Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/attach.go`: `attachOut(s *Store, pid int)` — when styled, creates `tui.NewLive(os.Stdout, termCols())`, draws `runStatusLines` once immediately, runs a 1s ticker goroutine refreshing the block until a stop channel closes, and routes log lines through `lineWriter{fn: styleLogLine, emit: live.Log}`. The returned func flushes the lineWriter, closes the stop channel, and calls `live.Stop()`. Non-styled path unchanged (`os.Stdout`, no-op cleanup, no Live/ticker). `cmdAttach` now passes s/pid and prints its notice lines through `w` so they land above the block; cleanup runs before it returns. `lineWriter` gained an optional `emit func(string)` called per line instead of writing to `w` (non-emit behavior byte-identical, including Flush's no-newline write).
- `internal/factory/detach.go`: `detachRun` calls `attachOut(s, pid)`; the Ctrl-C handler now calls the cleanup (clears the block) before printing `detached; run continues ...`.
- `internal/factory/attach_test.go`: added `TestAttachOutLive`; updated the two pre-existing `attachOut` tests to the new signature (the styled one now asserts the log line is *contained* in stripped output since the status block is also present).
## Tests
- `TestAttachOutLive` in `internal/factory/attach_test.go`: styled, store with run meta; writes a log line through the writer, then cleanup; asserts output contains the log line, contains "slots busy" (block drawn), and ends with `\r\x1b[J` (block erased on stop).
- `factory test internal/factory/attach_test.go`: PASS. Gate (format/lint/test/build): PASS; e2e suite runs unstyled and passes unchanged.
## Follow-ups
- Idle attach (pid 0, styled) also shows the live block briefly (header reads "pid 0" from stale meta) and clears it on exit; the packet did not carve out the idle case. Could skip Live when pid == 0 if that flicker is unwanted.
- The immediate `live.Set` is done synchronously in `attachOut` (packet said "once immediately" in the goroutine) so the block is guaranteed drawn before the first log line and before tests read output.
