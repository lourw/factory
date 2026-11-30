## Goal
Pure Store-level helpers for the land handshake between `factory land` (client) and the runner (server), testable without a real run.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:262-270`: `meta` / `setMeta`; delete a key with `s.exec("DELETE FROM meta WHERE key=?", k)`
- `internal/factory/factory_test.go:462-465`: `newTestStore`
- `internal/factory/runlock_test.go:1-50`: test style

## Do
Create `internal/factory/land_request.go` (package factory) with:
1. Constants `landRequestKey = "land_request"`, `landResultKey = "land_result"`.
2. `var errLandTimeout = errors.New("timed out waiting for the active run to land")` and `var errRunEnded = errors.New("the run ended before serving the land request")`.
3. `func requestLand(s *Store) string`: nonce := `strconv.FormatInt(time.Now().UnixNano(), 10)`; delete `land_result`; `setMeta(landRequestKey, nonce)`; return nonce.
4. `func serveLandRequest(s *Store, land func(logf func(string, ...any)) error) bool`: nonce := `s.meta(landRequestKey)`; if "" return false. Collect lines with a logf that appends `fmt.Sprintf(format, a...)` to a slice. Call `land(logf)`. Status "ok" if err == nil, else "error" and append `err.Error()` to the lines. Store `land_result` = nonce + "\n" + status + "\n" + strings.Join(lines, "\n"). Delete `land_request`. Return true.
5. `func waitLand(s *Store, nonce string, timeout, every time.Duration, alive func() bool) (string, error)`: loop until timeout:
   - read `land_result`; split with `strings.SplitN(v, "\n", 3)`; if parts[0] == nonce: delete `land_result`; msg := parts[2] (if present); return msg, nil for "ok", or msg, `errors.New(msg)` for "error".
   - else if `!alive()`: delete `land_request` if it still equals nonce; return "", errRunEnded.
   - `time.Sleep(every)`.
   On timeout: delete `land_request` if it still equals nonce (so the run won't land later), return "", errLandTimeout.

## Verify
Create `internal/factory/land_request_test.go`:
- `TestLandRequestServed`: `s := newTestStore(t)`; `n := requestLand(s)`; `serveLandRequest(s, func(logf func(string, ...any)) error { logf("landed %d", 3); return nil })` returns true; `s.meta("land_request") == ""`; `waitLand(s, n, time.Second, time.Millisecond, func() bool { return true })` returns msg containing "landed 3" and nil err. Repeat with a land func returning `errors.New("boom")`: waitLand's error message contains "boom". `serveLandRequest` with no request returns false and does not call land.
- `TestLandRequestTimeoutAndRunEnded`: with alive always true and timeout 20ms, waitLand returns `errLandTimeout` and `land_request` is cleared; with a fresh request and alive returning false, it returns `errRunEnded`.
- `factory test internal/factory/land_request_test.go` must pass, then the full gate.

## Constraints
- Expected size: ~45 lines in land_request.go, ~35 in the test. If it's much bigger, stop and report.
- Don't touch: run.go, git.go (next task wires these in).

## Out of scope
- Calling these from cmdLand or the runner.
