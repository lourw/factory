Bug flow for the factory-feature skill: same as the full-plan flow, with these differences.

1. **Investigate before writing.** You have the context budget; the builder doesn't. Reproduce the bug mentally from the report, then search the code (`rg`, read the relevant windows) until you can name the likely cause with `path:A-B` refs.
2. `factory add "<what's broken, imperatively: Fix ...>" --kind fix --scope <area> -p 1` (priority p1 unless the user says otherwise).
3. `factory internal template bug` shows the skeleton (`factory cat spec <id>` shows it too, for a fix item). Fill in Repro (numbered steps), Expected, Actual, Suspected area (path refs), then the ACs. **AC1 must be: "a regression test reproduces the bug and passes after the fix"** (`factory ready` checks this). Then Out of scope.
4. Usually 1–2 tasks. The first task's packet starts with writing the failing regression test, then the fix. Put the suspected-cause refs in its "Read first".
