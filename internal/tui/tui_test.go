package tui

import "testing"

func TestEnabled(t *testing.T) {
	cases := []struct {
		name   string
		isChar bool
		env    map[string]string
		want   bool
	}{
		{"tty clean env", true, map[string]string{}, true},
		{"not tty", false, map[string]string{}, false},
		{"NO_COLOR", true, map[string]string{"NO_COLOR": "1"}, false},
		{"FACTORY_PLAIN", true, map[string]string{"FACTORY_PLAIN": "1"}, false},
		{"TERM dumb", true, map[string]string{"TERM": "dumb"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := c.env
			got := enabled(c.isChar, func(k string) string { return env[k] })
			if got != c.want {
				t.Errorf("enabled(%v, %v) = %v, want %v", c.isChar, env, got, c.want)
			}
		})
	}
}

func TestCols(t *testing.T) {
	cases := []struct {
		ws   int
		env  string
		want int
	}{
		{120, "", 120},
		{0, "90", 90},
		{0, "x", 100},
		{0, "", 100},
		{0, "-5", 100},
	}
	for _, c := range cases {
		if got := cols(c.ws, c.env); got != c.want {
			t.Errorf("cols(%d, %q) = %d, want %d", c.ws, c.env, got, c.want)
		}
	}
}
