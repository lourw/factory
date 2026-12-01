Refactor Store lookups (item, task, taskN, setStatus) and list queries
(items, itemsWithStatus, tasks, agentSessions, runningJobs, addRunningJob,
mergedSince) into Err forms that return errors with the same messages as
before. The exiting die-on-error forms move to cmd_must.go as thin wrappers,
keeping all existing callers and tests compiling unchanged while letting
command code handle errors itself.

Closes #68
