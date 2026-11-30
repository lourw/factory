## Goal
Factory can name its own version and the version of any factory binary on disk, from Go's embedded build info.

## Read first (only these; use the line ranges)
- `internal/factory/main.go:137-149`: `commands` table (add `version` in the human group, which spans 138-149)
- `internal/factory/run.go:130-231`: `cmdRun`; the first `r.log("run: slots=%d main=%s", ...)` line (180) gets the version

## Do
1. New file `internal/factory/version.go` (stdlib only: `runtime/debug`, `debug/buildinfo`):
   ```go
   // versionOf renders build info as a version: a tagged module version, else the
   // 12-char vcs.revision (+dirty when vcs.modified=true), else "unknown".
   func versionOf(bi *debug.BuildInfo) string
   // selfVersion is this binary's version (debug.ReadBuildInfo).
   func selfVersion() string
   // fileVersion reads a factory binary's version without running it.
   func fileVersion(path string) (string, error) // buildinfo.ReadFile → versionOf
   ```
   A module version counts as a tag when it is non-empty, not `(devel)`, and not a pseudo-version (pseudo-versions contain a `-` followed by a 14-digit timestamp: use `regexp` `^v\d+\.\d+\.\d+-(0\.)?\d{14}-[0-9a-f]{12}` or the simpler check that it ends with `-<12 hex chars>` of vcs.revision).
2. `cmdVersion(a Args)` prints `selfVersion()`. Register `"version": {cmdVersion, nil, "human", "version: print this build's version (git revision, +dirty for uncommitted builds)"}`.
3. In `cmdRun`, change the first log line (run.go:180) to `r.log("run: version %s slots=%d main=%s", selfVersion(), ...)`. Check `rg -n '"run: slots' internal/factory test/e2e` for tests or scripts matching the old text and update them. At this tip only run.go:180 matches; run.go:571 is `dry run: slots=` inside `dryRun()` (different string, leave it) and there are no `test/e2e` matches.

## Verify
- Add `TestVersionOf` in `internal/factory/version_test.go`, table-driven over hand-built `*debug.BuildInfo` values: tag `v1.2.3` → `v1.2.3`; `(devel)` with revision `468fbe85a103a9cb...` → `468fbe85a103`; same plus `vcs.modified=true` → `468fbe85a103+dirty`; a pseudo-version `v0.0.0-20261130045653-468fbe85a103` with that revision → `468fbe85a103`; nil → `unknown`.
- Add `TestFileVersionTestBinary`: `fileVersion(os.Args[0])` returns no error (the test binary has build info).
- `factory gate`.

## Constraints
- ~60 lines. No reload logic (T2).
