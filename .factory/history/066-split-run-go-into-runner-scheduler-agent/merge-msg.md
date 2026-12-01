Split the 1646-line internal/factory/run.go into seven focused files by
concern: runner.go, scheduler.go, agent.go, jobs.go, merge.go, recover.go
and cmd_run.go. Moves are verbatim (0 logic changes); the only test touch
is TestNoParkInRunner's hardcoded "run.go" path, updated to scheduler.go.
Adds TestRunnerFilesStaySmall (layout_test.go) asserting each split file
exists and stays under 400 lines, and run.go is gone.
