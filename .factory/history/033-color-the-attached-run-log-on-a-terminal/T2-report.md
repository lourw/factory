Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/attach.go`: added `attachOut() (io.Writer, func())` — plain `os.Stdout` + no-op flush when `!styled`, else a `lineWriter{w: os.Stdout, fn: styleLogLine}` plus its flush. `cmdAttach` now passes that writer to `attachIdle`/`followLog` and calls flush at the end; its messages are styled (pid `st(tui.Bold,…)`, `factory stop` cyan, surrounding text gray), including the "log path is unknown" case. `attachIdle`'s no-run messages are wrapped in `st(tui.Gray,…)`; the tail lines flow through the writer's `styleLogLine`. Added `factory/internal/tui` import.
- `internal/factory/detach.go`: `detachRun` follows via `attachOut()`'s writer, flushes after `followLog` returns and before `os.Exit(0)` in the Ctrl-C goroutine; started/detached messages styled the same way (pid bold, `factory attach`/`factory stop` cyan, rest gray). Plain text byte-identical when `!styled` (verified against the original format strings).
- `internal/factory/attach_test.go`: added `TestAttachOutPlain` and `TestAttachOutStyled` per packet; added `io` and `factory/internal/tui` imports.
## Tests
- `TestAttachOutPlain` in `attach_test.go`: with `withStyled(t, false)`, `attachOut()` returns `os.Stdout` and flush is a safe no-op.
- `TestAttachOutStyled` in `attach_test.go`: with `withStyled(t, true)`, `"12:00:01 [001 x] merged\n"` written through the writer emits `\x1b[` escapes and `tui.Strip(out)` round-trips to the original line.
- Proved the tests bite: temporarily neutering the styled branch made the gate fail with `TestAttachOutStyled … no escape codes`; restored and re-gated → PASS. e2e suite passed unchanged (styled=false in tests, so plain output is identical).
## Follow-ups
- `detachRun`'s die-path ("already active … factory attach to follow") and the "did not start within 10s" output were left unstyled: AC2 enumerates only attached/started/detached/no-run messages, and die() writes to stderr.
- On Ctrl-C detach the styled "detached; …" message is printed to raw stdout before flush, so a held-back partial log line appears after it; the packet prescribed this call order.
- Note: `factory test <pattern>` reported PASS even before `attachOut` existed (no matching test compiled), so it looks vacuous for this package; relied on the full gate's test check instead.
