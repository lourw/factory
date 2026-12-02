## Problem
Across 422 opencode job logs (factory and financi), agents hit `Permission denied: shell` 1,522 times, and each denial costs a turn. About 75% were compound commands refused because of one piece that isn't allowed: `rg ... | head`, `cd <worktree> && ...`, `... | tail`. Most of the rest were harmless read-only commands missing from the allowlists: `git rev-parse`, `git grep`, `git ls-tree`, `git merge-base`, `git branch -a`, `git worktree list`, `git status` (verifier), `cat`, `find` (verifier), `pwd` (verifier/overseer). The allowlists live in the frontmatter of agents/factory-*.md and also drive the claude backend's `--settings` allowlist (claudeAllowedTools).
## Acceptance criteria
- **AC1**: builder, verifier and overseer frontmatter each allow `cd *`, `head *`, `tail *`, `cat *`, `sort*`, `uniq*`, `cut *`, `diff *`, `pwd`; verifier and overseer also allow `find *`, `git status*`, `git rev-parse*`, `git grep*`, `git ls-tree*`, `git merge-base*`, `git show-ref*`, `git branch -a*`, `git branch --list*`, `git branch --contains*`, `git worktree list*`. A test asserts this through claudeAllowedTools for each agent
- **AC2**: the verifier still has `edit: deny` and no `git add`/`git commit`/`git reset`/`git checkout` pattern; the overseer still denies `git push*` and `git reset*` (asserted by the same test); TestAgentPromptsListAllowedCommands passes, meaning each file's generated "Shell commands" section matches
## Out of scope
- Letting agents call test runners, formatters or linters directly (`go test`, `cargo fmt`): those stay behind `factory test`/`factory gate`; a separate item adds `factory fmt`
- `echo`, `sed -i`, `python3`, heredocs: still denied
- opencode's external_directory permission
## Assumptions
- The builder already has `git *`, so it needs no extra git patterns
- `cd *` is allowed only so `cd <worktree> && cmd` stops failing; the prompt keeps telling agents not to prefix with cd
