package factory

import (
	"os"
	"strings"
	"testing"
)

// TestFactoryGitHelpersDelegate guards the layering: internal/factory must not
// start git processes itself; its helpers delegate to internal/gitx.
func TestFactoryGitHelpersDelegate(t *testing.T) {
	for _, f := range []string{"git.go", "store.go"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if strings.Contains(string(b), `exec.Command("git"`) {
			t.Errorf("%s starts git processes itself; delegate to internal/gitx", f)
		}
	}
}

// TestOnlyStoreGoTouchesDB guards the layering: only store.go may reach for the
// database handle; every other file goes through internal/store methods.
// Test files are exempt: fixtures may poke the DB directly.
func TestOnlyStoreGoTouchesDB(t *testing.T) {
	des, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, de := range des {
		f := de.Name()
		if !strings.HasSuffix(f, ".go") || f == "store.go" || strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if strings.Contains(string(b), "s.db") {
			t.Errorf("%s references s.db; only store.go may touch the DB directly", f)
		}
	}
}

// TestStoreGoHasNoGitOrUI guards the layering: store.go only writes rows. Git calls
// live in git.go, UI copy in ui.go.
func TestStoreGoHasNoGitOrUI(t *testing.T) {
	b, err := os.ReadFile("store.go")
	if err != nil {
		t.Fatalf("read store.go: %v", err)
	}
	for _, want := range []string{"gitx.", "gitOut(", "gitRun(", "findRoot(", "featureWorktree(", "parkWorktree(", "mainBranch", "nextStep", "exec.Command"} {
		if strings.Contains(string(b), want) {
			t.Errorf("store.go contains %q; git calls belong in git.go, UI copy in ui.go", want)
		}
	}
}

// TestNoItemTaskForwarders guards the layering: internal/factory must not keep
// forwarder methods for the embedded store's item/task lookups and event and
// status writes; callers use the embedded Item/Items/ItemsWithStatus/Task/Tasks/
// Event/SetStatus directly.
func TestNoItemTaskForwarders(t *testing.T) {
	des, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, de := range des {
		f := de.Name()
		if !strings.HasSuffix(f, ".go") || strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		for _, want := range []string{
			"func (s *Store) itemErr(",
			"func (s *Store) itemsErr(",
			"func (s *Store) itemsWithStatusErr(",
			"func (s *Store) taskErr(",
			"func (s *Store) tasksErr(",
			"func (s *Store) eventErr(",
			"func (s *Store) setStatusErr(",
			"func (s *Store) setMetaErr(",
			"func (s *Store) putDocErr(",
			"func (s *Store) execErr(",
		} {
			if strings.Contains(string(b), want) {
				t.Errorf("%s defines forwarder %q; call the embedded store method directly", f, want)
			}
		}
	}
}

// TestMetaGetDocDelegate guards the layering: store.go's meta and getDoc are thin
// adapters over store.Meta/store.GetDoc; the raw queries must not appear in
// internal/factory/store.go.
func TestMetaGetDocDelegate(t *testing.T) {
	b, err := os.ReadFile("store.go")
	if err != nil {
		t.Fatalf("read store.go: %v", err)
	}
	for _, want := range []string{"SELECT value FROM meta", "SELECT body FROM docs"} {
		if strings.Contains(string(b), want) {
			t.Errorf("store.go contains %q; meta/getDoc must delegate to store.Meta/store.GetDoc", want)
		}
	}
}

// TestNoJobForwarders guards the layering: internal/factory must not keep
// forwarder methods for the embedded store's agent-session and running-job rows;
// callers use the embedded AddAgentSession/RemoveAgentSession/AgentSessions/
// AddRunningJob/RemoveRunningJob/RunningJobs/ClearRunningJobs directly.
func TestNoJobForwarders(t *testing.T) {
	des, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, de := range des {
		f := de.Name()
		if !strings.HasSuffix(f, ".go") || strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		for _, want := range []string{
			"func (s *Store) addAgentSessionErr(",
			"func (s *Store) removeAgentSessionErr(",
			"func (s *Store) agentSessionsErr(",
			"func (s *Store) addRunningJobErr(",
			"func (s *Store) removeRunningJobErr(",
			"func (s *Store) runningJobsErr(",
			"func (s *Store) clearRunningJobsErr(",
		} {
			if strings.Contains(string(b), want) {
				t.Errorf("%s defines forwarder %q; call the embedded store method directly", f, want)
			}
		}
	}
}
