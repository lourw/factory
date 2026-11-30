Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_doc.go`: added `dropSection(doc, name string) string` (finds "## "+name at a line start via the "\n"+doc index trick, cuts heading through just after the next "\n## " or to end of doc, returns TrimSpace; returns doc unchanged when absent). `briefVerify` now wraps the packet: `optSection("Packet (what was asked)", dropSection(s.getDoc("task", it.ID, t.N), "Read first"))`. briefBuild and inline.go untouched.
- `internal/factory/brief_test.go`: added `TestVerifyBriefDropsReadFirst`.
## Tests
- `TestVerifyBriefDropsReadFirst` in `internal/factory/brief_test.go`: proves the verify brief's packet keeps "## Goal"/"## Do"/"- step" but drops "## Read first (only these)" and its `x.go:1-5` ref (both mid-document and packet-ending-with-Read-first cases), and that the build brief still shows "## Read first". Confirmed failing before the implementation.
## Follow-ups
- Prefix match means a heading like "## Read first (only these)" is dropped by name "Read first" — intended per packet, but any future heading starting with "Read first" would also drop.
