Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/version.go`: new — `versionOf(*debug.BuildInfo) string` (tagged module version, else 12-char `vcs.revision` with `+dirty` when `vcs.modified=true`, else `unknown`; pseudo-versions rejected by regexp), `selfVersion()` (via `debug.ReadBuildInfo`), `fileVersion(path)` (`buildinfo.ReadFile` → `versionOf`), and `cmdVersion` printing `selfVersion()`. Stdlib only.
- `internal/factory/main.go`: registered `"version"` in the human group of the `commands` table (human block re-padded one column for gofmt alignment).
- `internal/factory/run.go`: first run-log line is now `r.log("run: version %s slots=%d main=%s", selfVersion(), ...)` (AC1). `dryRun()`'s `dry run: slots=` left untouched per packet; `rg` confirmed no test/e2e matches for the old text.
- `internal/factory/version_test.go`: new tests (below).

## Tests
- `TestVersionOf` in `internal/factory/version_test.go`: table over hand-built `*debug.BuildInfo` — tag `v1.2.3` → `v1.2.3`; `(devel)` + revision → `468fbe85a103`; plus `vcs.modified=true` → `468fbe85a103+dirty`; pseudo-version `v0.0.0-20261130045653-468fbe85a103` → `468fbe85a103`; nil → `unknown`.
- `TestFileVersionTestBinary` in `internal/factory/version_test.go`: `fileVersion(os.Args[0])` returns no error and a non-empty version (test binary embeds build info).
- `factory test internal/factory/version_test.go`: PASS; `factory gate --item 47 --task 1`: PASS (format, lint, test, build).

## Follow-ups
- Go 1.27 renamed `debug.BuildInfo.Setting` → `.Settings` and `debug.ReadBuildInfo` now returns `(info, ok bool)`; the packet's snippet used the old names. Implemented against the toolchain's actual API (verified in GOROOT source).
- `fileVersion` is not yet exposed as a command (packet scoped `version` to self-version only); T2's reload logic will consume it.
