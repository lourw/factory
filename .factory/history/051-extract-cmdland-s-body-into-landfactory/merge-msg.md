Extract cmdLand's landing logic into landFactory(s, logf) error so the
land operation can be reused programmatically (e.g. by the run
overseer's pre-merge rebase) without dying on failure. cmdLand is now
a thin wrapper that dies on error, preserving the CLI behavior, and
the "main → <sha> (N commit(s) landed)" report goes through logf.

Add land_test.go covering the fast-forward path and the
no-`factory`-branch error return.
