package tui

import (
	"strings"
	"testing"
)

func TestWidth(t *testing.T) {
	s := "\x1b[1;31mab\x1b[0m"
	if got := Strip(s); got != "ab" {
		t.Errorf("Strip(%q) = %q, want %q", s, got, "ab")
	}
	if got := Width(s); got != 2 {
		t.Errorf("Width(%q) = %d, want 2", s, got)
	}
	if got := Width("✓x"); got != 2 {
		t.Errorf("Width(%q) = %d, want 2", "✓x", got)
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		s    string
		n    int
		want string
	}{
		{"hello", 10, "hello"},
		{"hello", 3, "he…"},
		{"hello", 0, ""},
		{"\x1b[31mhello\x1b[0m", 3, "\x1b[31mhe…\x1b[0m"},
	}
	for _, c := range cases {
		got := Truncate(c.s, c.n)
		if got != c.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", c.s, c.n, got, c.want)
		}
		if w := Width(got); w > c.n && c.n >= 0 {
			t.Errorf("Width(Truncate(%q, %d)) = %d, want <= %d", c.s, c.n, w, c.n)
		}
	}
}

func TestPad(t *testing.T) {
	got := Pad("\x1b[31mab\x1b[0m", 4)
	if w := Width(got); w != 4 {
		t.Errorf("Width(Pad) = %d, want 4", w)
	}
	if !strings.HasSuffix(got, "  ") {
		t.Errorf("Pad result %q does not end with two spaces", got)
	}
	if got := Pad("abc", 2); got != "abc" {
		t.Errorf("Pad(%q, 2) = %q, want %q", "abc", got, "abc")
	}
}
