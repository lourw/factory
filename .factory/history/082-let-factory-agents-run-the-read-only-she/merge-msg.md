Widen the bash allowlists in the builder, verifier and overseer agent
frontmatters with the read-only commands they keep reaching for (cd/head/
tail/cat/sort/uniq/cut/diff/pwd, plus repo-inspection git commands for
verifier and overseer).

Safety lines are unchanged: verifier keeps edit:deny and no git-mutating
patterns; overseer still denies git push/reset. TestAgentReadOnlyCommands
pins every allowlist through claudeAllowedTools and asserts the denials,
and the generated "Shell commands" sections are kept in sync.
