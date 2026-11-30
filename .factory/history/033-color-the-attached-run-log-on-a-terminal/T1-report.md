Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/attach.go`: added `lineWriter` type (`w`/`fn`/`buf`) with `Write` (buffers input, emits `fn(line)+"\n"` per complete line, holds back trailing partial) and `Flush` (writes held-back partial without newline, clears buf); added `bytes` import.
- `internal/factory/attach_test.go`: added `TestLineWriter`.
## Tests
- `TestLineWriter` in `internal/factory/attach_test.go`: fn=strings.ToUpper; writes "ab", "c\nd", "e\n" → output "ABC\nDE\n" with correct `n` returns; write "f" then Flush → "F" appended. Proves line-splitting, pass-through, partial-line hold-back, and Flush.
## Follow-ups
- Nothing wired into `followLog`/`cmdAttach` yet — expected in the next task (styling on a terminal).
- On a write error `Write` returns `len(p), err` per the packet's wording; a stricter io.Writer contract would report bytes consumed from `p`.
