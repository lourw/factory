Return errors from the git layer (mainBranchErr, ensureIntegrationErr,
acquireRunLockErr) and move cmdLand, cmdGC, cmdInstall and cmdStale into
cmd_*.go so no git-layer library file exits the process. Strips 27 exiting
calls from git.go, stale.go, install.go, history.go and history_project.go;
TestLibraryGitFilesDoNotExit guards the files against regressions.
