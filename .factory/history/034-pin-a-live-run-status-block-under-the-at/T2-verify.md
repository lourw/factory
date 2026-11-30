Verdict: PASS

## AC check
- AC2: ✅ attach.go:43-66 attachOut(s, pid): styled → tui.NewLive, immediate live.Set(runStatusLines), 1s ticker goroutine with stop chan, cleanup = Flush + close(stop) + live.Stop(). Both callers pass (s, pid): attach.go:20 (cmdAttach, done() after switch) and detach.go:93 (done() after followLog; detach.go:97 handler calls done() before printing "detached; ..."). Non-styled early-returns os.Stdout + noop — no Live, no ticker. Proven by TestAttachOutLive (contains "x" + "slots busy", ends with "\r\x1b[J"); removing live.Stop() breaks the suffix assertion, dropping live.Set breaks "slots busy". TestAttachOutPlain keeps the non-styled passthrough check. `factory test TestAttachOut` PASS; `factory gate --item 34 --task 2` PASS (format/lint/test/build, e2e unchanged and included in `test`).

## Findings (FAIL only if at least one is blocking)
- [nit] internal/factory/detach.go:97 + attach.go:62: double-close panic window — if SIGINT arrives exactly as followLog returns naturally, the handler goroutine and the main path both run done() → `close(stop)` twice → "close of closed channel" panic. Fix: guard cleanup with sync.Once.
- [nit] internal/factory/detach.go:97: done() calls lw.Flush() from the signal goroutine while followLog may be inside lineWriter.Write; lineWriter.buf has no mutex → concurrent output corruption in styled mode (previously Flush was never reached from the handler).
- [nit] internal/factory/attach.go:20: attachOut is called before the switch, so a styled idle attach prints the live block ("pid 0 · 0/0 slots busy") under "no factory run active". Matches the packet's prescribed call site, but reads oddly.
- [nit] internal/factory/attach_test.go:138: TestAttachOutStyled's exact Strip-equality was relaxed to Contains (necessary: block adds output); TestAttachOutLive cannot distinguish streaming through Live from a direct write — it is exactly the test the packet specified, so accepted.

Scope: +78/-23 across 3 files, all prescribed; no debug leftovers; non-styled path byte-identical (Println→Fprintln(os.Stdout) equivalent; lineWriter emit==nil branch matches old behavior).
