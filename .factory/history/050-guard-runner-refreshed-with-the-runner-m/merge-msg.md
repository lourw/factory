refreshJob writes runner.refreshed from a job goroutine while
staleGate reads it from the main loop, an unsynchronized map race.
Route all access through markRefreshed/wasRefreshed, which hold the
existing runner mutex r.mu, and annotate the field's guard.

Add TestRefreshedConcurrentAccess as a regression test (passes under
go test -race), and note the race check in README's "Working on the
factory itself" section.
