package factory

import (
	"fmt"
	"sync"
	"testing"
)

// TestRefreshedConcurrentAccess reproduces the race on runner.refreshed:
// refreshJob writes from a job goroutine while staleGate reads from the
// main loop. markRefreshed/wasRefreshed hold r.mu, so concurrent use is safe.
func TestRefreshedConcurrentAccess(t *testing.T) {
	s := newTestStore(t)
	r := newRunner(s, 2)

	const goroutines = 8
	const iterations = 200

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				r.markRefreshed(fmt.Sprintf("%d:%d", g, i))
				_ = r.wasRefreshed(fmt.Sprintf("%d:%d", (g+1)%goroutines, i))
			}
		}(g)
	}
	wg.Wait()

	if !r.wasRefreshed("3:199") {
		t.Errorf(`wasRefreshed("3:199") = false, want true`)
	}
	if r.wasRefreshed("9:0") {
		t.Errorf(`wasRefreshed("9:0") = true, want false`)
	}
}
