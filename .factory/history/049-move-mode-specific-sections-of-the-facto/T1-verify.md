Verdict: PASS

## AC check
- AC2: ✅ `TestSkillModeTemplates` (factory_test.go:58-73) asserts `tpl(name)` is non-empty and contains the key command for each of bug-flow/queue/refresh/retro, and that `commands["template"].usage` contains " "+name; the package run passed (`factory test internal/factory/factory_test.go` → PASS). `cmdTemplate` (cmd_doc.go:210-223, unchanged) prints that same `tpl()`/embed path, and the four templates match SKILL.md:82-117 verbatim except the packet-mandated cross-reference reword in queue.md. Full gate PASS (format, lint, test, build).

## Findings
- [nit] Packet's verify command `factory test ./internal/factory/ -run '...'` fails with `[setup failed]`: `cmdTest` (cmd_gate.go:263-281) drops the `-run` flag and the configured test_focused is `go test ./$(dirname {})`, turning the dir arg into `./internal` (no Go files). Pre-existing harness/packet wording, already recorded in project history; the file-path form works and was used.
- [nit] `templates/refresh.md:1` starts with the mode's intro sentence rather than a "X for the factory-feature skill:" one-liner like bug-flow/queue; acceptable under constraint 5, cosmetic inconsistency only.
- Note (not a defect): the installed `factory` binary predates the commit, so `factory internal template refresh` lists only old names until rebuild; the passing package test reads the new templates through the identical embed path.

Scope: 6 files, ~50 changed lines, within budget. SKILL.md, templates/bug.md, templates/init.md, README untouched. No leftover debug code; test is non-tautological (empty tpl or stale usage both fail).
