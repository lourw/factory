Let `factory land` work while `factory run` is active instead of dying.
The CLI now writes a land request (nonce in meta) and waits; the run loop
serves it via an always-on 1s ticker, but only when no merge job is
running, so lands never race the runner's own git operations. The result
is stored and returned to the waiter; if the run ends before serving,
the CLI falls back to landing directly. The runner never pushes.
