Embed build info into every binary and expose it via `factory version`
(tag, else vcs.revision[:12] +dirty, else unknown); the run log's first
line now records the running version. During a run, each scheduling pass
reads the version at the resolved exe path with debug/buildinfo (never
executing it); on a version change it stops launching, drains running
jobs, runs normal cleanup, and re-execs the new binary with the same
args. `factory internal config reload off` logs and ignores instead.
