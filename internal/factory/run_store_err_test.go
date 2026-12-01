package factory

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestStoreErrBacksOffAndStops(t *testing.T) {
	s := newTestStore(t)
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	if r.storeErr(Item{}, "x", nil) {
		t.Errorf("storeErr(nil) = true, want false")
	}
	if r.backingOff() {
		t.Errorf("backingOff() = true before any store error")
	}
	if !r.storeErr(Item{}, "x", errors.New("boom")) {
		t.Errorf("storeErr(err) = false, want true")
	}
	if !r.backingOff() {
		t.Errorf("backingOff() = false after a store error")
	}
	if r.stopping.Load() {
		t.Errorf("stopping = true after one store error")
	}
	for i := 0; i < 4; i++ {
		if !r.storeErr(Item{}, "x", errors.New("boom")) {
			t.Fatalf("storeErr call %d = false, want true", i+2)
		}
	}
	if !r.stopping.Load() {
		t.Errorf("stopping = false after 5 consecutive store errors")
	}
	r.storeOK()
	if r.storeErrs != 0 {
		t.Errorf("storeErrs = %d after storeOK(), want 0", r.storeErrs)
	}
	r.storeErr(Item{}, "x", errors.New("boom"))
	if r.storeErrs != 1 {
		t.Errorf("storeErrs = %d after storeOK + one error, want 1", r.storeErrs)
	}
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"store error (x): boom", "stopping: 5 store errors in a row"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("log missing %q:\n%s", want, b)
		}
	}
}

func TestRecoverAndSummaryLogStoreErrors(t *testing.T) {
	s := newTestStore(t)
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	r.recover() // must return, not exit
	r.summary() // must return, not exit
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"store error (recover", "summary:"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("log missing %q:\n%s", want, b)
		}
	}
}

func TestJobsLogStoreErrors(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Log store errors")
	s.exec("INSERT INTO tasks(item_id,n,title,covers,status) VALUES(?,1,'a','AC1','built')", it.ID)
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	tk := Task{ItemID: it.ID, N: 1}
	r.failRound(it, tk, "boom", true) // must return, not exit
	r.block(it, tk, "nope")           // must return, not exit
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "store error") {
		t.Errorf("log missing %q:\n%s", "store error", b)
	}
}

func TestSchedulerBacksOffOnClosedDB(t *testing.T) {
	s := newTestStore(t)
	it := addItem(s, "Rate limit")
	s.setStatus(it, "ready", "")
	r := newRunner(s, 2)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	r.activate() // must return, not exit
	r.launch()   // must return, not exit
	if !r.backingOff() {
		t.Errorf("backingOff() = false after store errors on a closed db")
	}
	if len(r.running) != 0 {
		t.Errorf("running = %d, want 0 after a closed db", len(r.running))
	}
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "store error") {
		t.Errorf("log missing %q:\n%s", "store error", b)
	}
}
