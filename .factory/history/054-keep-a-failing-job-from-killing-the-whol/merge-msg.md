die now panics with dieError instead of exiting the process outright.
run job goroutines recover the panic, log "job crashed", and count
crashes so an item that crashes twice is skipped for the rest of the
run (no hot crash loop). A die in the run's main goroutine kills all
agent groups via stopOnDie before re-panicking to the classic
factory: <msg> + exit 1 handler, so no agents are orphaned and
cmdRun's cleanup defers still run.
