Verdict: PASS

## AC check
- AC3: ✅ TestFactoryIgnoreWarning covers all 8 packet cases (no file, unrelated rule, good pattern, 4 whole-dir forms, comment+spaces) and asserts warnings contain both `.factory/*` and `!.factory/history/`. cmdInit prints only when non-empty (cmd_pm.go:95-97), so nothing extra otherwise. Repo .gitignore fixed as specified. `factory test internal/factory/exclude_test.go` PASS; `factory gate --item 48 --task 2` PASS.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/cmd_pm.go:83`: detection is exact-line-match on 4 forms only, so `.factory/**` or `**/.factory/` in .gitignore go unwarned. Matches the packet's explicit scope (check-ignore detection out of scope), so not a violation.
