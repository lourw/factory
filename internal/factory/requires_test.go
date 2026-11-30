package factory

import (
	"reflect"
	"strconv"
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

func TestActivateSkipsUnmetRequires(t *testing.T) {
	s := newTestStore(t)
	a, b := addItem(s, "A"), addItem(s, "B")
	s.exec("UPDATE items SET status='ready' WHERE id IN (?, ?)", a.ID, b.ID)
	s.exec("UPDATE items SET requires=? WHERE id=?", strconv.Itoa(a.ID), b.ID)
	r := newRunner(s, 3, 2)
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
