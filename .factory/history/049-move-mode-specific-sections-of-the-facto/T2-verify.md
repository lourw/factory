Verdict: PASS

## AC check
- AC1: PASS  TestSkillDefersModesToTemplates enforces size + absence of the five mode headings; wc -c = 5493 <= 5500 and heading list confirms all five sections deleted. Focused run + full gate PASS.
- AC3: PASS  Same test checks all five `factory internal template <name>` pointers and kept sections 1-3/Granularity; Modes bullets (SKILL.md:11-17) verified by inspection.

## Findings (non-blocking)
- [nit] `internal/factory/factory_test.go:84`: pointer check is file-wide, does not pin pointers inside the Modes section (placement verified manually only).
- [nit] `skills/factory-feature/SKILL.md:11,15`: Bug/Init bullets reworded vs the packet's exact strings; semantics and pointers intact, tests pass.
- [nit] Packet Verify cmd `factory test ./internal/factory/ -run ...` fails (`no Go files in .../internal`) — the factory test wrapper splits the path arg; use `factory test factory_test.go -run ...`. Pre-existing wrapper quirk, not this commit.
