package tui

import (
	"bytes"
	"strings"
	"testing"
)

func TestLiveLog(t *testing.T) {
	var buf bytes.Buffer
	l := NewLive(&buf, 80)
	l.Set([]string{"s1", "s2"})
	buf.Reset()
	l.Log("hello")
	want := "\x1b[2A\r\x1b[Jhello\ns1\ns2\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestLiveTruncate(t *testing.T) {
	var buf bytes.Buffer
	NewLive(&buf, 6).Set([]string{"abcdefghij"})
	line := strings.TrimSuffix(buf.String(), "\n")
	if w := Width(line); w > 5 {
		t.Fatalf("drawn line %q width %d > 5", line, w)
	}
}

func TestLiveStop(t *testing.T) {
	var buf bytes.Buffer
	l := NewLive(&buf, 80)
	l.Set([]string{"s1"})
	l.Stop()
	if !strings.HasSuffix(buf.String(), "\x1b[1A\r\x1b[J") {
		t.Fatalf("after Stop got %q", buf.String())
	}
	n := buf.Len()
	l.Log("x")
	if got := buf.String()[n:]; got != "x\n" {
		t.Fatalf("Log after Stop wrote %q", got)
	}
	n = buf.Len()
	l.Set([]string{"again"})
	if buf.Len() != n {
		t.Fatalf("Set after Stop wrote %q", buf.String()[n:])
	}
}
