package factory

import (
	"fmt"
	"io"
	"os"
	"testing"

	"factory/internal/tui"
)

// Tests never style output, even when go test runs from a terminal.
func init() { styled = false }

// withStyled sets styled for the duration of the test.
func withStyled(t *testing.T, on bool) {
	t.Helper()
	old := styled
	styled = on
	t.Cleanup(func() { styled = old })
}

// captureStdout returns what fn prints to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan []byte)
	go func() {
		b, _ := io.ReadAll(r)
		done <- b
	}()
	defer func() { os.Stdout = old }()
	fn()
	os.Stdout = old
	w.Close()
	out := <-done
	r.Close()
	return string(out)
}

func TestStyleHelpers(t *testing.T) {
	withStyled(t, false)
	if got := st(tui.Red, "x"); got != "x" {
		t.Errorf("st plain = %q", got)
	}
	if got := stStatus("parked"); got != "parked" {
		t.Errorf("stStatus plain = %q", got)
	}
	if got := stMark("verified"); got != "[x]" {
		t.Errorf("stMark plain = %q", got)
	}

	withStyled(t, true)
	if got, want := stStatus("parked"), tui.Red.S("parked"); got != want {
		t.Errorf("stStatus styled = %q, want %q", got, want)
	}
	if got, want := stMark("verified"), tui.Green.S("✓"); got != want {
		t.Errorf("stMark styled = %q, want %q", got, want)
	}
	for _, s := range statuses {
		if statusStyles[s] == "" {
			t.Errorf("status %q has no style", s)
		}
	}
	for _, s := range taskStatuses {
		if g := taskGlyphs[s]; g.g == "" || g.s == "" {
			t.Errorf("task status %q has no glyph/style", s)
		}
	}
}

func TestCaptureStdout(t *testing.T) {
	if got := captureStdout(t, func() { fmt.Print("hi") }); got != "hi" {
		t.Errorf("captureStdout = %q", got)
	}
}
