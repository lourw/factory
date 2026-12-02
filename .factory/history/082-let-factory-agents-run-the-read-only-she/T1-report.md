Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `agents/factory-builder.md`: added allow lines `cd *`, `head *`, `tail *`, `cat *`, `sort*`, `uniq*`, `cut *`, `diff *` (`pwd`, `find *` already present); regenerated the "Allowed Bash commands" line.
- `agents/factory-verifier.md`: added the full common read-only set (`cd *`, `head *`, `tail *`, `cat *`, `sort*`, `uniq*`, `cut *`, `diff *`, `pwd`) plus `find *`, `git status*`, `git rev-parse*`, `git grep*`, `git ls-tree*`, `git merge-base*`, `git show-ref*`, `git branch -a*`, `git branch --list*`, `git branch --contains*`, `git worktree list*`; regenerated the generated line. `edit: deny` untouched; no mutating git patterns added.
- `agents/factory-overseer.md`: same common set (`pwd`; `find *`/`git status*` already present) plus the repo-inspection git patterns, inserted after the existing allow lines and before the trailing `"git push*": deny` / `"git reset*": deny`; regenerated the generated line.
- `internal/factory/factory_test.go`: added `TestAgentReadOnlyCommands` next to `TestBuilderCanRemoveFiles` — asserts each agent's `claudeAllowedTools` contains every AC1 pattern as `Bash(<pattern>)`, the verifier list has no `Edit`/`Write` and no Bash entry starting with `git add`/`git commit`/`git reset`/`git checkout`, and the overseer frontmatter still denies `git push*`/`git reset*`.
## Tests
- `TestAgentReadOnlyCommands` in `internal/factory/factory_test.go`: written first, failed with "builder missing cd *" etc.; now proves AC1/AC2 allowlist widening and guardrails.
- `TestAgentPromptsListAllowedCommands` (existing): still passes, so each file's generated "Shell commands" section matches `shellRule(frontmatter)` exactly.
- `factory test internal/factory/factory_test.go`: PASS; `factory gate --item 82 --task 1`: PASS on first attempt.
## Follow-ups
- The verifier already allowed `git show*`, so the explicit `git show-ref*` entry (required verbatim by AC1) is functionally redundant but kept for the assertion; a later cleanup could dedupe overlapping git patterns if that ever matters.
- `factory test <pattern>` (bare test name, no file path) silently runs nothing and reports PASS; worth a look at the CLI, out of scope here.
