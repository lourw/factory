package factory

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// factoryBinDir holds a temp dir with a freshly built `factory` binary, built
// once per test process so in-process cmdRun tests can put it on PATH.
var (
	factoryBinDir  string
	factoryBinErr  string
	factoryBinOnce sync.Once
)

func TestMain(m *testing.M) {
	code := m.Run()
	if factoryBinDir != "" {
		os.RemoveAll(factoryBinDir)
	}
	os.Exit(code)
}

func factoryBin(t *testing.T) string {
	t.Helper()
	factoryBinOnce.Do(func() {
		dir, err := os.MkdirTemp("", "factory-bin-")
		if err != nil {
			factoryBinErr = err.Error()
			return
		}
		cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "factory"), "./cmd/factory")
		cmd.Dir = "../.."
		if out, err := cmd.CombinedOutput(); err != nil {
			factoryBinErr = fmt.Sprintf("%v: %s", err, out)
			return
		}
		factoryBinDir = dir
	})
	if factoryBinErr != "" {
		t.Skipf("can't build factory: %s", factoryBinErr)
	}
	return factoryBinDir
}

// newRunRepo makes a temp git repo with a factory store, a trivial gate, and
// FACTORY_AGENT_CMD pointing at the e2e stub agent with the built binary on
// PATH, mirroring test/e2e/run.sh's setup. The repo is the test's cwd.
func newRunRepo(t *testing.T) *Store {
	t.Helper()
	if testing.Short() {
		t.Skip("in-process run test skipped under -short")
	}
	bin := factoryBin(t)
	stub, _ := filepath.Abs("../../test/e2e/stub-agent.sh")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("OPENCODE_CONFIG_DIR", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	t.Setenv("FACTORY_AGENT_CMD", stub+" {agent} {title} {message}")
	s := newTestStore(t)
	git := func(args ...string) {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", s.root}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "user.email", "t@t")
	git("config", "user.name", "t")
	if err := os.WriteFile(filepath.Join(s.root, "base.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-qm", "init")
	ensureExclude(s.root)
	s.setCfg("plan_backlog", "off")
	s.exec("INSERT INTO gate(name,cmd,ord,known_failing) VALUES('test','true',0,0)")
	t.Chdir(s.root)
	return s
}

// readyFeature adds a feat item with a spec and ntasks packeted tasks and
// marks it ready.
func readyFeature(t *testing.T, s *Store, title string, ntasks int) Item {
	t.Helper()
	it := addItem(s, title)
	s.exec("UPDATE items SET kind='feat', scope='core' WHERE id=?", it.ID)
	s.putDoc("spec", "## Problem\nx\n\n## Acceptance criteria\n- **AC1**: works\n", it.ID, 0)
	for n := 1; n <= ntasks; n++ {
		if n == 1 {
			s.exec("INSERT INTO tasks(item_id,n,title,covers) VALUES(?,?,?,?)", it.ID, n, "task", "AC1")
		} else {
			s.exec("INSERT INTO tasks(item_id,n,title,deps) VALUES(?,?,?,?)", it.ID, n, "task", fmt.Sprintf("T%d", n-1))
		}
		s.putDoc("task", "## Goal\npacket\n", it.ID, n)
	}
	s.setStatus(s.item(strconv.Itoa(it.ID)), "ready", "")
	return s.item(strconv.Itoa(it.ID))
}

func TestRunRepoHelper(t *testing.T) {
	s := newRunRepo(t)
	it := readyFeature(t, s, "Smoke", 2)
	if probs := readyProblems(s, it); len(probs) != 0 {
		t.Fatalf("readyProblems: %v", probs)
	}
	out, err := exec.Command("factory", "show", strconv.Itoa(it.ID)).CombinedOutput()
	if err != nil {
		t.Fatalf("factory show: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Smoke") {
		t.Fatalf("show output missing title: %s", out)
	}
}
