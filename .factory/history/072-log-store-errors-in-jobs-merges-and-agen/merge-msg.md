Migrate jobs.go, merge.go, integration.go and agent.go from exiting
Store calls to the Err forms, guarded by runner.storeErr, so a closed
or failing database logs "store error" and backs off instead of killing
the run. Agent session/running-job/usage bookkeeping failures are now
log-only; the agent command still runs and its return block is parsed.

Adds TestJobsLogStoreErrors, TestAgentSurvivesClosedDB and
TestRunnerFilesDoNotExit (runner, scheduler, agent, jobs, merge,
recover, integration) to keep the runner files exit-free.
