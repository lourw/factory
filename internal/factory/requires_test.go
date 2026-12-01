package factory

import (
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestRequires(t *testing.T) {
	s := newTestStore(t)
	a, b, c := addItem(s, "A"), addItem(s, "B"), addItem(s, "C")
	if r, err := parseRequires(s, c.ID, "002, 1"); err != nil || r != "1,2" {
		t.Fatalf("parseRequires = %q, %v; want \"1,2\"", r, err)
	}
	if r, err := parseRequires(s, c.ID, "1 1,2"); err != nil || r != "1,2" {
		t.Fatalf("dedupe: %q, %v", r, err)
	}
	if r, err := parseRequires(s, c.ID, "-"); err != nil || r != "" {
		t.Fatalf("clear: %q, %v", r, err)
	}
	if _, err := parseRequires(s, c.ID, strconv.Itoa(c.ID)); err == nil {
		t.Fatal("self-reference accepted")
	}
	if _, err := parseRequires(s, c.ID, "99"); err == nil {
		t.Fatal("unknown id accepted")
	}
	s.exec("UPDATE items SET requires=? WHERE id=?", "1,2", c.ID)
	s.exec("UPDATE items SET status='merged' WHERE id=?", a.ID)
	c = s.item(strconv.Itoa(c.ID))
	if c.Requires != "1,2" {
		t.Fatalf("Requires = %q", c.Requires)
	}
	if got := s.unmetRequires(c); !reflect.DeepEqual(got, []int{b.ID}) {
		t.Fatalf("unmetRequires = %v, want [%d]", got, b.ID)
	}
}

func TestParseRequiresStoreMethod(t *testing.T) {
	s := newTestStore(t)
	addItem(s, "A")
	addItem(s, "B")
	addItem(s, "C")
	if r, err := s.Store.ParseRequires(0, " 3,1,1 "); err != nil || r != "1,3" {
		t.Fatalf("Store.ParseRequires = %q, %v; want \"1,3\", nil", r, err)
	}
}

func TestActivateSkipsUnmetRequires(t *testing.T) {
	s := newTestStore(t)
	a, b := addItem(s, "A"), addItem(s, "B")
	s.exec("UPDATE items SET status='ready' WHERE id IN (?, ?)", a.ID, b.ID)
	s.exec("UPDATE items SET requires=? WHERE id=?", strconv.Itoa(a.ID), b.ID)
	r := newRunner(s, 2)
	b = s.item(strconv.Itoa(b.ID))
	if !r.startable(s.item(strconv.Itoa(a.ID))) {
		t.Fatal("a has no requirements but is not startable")
	}
	if r.startable(b) {
		t.Fatal("b startable while a is not merged")
	}
	s.exec("UPDATE items SET status='merged' WHERE id=?", a.ID)
	if !r.startable(b) {
		t.Fatal("b not startable after a merged")
	}
	if got := fids([]int{4, 6}); got != "004, 006" {
		t.Fatalf("fids = %q", got)
	}
}

func TestWaitingNote(t *testing.T) {
	s := newTestStore(t)
	a, b := addItem(s, "A"), addItem(s, "B")
	s.exec("UPDATE items SET status='ready' WHERE id IN (?, ?)", a.ID, b.ID)
	s.exec("UPDATE items SET requires=? WHERE id=?", strconv.Itoa(a.ID), b.ID)
	b = s.item(strconv.Itoa(b.ID))
	if got := nextFor(s, b); got != "waits on 001 (starts automatically once they merge)" {
		t.Fatalf("nextFor = %q", got)
	}
	s.exec("UPDATE items SET status='parked' WHERE id=?", a.ID)
	if got := nextFor(s, b); !strings.HasPrefix(got, "blocked: requires parked 001") {
		t.Fatalf("parked: %q", got)
	}
	s.exec("UPDATE items SET status='dropped' WHERE id=?", a.ID)
	if got := waitingNote(s, b); got != "blocked: requires dropped 001" {
		t.Fatalf("dropped: %q", got)
	}
	s.exec("UPDATE items SET status='merged' WHERE id=?", a.ID)
	if got := waitingNote(s, b); got != "" {
		t.Fatalf("merged: %q", got)
	}
}

func TestShowRequiresLine(t *testing.T) {
	s := newTestStore(t)
	a, b := addItem(s, "A"), addItem(s, "B")
	s.exec("UPDATE items SET status='ready' WHERE id IN (?, ?)", a.ID, b.ID)
	s.exec("UPDATE items SET requires=? WHERE id=?", strconv.Itoa(a.ID), b.ID)
	b = s.item(strconv.Itoa(b.ID))
	if got := requiresLine(s, b); got != "requires: 001 ready" {
		t.Fatalf("requiresLine(b) = %q", got)
	}
	if got := requiresLine(s, a); got != "" {
		t.Fatalf("requiresLine(a) = %q", got)
	}
}

func TestSummaryWaiting(t *testing.T) {
	s := newTestStore(t)
	a, b := addItem(s, "A"), addItem(s, "B")
	s.exec("UPDATE items SET status='ready' WHERE id=?", b.ID)
	s.exec("UPDATE items SET requires=? WHERE id=?", strconv.Itoa(a.ID), b.ID)
	r := newRunner(s, 1)
	f, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	r.logFile = f
	r.summary()
	b0, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	got := string(b0)
	if !strings.Contains(got, "waiting (1):") {
		t.Fatalf("no waiting block:\n%s", got)
	}
	if !strings.Contains(got, "  002 B: waits on 001") {
		t.Fatalf("no waiting item line:\n%s", got)
	}
	wi, ri := strings.Index(got, "waiting (1):"), strings.Index(got, "remaining:")
	if wi < 0 || ri < 0 || wi > ri {
		t.Fatalf("waiting line not before remaining:\n%s", got)
	}
}
