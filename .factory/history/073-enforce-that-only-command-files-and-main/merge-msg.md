Replace the three per-file exit tests with TestOnlyCommandsExit, which
globs every non-test file in internal/factory and fails if any file
outside cmd_*.go and main.go calls die, check or os.Exit; the old tests
only covered hand-maintained file lists and missed new stragglers.
Move cmdAttach and detachRun verbatim into cmd_attach.go/cmd_detach.go,
and convert land_request.go and runstatus.go to error-returning forms
(execErr/setMetaErr/itemErr/runningJobsErr) with callers surfacing the
errors via storeErr or a rendered store-error status line.
