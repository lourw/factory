## Goal
Tell agents and project setup about `factory fmt`.
## Read first (only these; use the line ranges)
- `internal/factory/backend.go (shellRule)`: the last WriteString line about tests and checks
- `internal/factory/factory_test.go:390-411`: TestShellRule
- `agents/factory-builder.md`, `agents/factory-verifier.md`, `agents/factory-overseer.md`: last line of each generated "Shell commands" section; builder step 4 ("Verify only with ...")
- `templates/init.md:4-9`: gate commands list
## Do
- Change shellRule's last line to: "- Run tests and checks only via `factory test <file>` and `factory gate`, and fix formatting with `factory fmt`; never call the test runner, formatter or linter directly.\n"
- Copy that exact line into the last line of each agent file's generated section (TestAgentPromptsListAllowedCommands prints the expected text).
- Builder step 4: add "If the format check fails, run `factory fmt`, then re-run the gate."
- templates/init.md, in the command list after `format` (check mode): add "- `format_fix`: the same formatter in write mode (e.g. `gofmt -w .`, `cargo fmt --all`); agents run it via `factory fmt`".
- TestShellRule: add `"factory fmt"` to the wanted substrings.
## Verify
- `factory test internal/factory/factory_test.go`, then `factory gate`.
## Constraints
- ~15 changed lines across backend.go, 3 agent files, init.md and one test. No behaviour change beyond prompt text.
