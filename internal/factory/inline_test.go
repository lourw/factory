package factory

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInlineRefs(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	var big strings.Builder
	for i := 0; i < 150; i++ {
		fmt.Fprintf(&big, "// filler %d\n", i)
	}
	src := "package x\n\n// Add adds.\nfunc Add(a, b int) int {\n\tif a > 0 {\n\t\treturn a + b\n\t}\n\treturn b\n}\n\n" +
		"type T struct{}\n\nfunc (t *T) Run() {\n\tAdd(1, 2)\n}\n" + big.String()
	os.WriteFile(filepath.Join(dir, "x.go"), []byte(src), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "init").Run()

	if s, e, ok := resolveRef(dir, packetRef{Path: "x.go", Symbol: "Add"}); !ok || s != 4 || e != 9 {
		t.Fatalf("Add: %d-%d %v", s, e, ok)
	}
	if s, e, ok := resolveRef(dir, packetRef{Path: "x.go", Symbol: "T.Run"}); !ok || s != 13 || e != 15 {
		t.Fatalf("Run: %d-%d %v", s, e, ok)
	}
	if s, e, ok := resolveRef(dir, packetRef{Path: "x.go", Symbol: "T"}); !ok || s != 11 || e != 11 {
		t.Fatalf("T: %d-%d %v", s, e, ok)
	}
	if _, _, ok := resolveRef(dir, packetRef{Path: "x.go"}); ok {
		t.Fatal("bare path should not resolve")
	}

	packet := "## Goal\ng\n## Read first\n- `x.go (Add)`: add\n- `x.go:13-15`: run\n- `x.go`: whole\n- `x.go:20-170`: filler\n## Do\n- d"
	code := codeSection(dir, packet, nil, 400)
	for _, want := range []string{"`x.go:4-9`\n```\nfunc Add(a, b int) int {", "\treturn b\n}\n```", "`x.go:13-15`\n```\nfunc (t *T) Run() {", "// filler 140"} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %q in:\n%s", want, code)
		}
	}
	if strings.Contains(code, "not inlined") || strings.Contains(code, "package x") {
		t.Fatalf("unexpected:\n%s", code)
	}
	small := codeSection(dir, packet, nil, 120)
	if !strings.Contains(small, "`x.go:4-9`") || !strings.Contains(small, "x.go:20-165 (not inlined)") || strings.Contains(small, "filler 1\n") {
		t.Fatalf("opencode budget:\n%s", small)
	}
	if codeSection(dir, "## Read first\n- `x.go`: whole\n", nil, 120) != "" {
		t.Fatal("nothing resolves: want empty")
	}
}

func TestCodeSectionDedupe(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	var src strings.Builder
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&src, "line %d\n", i)
	}
	os.WriteFile(filepath.Join(dir, "y.go"), []byte(src.String()), 0o644)
	os.WriteFile(filepath.Join(dir, "z.go"), []byte(src.String()), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "init").Run()

	packet := "## Read first\n- `y.go:5-15`: a\n- `z.go:1-2`: z\n- `y.go:10-20`: b\n- `y.go:21-22`: adjacent\n- `y.go:30-31`: apart\n"
	code := codeSection(dir, packet, nil, 400)
	if n := strings.Count(code, "line 12\n"); n != 1 {
		t.Fatalf("line 12 inlined %d times:\n%s", n, code)
	}
	a, b, c := strings.Index(code, "`y.go:5-22`"), strings.Index(code, "`y.go:30-31`"), strings.Index(code, "`z.go:1-2`")
	if a < 0 || b < 0 || c < 0 || a > b || b > c {
		t.Fatalf("want y.go:5-22, y.go:30-31, z.go:1-2 in order:\n%s", code)
	}
}

func TestCodeSectionRemapsShiftedRange(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	var big strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&big, "// filler %d\n", i)
	}
	os.WriteFile(filepath.Join(dir, "x.go"), []byte("package x\n\nfunc A() {\n\treturn\n}\n"+big.String()), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "init").Run()
	base, _ := gitOut(dir, "rev-parse", "HEAD")

	var pre strings.Builder
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&pre, "// prepended %d\n", i)
	}
	src, err := os.ReadFile(filepath.Join(dir, "x.go"))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "x.go"), append([]byte(pre.String()), src...), 0o644)
	os.WriteFile(filepath.Join(dir, "y.go"), []byte("package y\n\nfunc B() {}\n"), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "shift").Run()

	// Descriptions name identifiers the windows already contain so the
	// descIdent re-anchor doesn't move them: this test is about remapping.
	packet := "## Read first\n- `x.go:3-5`: A\n- `y.go:1-2`: package\n"
	code := codeSection(dir, packet, map[string]string{"`x.go:3-5`": base, "`y.go:1-2`": base}, 400)
	for _, want := range []string{"`x.go:13-15`", "func A() {"} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %q in:\n%s", want, code)
		}
	}
	if !strings.Contains(code, "`y.go:1-2`") { // y.go didn't exist at base: stays unmapped
		t.Fatalf("y.go should stay unmapped:\n%s", code)
	}
	unmappedPacket := "## Read first\n- `x.go:3-5`: prepended\n"
	if unmapped := codeSection(dir, unmappedPacket, nil, 400); !strings.Contains(unmapped, "`x.go:3-5`") {
		t.Fatalf("nil bases should not remap:\n%s", unmapped)
	}
}

func TestCodeSectionMovedRef(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	var big strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&big, "// filler %d\n", i)
	}
	os.WriteFile(filepath.Join(dir, "x.go"), []byte("package x\n\nfunc A() {\n\treturn\n}\n\nfunc B() {\n\tx := 1\n\t_ = x\n}\n\n"+big.String()), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "init").Run()
	at, _ := gitOut(dir, "rev-parse", "HEAD")

	// Edit a line inside B and insert a line inside A's range.
	os.WriteFile(filepath.Join(dir, "x.go"), []byte("package x\n\nfunc A() {\n\t// note\n\treturn\n}\n\nfunc B() {\n\tx := 2 // edited\n\t_ = x\n}\n\n"+big.String()), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "edit").Run()

	packet := "## Read first\n- `x.go:7-10`: B\n- `x.go:3-5`: nosuch thing\n- `x.go:13-15`: A\n"
	bases := map[string]string{"`x.go:7-10`": at, "`x.go:3-5`": at, "`x.go:13-15`": at}
	code := codeSection(dir, packet, bases, 400)
	// B's edited range re-anchors to B's definition at its HEAD range.
	for _, want := range []string{"`x.go:8-11`\n```\nfunc B() {", "x := 2 // edited\n\t_ = x\n}\n```"} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %q in:\n%s", want, code)
		}
	}
	// The overlapped range whose identifier can't be found is listed as moved.
	if !strings.Contains(code, "- `x.go:3-5` (not inlined: moved)") {
		t.Fatalf("want moved listing in:\n%s", code)
	}
	// Unchanged filler range re-anchors to A's definition.
	for _, want := range []string{"`x.go:3-6`\n```\nfunc A() {"} {
		if !strings.Contains(code, want) {
			t.Fatalf("missing %q in:\n%s", want, code)
		}
	}
}

func TestDescIdent(t *testing.T) {
	for _, tc := range []struct{ packet, raw, want string }{
		{"## Read first\n- `run.go:260-292`: launch (action list)\n## Do\nd", "`run.go:260-292`", "launch"},
		{"- `x.go:1-2`: `agent()` signature", "`x.go:1-2`", "agent"},
		{"- `x.go:1-2`: dryRun (the loop)", "`x.go:1-2`", "dryRun"},
		{"- `x.go:1-2` — T2 handles it", "`x.go:1-2`", "T2"},
		{"- `x.go:1-2`, nothing to see", "`x.go:1-2`", ""},
		{"- `x.go:1-2`\n", "`x.go:1-2`", ""},
		{"no ref here", "`x.go:1-2`", ""},
	} {
		if got := descIdent(tc.packet, tc.raw); got != tc.want {
			t.Errorf("descIdent(%q, %q) = %q, want %q", tc.packet, tc.raw, got, tc.want)
		}
	}
}

func TestDiffSection(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\nfunc A() {}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.go"), []byte("package b\n\nfunc B() {}\nfunc C() {}\n"), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "two").Run()
	sha, _ := gitOut(dir, "rev-parse", "HEAD")

	full := diffSection(dir, sha, 400)
	for _, want := range []string{"diff --git a/a.go b/a.go", "+func A() {}", "diff --git a/b.go b/b.go", "+func C() {}", "```diff"} {
		if !strings.Contains(full, want) {
			t.Fatalf("missing %q in:\n%s", want, full)
		}
	}
	if strings.Contains(full, "not inlined") {
		t.Fatalf("unexpected skip:\n%s", full)
	}
	small := diffSection(dir, sha, 10)
	if !strings.Contains(small, "+func A() {}") || strings.Contains(small, "+func C() {}") || !strings.Contains(small, "- b.go (+4/-0, not inlined)") {
		t.Fatalf("tiny budget:\n%s", small)
	}
	if diffSection(filepath.Join(dir, "nope"), sha, 400) != "" {
		t.Fatal("missing dir: want empty")
	}
}

func TestDiffSectionCollapsesSameHunks(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.email", "t@t"}, {"config", "user.name", "t"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	base := "#!/bin/sh\necho one\necho two\nf1\nf2\nf3\nf4\nf5\nf6\nf7\nf8\nf9\nf10\n"
	for _, name := range []string{"a.sh", "b.sh", "c.sh"} {
		os.WriteFile(filepath.Join(dir, name), []byte(base), 0o644)
	}
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "base").Run()
	changed := strings.Replace(base, "echo two", "echo three", 1)
	for _, name := range []string{"a.sh", "b.sh", "c.sh"} {
		os.WriteFile(filepath.Join(dir, name), []byte(changed), 0o644)
	}
	extra, _ := os.ReadFile(filepath.Join(dir, "c.sh"))
	os.WriteFile(filepath.Join(dir, "c.sh"), append(extra, []byte("echo extra\n")...), 0o644)
	exec.Command("git", "-C", dir, "add", "-A").Run()
	exec.Command("git", "-C", dir, "commit", "-qm", "same edit").Run()
	sha, _ := gitOut(dir, "rev-parse", "HEAD")

	out := diffSection(dir, sha, 400)
	if n := strings.Count(out, "+echo three"); n != 1 {
		t.Fatalf("want exactly 1 \"+echo three\", got %d in:\n%s", n, out)
	}
	if !strings.Contains(out, "# same change in: b.sh, c.sh") {
		t.Fatalf("missing collapse note in:\n%s", out)
	}
	if !strings.Contains(out, "+echo extra") || !strings.Contains(out, "diff --git a/c.sh b/c.sh") {
		t.Fatalf("c.sh unique hunk lost in:\n%s", out)
	}
	if strings.Contains(out, "diff --git a/b.sh") {
		t.Fatalf("b.sh should be fully collapsed:\n%s", out)
	}
}

func TestVerifierPromptDiffHint(t *testing.T) {
	b, err := opencodeFS.ReadFile("agents/factory-verifier.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "`## Diff`") {
		t.Fatal("verifier prompt lacks the ## Diff hint")
	}
}
