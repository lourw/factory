## Problem
factory.Store still forwards `eventErr`, `setStatusErr`, `setMetaErr`, `putDocErr` and `execErr` to the embedded `*store.Store`. `meta` and `getDoc` still run raw SQL on `s.db` even though `store.Meta` and `store.GetDoc` exist (deadcode reports those two as unused in production for this reason).
## Acceptance criteria
- **AC1**: internal/factory defines none of `eventErr`, `setStatusErr`; callers call the embedded `Event`/`SetStatus`; gate passes
- **AC2**: internal/factory defines none of `setMetaErr`, `putDocErr`, `execErr`; callers call `SetMeta`/`PutDoc`/`Exec`; `meta` and `getDoc` call `s.Store.Meta`/`s.Store.GetDoc` instead of querying `s.db`, keeping their return-"" on error behaviour; gate passes
## Out of scope
- `lastEvent`, `docUpdated`, `cfg`, `setCfgErr` (not pure forwarders); exiting forms in cmd_must.go keep their names
## Assumptions
- `meta`/`getDoc` keep their existing signatures (string, no error) so their ~many callers don't change
