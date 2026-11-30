package factory

import (
	"strings"
	"testing"

	"factory/internal/tui"
)

func TestPassColor(t *testing.T) {
	cases := []struct {
		p    float64
		want tui.Style
	}{
		{1, tui.Green},
		{0.95, tui.Green},
		{0.85, tui.Yellow},
		{0.8, tui.Yellow},
		{0.5, tui.Red},
		{0, tui.Red},
	}
	for _, c := range cases {
		if got := passColor(c.p); got != c.want {
			t.Errorf("passColor(%v) = %q, want %q", c.p, got, c.want)
		}
	}
}

func TestStatsGateRowPlain(t *testing.T) {
	old := styled
	defer func() { styled = old }()
	styled = false
	if got := st(passColor(0.5), "pass=50%"); got != "pass=50%" {
		t.Errorf("plain: got %q, want %q", got, "pass=50%")
	}
	styled = true
	got := st(passColor(0.5), "pass=50%")
	if !strings.Contains(got, "\x1b[") || !strings.Contains(got, "pass=50%") {
		t.Errorf("styled: got %q, want ANSI-wrapped pass=50%%", got)
	}
}
