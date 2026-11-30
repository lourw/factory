package factory

import (
	"fmt"
	"io"
	"os"
	"strings"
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
	if got := stStatus("building"); got != "building" {
		t.Errorf("stStatus plain = %q", got)
	}
	if got := stMark("verified"); got != "[x]" {
		t.Errorf("stMark plain = %q", got)
	}

	withStyled(t, true)
	if got, want := stStatus("building"), tui.Yellow.S("building"); got != want {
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

func TestStyleLogLine(t *testing.T) {
	withStyled(t, false)
	if in := "12:00:01 [025 sighup] merged"; styleLogLine(in) != in {
		t.Fatalf("plain: got %q", styleLogLine(in))
	}

	withStyled(t, true)
	check := func(in string, want, notWant []string) {
		t.Helper()
		out := styleLogLine(in)
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%q: missing %q in %q", in, w, out)
			}
		}
		for _, w := range notWant {
			if strings.Contains(out, w) {
				t.Errorf("%q: unexpected %q in %q", in, w, out)
			}
		}
		if got := tui.Strip(out); got != in {
			t.Errorf("Strip round-trip: got %q, want %q", got, in)
		}
	}
	check("12:00:01 [025 sighup] merged", []string{"\x1b[90m12:00:01", "\x1b[36m[025 sighup]", "\x1b[32mmerged"}, nil)
	check("12:00:01 [012 fix-parked] build T1 → builder", nil, []string{"\x1b[31m"})
	check("12:00:01 [007 x] parked: gate FAIL", []string{"\x1b[31mparked", "\x1b[31mFAIL"}, nil)
	check("12:00:01 stopping", []string{"\x1b[33mstopping"}, nil)
	check("12:00:01 == summary", []string{"\x1b[1m== summary"}, nil)
}

func TestCaptureStdout(t *testing.T) {
	if got := captureStdout(t, func() { fmt.Print("hi") }); got != "hi" {
		t.Errorf("captureStdout = %q", got)
	}
}

func TestTaskBar(t *testing.T) {
	withStyled(t, true)
	ts := func(statuses ...string) []Task {
		out := make([]Task, len(statuses))
		for i, s := range statuses {
			out[i] = Task{Status: s}
		}
		return out
	}
	got := taskBar(ts("verified", "built", "todo"))
	if want := "▰▰▱ 1/3"; tui.Strip(got) != want {
		t.Errorf("Strip = %q, want %q (got %q)", tui.Strip(got), want, got)
	}
	if !strings.Contains(got, "\x1b[32m▰") {
		t.Errorf("missing green cell in %q", got)
	}
	if !strings.Contains(got, "\x1b[33m▰") {
		t.Errorf("missing yellow cell in %q", got)
	}
	got = taskBar(ts("failed", "blocked"))
	if want := "▰▰ 0/2"; tui.Strip(got) != want {
		t.Errorf("Strip = %q, want %q (got %q)", tui.Strip(got), want, got)
	}
	if !strings.Contains(got, "\x1b[31m▰") {
		t.Errorf("missing red cell in %q", got)
	}
	if got := taskBar(ts("verified", "dropped")); tui.Strip(got) != "▰ 1/1" {
		t.Errorf("dropped skipped: Strip = %q, want %q", tui.Strip(got), "▰ 1/1")
	}
	if got := taskBar(nil); got != "-" {
		t.Errorf("nil = %q, want %q", got, "-")
	}
	if got := taskBar(ts("dropped")); got != "-" {
		t.Errorf("all dropped = %q, want %q", got, "-")
	}
	if got, want := taskBar(ts("todo", "todo", "todo", "todo", "todo", "todo", "todo", "todo", "todo", "todo", "todo")), "0/11"; tui.Strip(got) != want {
		t.Errorf("11 tasks Strip = %q, want %q", tui.Strip(got), want)
	}
}

func TestStKind(t *testing.T) {
	withStyled(t, false)
	if got := stKind("feat"); got != "feat" {
		t.Errorf("plain = %q, want %q", got, "feat")
	}
	withStyled(t, true)
	for kind, code := range map[string]string{
		"feat": "\x1b[36m", "fix": "\x1b[31m", "perf": "\x1b[35m",
		"refactor": "\x1b[34m", "docs": "\x1b[90m",
	} {
		if got := stKind(kind); !strings.Contains(got, code) {
			t.Errorf("stKind(%q) = %q, want to contain %q", kind, got, code)
		}
	}
}
