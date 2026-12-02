Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/backend.go`: shellRule's last line now reads "- Run tests and checks only via `factory test <file>` and `factory gate`, and fix formatting with `factory fmt`; never call the test runner, formatter or linter directly."
- `agents/factory-builder.md`: generated Shell-commands section's last line replaced with the new line; step 4 now includes "If the format check fails, run `factory fmt`, then re-run the gate." after the first sentence.
- `agents/factory-verifier.md`, `agents/factory-overseer.md`: generated sections' last line replaced with the same new line (keeps TestAgentPromptsListAllowedCommands green).
- `templates/init.md`: added "- `format_fix`: the same formatter in write mode (e.g. `gofmt -w .`, `cargo fmt --all`); agents run it via `factory fmt`" right after the `format` (check mode) bullet.
- `internal/factory/factory_test.go`: TestShellRule wanted-substrings now include `"factory fmt"`.
## Tests
- `TestShellRule` in `internal/factory/factory_test.go`: fails without the shellRule change (verified red first), passes after; proves shellRule output names `factory fmt`.
- `TestAgentPromptsListAllowedCommands` in `internal/factory/factory_test.go`: proves all three agents' generated sections match the rendered shell rule byte-for-byte.
- Full gate (`factory gate --item 83 --task 2`): PASS on all four checks, first attempt.
## Follow-ups
- Packet didn't dictate where inside builder step 4 the fmt sentence goes; placed it after the first sentence, before the 3-attempt limit.
