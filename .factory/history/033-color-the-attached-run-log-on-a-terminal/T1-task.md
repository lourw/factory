## Goal
A writer that transforms output line by line, for streaming styled logs.

## Read first (only these; use the line ranges)
- `internal/factory/attach.go` (followLog): from item 028

## Do
- Add `type lineWriter struct { w io.Writer; fn func(string) string; buf []byte }`.
- `Write(p)`: append to buf; for each "\n" in buf, write `fn(line) + "\n"` to w and drop it from buf; return `len(p), nil` (or the first write error).
- `Flush() error`: if buf is non-empty, write `fn(string(buf))` and clear it.

## Verify
- Add `TestLineWriter` in `internal/factory/attach_test.go`: fn = strings.ToUpper; write "ab" then "c\nd" then "e\n" → output "ABC\nDE\n"; write "f", Flush → "F" appended.
- `go test ./internal/factory/ -run TestLineWriter`

## Constraints
- ~30 lines across 2 files.
