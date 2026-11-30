## Goal
The verify brief shows the packet without its `## Read first` section.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_doc.go:439-463`: briefVerify (the "Packet (what was asked)" line)
- `internal/factory/cmd_doc.go:302-322`: optSection, joinParts, stripComments (helper style)
- `internal/factory/brief_pass2_test.go:15-26`: fixture for building briefs in a test

## Do
1. In cmd_doc.go add:
   ```go
   // dropSection removes a "## <name>" section (heading through the line before the next "## ") from doc.
   func dropSection(doc, name string) string
   ```
   Find "## "+name at the start of a line (index 0 or after "\n"). If absent return doc. Find the next "\n## " after it; cut from the heading to just after that "\n" (or to the end). Return strings.TrimSpace of the result.
2. In briefVerify wrap the packet: `optSection("Packet (what was asked)", dropSection(s.getDoc("task", it.ID, t.N), "Read first"))`.

## Verify
- Add test `TestVerifyBriefDropsReadFirst` in `internal/factory/brief_test.go`: fixture as in TestBriefPass2 (task with a 40-char sha) and packet `## Goal\nDo a thing.\n## Read first (only these)\n- ` + "`x.go:1-5`" + `: x\n## Do\n- step`. Assert briefVerify output contains "## Goal" and "## Do" and "- step", and doesn't contain "## Read first" or "x.go:1-5"; assert briefBuild output still contains "## Read first".
- Add a case for a packet ending with Read first (no next heading) → section removed, rest kept.
- `factory test internal/factory/brief_test.go` must pass, then the full gate.

## Constraints
- ~40 changed lines across cmd_doc.go and brief_test.go.
- Don't touch briefBuild or inline.go.

## Out of scope
- Other verify brief sections
