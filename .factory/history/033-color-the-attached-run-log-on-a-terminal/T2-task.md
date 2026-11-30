## Goal
The attached view looks like a styled terminal UI, while plain output stays byte-identical.

## Read first (only these; use the line ranges)
- `internal/factory/attach.go` (cmdAttach, followLog, lineWriter)
- `internal/factory/detach.go` (detachRun): from item 029
- `internal/factory/ui.go` (styled, st, styleLogLine)

## Do
- In attach.go add `func attachOut() (io.Writer, func())`: if !styled, return `os.Stdout, func(){}`; otherwise return `lw := &lineWriter{w: os.Stdout, fn: styleLogLine}` and `func(){ lw.Flush() }`.
- In cmdAttach and detachRun, pass attachOut()'s writer to followLog instead of os.Stdout, and call its flush func after followLog returns and before exiting on Ctrl-C detach. Run the no-run tail lines in cmdAttach through styleLogLine as well.
- Wrap the pid in `st(tui.Bold, ...)` and the command names `factory attach`/`factory stop` in `st(tui.Cyan, ...)` in those messages, and wrap the surrounding message text in `st(tui.Gray, ...)`. The plain text must stay identical (st is a no-op when !styled).

## Verify
- Add `TestAttachOutPlain` in attach_test.go: withStyled(t, false), and attachOut() returns `os.Stdout`.
- Add `TestAttachOutStyled`: withStyled(t, true); use captureStdout to write "12:00:01 [001 x] merged\n" through attachOut's writer, and assert the output contains "\x1b[" and `tui.Strip(out) == "12:00:01 [001 x] merged\n"`.
- `go test ./internal/factory/ -run TestAttachOut`; the e2e suite must pass unchanged.

## Constraints
- ~40 lines across 3 files.
