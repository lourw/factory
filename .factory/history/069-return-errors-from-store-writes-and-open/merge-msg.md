Add Err-returning forms of the Store write helpers (setMeta, setCfg,
putDoc, agent-run/session, running-job, refreshItemStatus, markRerun,
normTaskList) plus openStoreErr, migrate and registry calls, so store.go
never exits the process; old exiting names stay as check() wrappers in
cmd_must.go. Guard store.go with TestStoreGoDoesNotExit, which parses
the file and fails on any call to die, check, os.Exit or a cmd_must.go
function.
