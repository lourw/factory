Verdict: PASS

## AC check
- AC2: ✅ `TestVerifyBriefDropsReadFirst` (brief_test.go:133) asserts the verify brief keeps `## Goal`, `## Do`, `- step` but drops `## Read first` / `x.go:1-5`, and that `briefBuild` still contains `## Read first`. Non-tautological: a no-op dropSection would leak `## Read first`; an over-aggressive drop would fail the positive packet assertions (which can only come from the packet). Trailing-heading case (no next `## `) is covered separately. `factory test internal/factory/brief_test.go` → PASS; `factory gate --item 58 --task 2` → PASS (format, lint, test, build).

## Implementation review
- `dropSection` (cmd_doc.go:325) matches the packet spec exactly: indexing into `"\n"+doc` makes the match index equal the heading start in `doc`, so `doc[:i]` keeps the pre-heading newline and `doc[i+len("## "+name):]` starts just past the heading text; next-`\n## ` cut and TrimSpace both correct. Absent-name returns `doc` unchanged. No slice-bound risk (match guarantees `i+len ≤ len(doc)`).
- Only the one `briefVerify` line changed (cmd_doc.go:472); `briefBuild` (cmd_doc.go:420) and inline.go untouched — commit stat shows only the two expected files.

## Findings
- [nit] `internal/factory/cmd_doc.go:325`: commit is 51 insertions + 1 deletion vs the packet's "~40 changed lines". Test coverage justifies the size; no action needed.

Edge note (not a finding): a literal `## Read first` line inside a fenced code block in a packet would also trigger removal, but the packet prescribed exactly this algorithm, so the implementation is per spec.
