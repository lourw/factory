package factory

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLandRequestServed(t *testing.T) {
	s := newTestStore(t)
	n, err := requestLand(s)
	if err != nil {
		t.Fatalf("requestLand err = %v, want nil", err)
	}
	called := false
	served, err := serveLandRequest(s, func(logf func(string, ...any)) error {
		called = true
		logf("landed %d", 3)
		return nil
	})
	if err != nil {
		t.Fatalf("serveLandRequest err = %v, want nil", err)
	}
	if !served {
		t.Fatal("serveLandRequest = false, want true")
	}
	if !called {
		t.Fatal("land func was not called")
	}
	if got := s.meta(landRequestKey); got != "" {
		t.Fatalf("land_request = %q, want cleared", got)
	}
	msg, err := waitLand(s, n, time.Second, time.Millisecond, func() bool { return true })
	if err != nil {
		t.Fatalf("waitLand err = %v, want nil", err)
	}
	if !strings.Contains(msg, "landed 3") {
		t.Fatalf("msg = %q, want to contain %q", msg, "landed 3")
	}

	n, err = requestLand(s)
	if err != nil {
		t.Fatalf("requestLand err = %v, want nil", err)
	}
	served, err = serveLandRequest(s, func(logf func(string, ...any)) error {
		return errors.New("boom")
	})
	if err != nil {
		t.Fatalf("serveLandRequest err = %v, want nil", err)
	}
	if !served {
		t.Fatal("serveLandRequest = false, want true")
	}
	_, err = waitLand(s, n, time.Second, time.Millisecond, func() bool { return true })
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, want message containing %q", err, "boom")
	}

	called = false
	served, err = serveLandRequest(s, func(logf func(string, ...any)) error {
		called = true
		return nil
	})
	if err != nil {
		t.Fatalf("serveLandRequest err = %v, want nil", err)
	}
	if served {
		t.Fatal("serveLandRequest with no request = true, want false")
	}
	if called {
		t.Fatal("land func called with no request pending")
	}
}

func TestMaybeServeLandSkipsWhileMerging(t *testing.T) {
	r := newRunner(newTestStore(t), 1)
	if _, err := requestLand(r.s); err != nil {
		t.Fatalf("requestLand err = %v, want nil", err)
	}
	r.running[1] = "merge"
	if r.maybeServeLand() {
		t.Fatal("maybeServeLand = true while a merge is running, want false")
	}
	if got := r.s.meta(landRequestKey); got == "" {
		t.Fatal("land_request was cleared while merging, want it kept pending")
	}
}

func TestLandRequestTimeoutAndRunEnded(t *testing.T) {
	s := newTestStore(t)
	n, err := requestLand(s)
	if err != nil {
		t.Fatalf("requestLand err = %v, want nil", err)
	}
	_, err = waitLand(s, n, 20*time.Millisecond, time.Millisecond, func() bool { return true })
	if !errors.Is(err, errLandTimeout) {
		t.Fatalf("err = %v, want errLandTimeout", err)
	}
	if got := s.meta(landRequestKey); got != "" {
		t.Fatalf("land_request = %q, want cleared after timeout", got)
	}

	n, err = requestLand(s)
	if err != nil {
		t.Fatalf("requestLand err = %v, want nil", err)
	}
	_, err = waitLand(s, n, time.Second, time.Millisecond, func() bool { return false })
	if !errors.Is(err, errRunEnded) {
		t.Fatalf("err = %v, want errRunEnded", err)
	}
}
