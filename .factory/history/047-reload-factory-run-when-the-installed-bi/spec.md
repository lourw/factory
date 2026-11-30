## Problem
`factory run` keeps running the binary it started with. After `./install.sh` installs a new build, a long run carries on with old scheduler code, while its agents already call the new `factory` (the run puts its own directory first on PATH), so brief and return-block formats can drift apart mid-run. Factory also can't say which version it is. `go install` already stamps the git revision into the binary (`go version -m ~/.local/bin/factory` shows `vcs.revision`, `vcs.modified`), so factory can name its version and compare it with the installed one without running it.

## Acceptance criteria
- **AC1**: `factory version` prints the build's version: the module version if it's a real tag (not `(devel)`), else the first 12 characters of `vcs.revision`, with `+dirty` when `vcs.modified=true`, or `unknown` when no build info exists; the run log's first line includes it (`run: version <v> slots=...`)
- **AC2**: during a run, when the binary at the runner's resolved executable path reports a different version (read with `debug/buildinfo.ReadFile`, never executed; dirty builds also compare mtime), the runner logs `factory <old> → <new> installed; reloading once N running job(s) finish`, stops launching, waits for running jobs (never kills them), runs its normal cleanup, skips the summary and re-execs the new binary with the same arguments; the check runs at the top of each scheduling pass, before any new job is launched (no timer)
- **AC3**: with `factory internal config reload off`, a new version is logged once (`... installed; reload off`) and ignored; reinstalling the same clean revision never triggers a reload

## Out of scope
- Reloading agent definitions (agents/*.md are symlinked by install and already live).
- Reloading while jobs run (agent processes would be orphaned).
- Adding `-ldflags` version stamping or changing install.sh (vcs stamping already covers it).

## Assumptions
- syscall.Exec keeps the pid, so an attached viewer (item 029) keeps following; the re-exec'd run reacquires the lock.
- Default `reload on`. If exec fails, log and exit 1 after cleanup.
- An unreadable or half-written binary (buildinfo error) counts as "no change" until the next check.
