Agents received permission enforcement but no prompt text saying which
Bash commands they may run, so they guessed and wasted turns on denied
commands. shellRule(front) renders the allowed patterns, the no-`cd`
prefix rule, the edit-only-via-Edit/Write rule (or "can't edit files"),
and the tests-only-via-`factory test`/`factory gate` rule, derived from
claudeAllowedTools so prompt and allowlist can never disagree. The
rendered rule is appended to each agents/*.md body, kept in sync by
TestAgentPromptsListAllowedCommands.
