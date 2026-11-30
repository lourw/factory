## Problem
`factory attach` and the auto-attach in `factory run` copy the plain run log to the terminal byte for byte, so they look exactly like a piped log. On a terminal each line should go through `styleLogLine`, and the attach/detach status messages should be styled too.

## Acceptance criteria
- **AC1**: `lineWriter` passes each complete line through its fn and writes it plus "\n", holding back a trailing partial line until its newline arrives (or `Flush`)
- **AC2**: when `styled`, cmdAttach and detachRun follow the log through `lineWriter{fn: styleLogLine}`, and their own messages (attached/started/detached/no run) are styled: pid bold, `factory attach`/`factory stop` cyan, the rest gray; when not styled, output is unchanged
## Out of scope
- The live status block (separate item)
