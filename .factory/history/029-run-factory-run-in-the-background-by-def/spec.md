## Problem
`factory run` is tied to the terminal that starts it: closing that terminal ends the run, and nowhere else can show it. On a terminal, `factory run` should start the runner as a background process in its own session, then attach to its log. Ctrl-C detaches the viewer while the run keeps going; `factory attach` re-attaches and `factory stop` stops it. Scripts, agents and e2e tests (stdout not a terminal) keep today's blocking behaviour and output.

## Acceptance criteria
- **AC1**: `factory run` detaches only when stdout is a terminal and neither `--foreground` nor `--dry-run` is given (`shouldDetach` truth table)
- **AC2**: the detached runner is started as `<factory exe> <original args> --foreground` in a new session (its session id equals its pid), with stdin/stdout on /dev/null and stderr appended to `.factory/logs/run-detached.err`
- **AC3**: with stdout not a terminal, `factory run` behaves as before (the e2e suite passes unchanged)
## Out of scope
- Daemon socket/IPC, live control of slots
- Changing the runner's own stop and kill handling
## Assumptions
- Ctrl-C while attached detaches; it does not stop the run. `factory stop` is the way to stop it. This replaces today's Ctrl-C-stops behaviour on terminals; `--foreground` keeps the old behaviour.
- "Terminal" means stdout is a char device (`os.ModeCharDevice`), independent of NO_COLOR.
