package factory

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"

	"factory/internal/tui"
)

func TestRunLogLive(t *testing.T) {
	withStyled(t, true)
	var buf bytes.Buffer
	f, err := os.CreateTemp(t.TempDir(), "run.log")
	if err != nil {
		t.Fatal(err)
	}
	r := &runner{live: tui.NewLive(&buf, 80), logFile: f}
	r.log("x %s", "[001 demo]")
	r.log("%s", tui.Red.S("boom"))
	out := buf.String()
	if !strings.Contains(out, "\x1b[36m[001 demo]") {
		t.Errorf("tag not cyan: %q", out)
	}
	if !strings.Contains(out, "\x1b[90m") {
		t.Errorf("timestamp not gray: %q", out)
	}
	f.Close()
	b, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "\x1b") {
		t.Errorf("log file has escape codes: %q", s)
	}
	if !strings.Contains(s, "x [001 demo]\n") {
		t.Errorf("log file missing tag line: %q", s)
	}
	if !strings.HasSuffix(s, " boom\n") {
		t.Errorf("log file missing boom line: %q", s)
	}
}

func TestRunLogPlain(t *testing.T) {
	r := &runner{}
	out := captureStdout(t, func() { r.log("x") })
	if !regexp.MustCompile(`^\d\d:\d\d:\d\d x\n$`).MatchString(out) {
		t.Errorf("plain line = %q", out)
	}
}
