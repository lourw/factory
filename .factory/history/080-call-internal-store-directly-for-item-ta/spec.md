## Problem
Item 076 left one-line wrappers on factory.Store (`itemErr`, `tasksErr`, `addRunningJobErr`, ...) that only forward to the embedded `*store.Store`, so existing callers didn't have to change. They double the API surface, and readers have to jump through a wrapper to find the real query. factory.Store embeds `*store.Store`, so callers can call `s.Item(ref)` etc. directly.
## Acceptance criteria
- **AC1**: internal/factory defines none of `itemErr`, `itemsErr`, `itemsWithStatusErr`, `taskErr`, `tasksErr`; every former caller calls the embedded `Item`/`Items`/`ItemsWithStatus`/`Task`/`Tasks`; gate passes
- **AC2**: internal/factory defines none of `addAgentSessionErr`, `removeAgentSessionErr`, `agentSessionsErr`, `addRunningJobErr`, `removeRunningJobErr`, `runningJobsErr`, `clearRunningJobsErr`; callers call the embedded store methods; gate passes
## Out of scope
- `recordAgentRunErr`: it converts agentUsage to store.AgentUsage, so it is not a pure forwarder
- The exiting forms (`item`, `tasks`, `runningJobs`, ... in cmd_must.go): keep them, but make them call the store methods directly
- events/status/meta/doc/exec wrappers (next item)
## Assumptions
- Renaming call sites is mechanical: same arguments, same return values
