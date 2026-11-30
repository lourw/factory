Verdict: PASS

## AC check
- AC1: ✅ TestLineWriter (internal/factory/attach_test.go:113) drives the exact packet scenario: writes "ab", "c\nd", "e\n" and asserts output is exactly "ABC\nDE\n" — fails if fn weren't applied, if "\n" weren't re-added, if lines weren't split at newlines, or if the partial "ab"/"d" were emitted early instead of held back. Then writes "f" + Flush and asserts exact "ABC\nDE\nF" — fails if Flush dropped the partial or appended an unwanted newline. n==len(s) checks cover the return contract. Not tautological (literal expected strings).

## Findings
- [nit] `internal/factory/attach.go:99`: on a mid-loop write error the failed line stays in buf, so a later Write retries it; spec only mandates "return the first write error", so behavior is acceptable, just noting the retry semantics.

## Notes
- Code matches packet exactly (struct fields, Write/Flush semantics, bytes.IndexByte loop); `bytes` import added to attach.go, test file already imported bytes/strings.
- `l.buf = l.buf[:0]` in Flush is safe: string(l.buf) copies before fn, and no consumed prefix is ever re-read.
- Tests: `factory test TestLineWriter` PASS; `factory gate --item 33 --task 1` PASS (format, lint, test, build).
- Scope: diff touches only the 2 packet files; no leftovers or debug code.
