package tui

import "testing"

func TestStyle(t *testing.T) {
	cases := []struct{ name, got, want string }{
		{"Red.S", Red.S("x"), "\x1b[31mx\x1b[0m"},
		{"empty style", Style("").S("x"), "x"},
		{"empty text", Red.S(""), ""},
		{"Bold.Add(Red)", string(Bold.Add(Red)), "1;31"},
		{"empty Add", string(Style("").Add(Red)), string(Red)},
		{"Add empty", string(Red.Add("")), string(Red)},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, c.got, c.want)
		}
	}
	for _, s := range []Style{Bold, Dim, Red, Green, Yellow, Blue, Magenta, Cyan, Gray} {
		if s == "" {
			t.Errorf("named style is empty")
		}
	}
}
