package factory

import (
	"fmt"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------- jobs

func (r *runner) refreshJob(it Item, t Task, key string) {
	out, alive := r.agent("factory-overseer", it, fmt.Sprintf("refresh T%d", t.N), fmt.Sprintf("refresh %d T%d", it.ID, t.N), featureWorktree(r.s, it))
	if !alive {
		return
	}
	r.markRefreshed(key)
	if d := firstWord(out["DECISION"]); d == "park" || d == "needs-human" {
		r.block(r.reload(it), t, fmt.Sprintf("T%d refresh: %s", t.N, orDash(out["REASON"])))
		return
	}
	r.log("%s T%d packet refreshed", tag(it), t.N)
}

func (r *runner) planJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "plan", fmt.Sprintf("plan %d", it.ID), featureWorktree(r.s, it))
	if !alive {
		return
	}
	it = r.reload(it)
	if d := firstWord(out["DECISION"]); d == "park" || d == "needs-human" {
		reason := "plan: " + orDash(out["REASON"])
		r.s.needsYou(it, reason)
		r.log("%s needs you: %s", tag(it), reason)
		return
	}
	var missing []string
	for _, t := range r.s.tasks(it) {
		if t.Status == "todo" && r.s.getDoc("task", it.ID, t.N) == "" {
			missing = append(missing, fmt.Sprintf("T%d", t.N))
		}
	}
	if len(missing) > 0 {
		reason := "planner left tasks without packets: " + strings.Join(missing, ", ")
		r.s.needsYou(it, reason)
		r.log("%s needs you: %s", tag(it), reason)
		return
	}
	r.log("%s planned (%d tasks)", tag(it), len(r.s.tasks(it)))
}

// decidedLines returns every DECIDED: line of a spec body, trimmed and without its leading "- ".
func decidedLines(spec string) []string {
	var out []string
	for _, l := range strings.Split(spec, "\n") {
		l = strings.TrimSpace(l)
		if !strings.Contains(l, "DECIDED:") {
			continue
		}
		out = append(out, strings.TrimSpace(strings.TrimPrefix(l, "- ")))
	}
	return out
}

// groomJob asks the overseer to plan a backlog item. It becomes ready only if the overseer says so
// and readyProblems agrees. If the overseer says ready but readyProblems fails, the first such
// failure records a groom-rejected event and leaves the item groomable so the next run retries it
// with the problems in its brief; a second failure sets a planner note so later runs stop retrying.
func (r *runner) groomJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "plan backlog", fmt.Sprintf("groom %d", it.ID), r.factoryWT)
	if !alive {
		return
	}
	it = r.reload(it)
	pr := readyProblems(r.s, it)
	if firstWord(out["DECISION"]) == "ready" && len(pr) == 0 {
		r.s.setStatus(it, "ready", "planned by overseer")
		r.mu.Lock()
		r.planned = append(r.planned, fid(it.ID)+" "+it.Title)
		for _, l := range decidedLines(r.s.getDoc("spec", it.ID, 0)) {
			r.decided = append(r.decided, fid(it.ID)+": "+l)
		}
		r.mu.Unlock()
		r.log("%s planned and ready (%d tasks)", tag(it), len(r.s.tasks(it)))
		return
	}
	if firstWord(out["DECISION"]) == "ready" && len(pr) > 0 {
		if _, n := r.s.lastEvent(it.ID, "groom-rejected"); n == 0 {
			r.s.event(it.ID, "groom-rejected", strings.Join(pr, "; "), 0)
			r.log("%s plan incomplete, retrying next run: %s", tag(it), strings.Join(pr, "; "))
			return
		}
	}
	note := "planner: " + orDash(out["REASON"])
	if len(pr) > 0 {
		note += "; " + strings.Join(pr, "; ")
	}
	r.s.exec("UPDATE items SET park_reason=? WHERE id=?", note, it.ID)
	r.log("%s needs you: %s", tag(it), note)
}

// retroJob asks the overseer to refresh the code map and lessons. "unchanged" bumps the map's
// timestamp so the map stops counting as stale.
func (r *runner) retroJob() {
	out, alive := r.agent("factory-overseer", retroItem, "retro", "retro", r.factoryWT)
	if !alive {
		return
	}
	d := firstWord(out["DECISION"])
	if d == "unchanged" {
		r.s.exec("UPDATE docs SET updated=? WHERE item_id=0 AND task_n=0 AND kind='map'", now())
	}
	r.log("%s map %s: %s", tag(retroItem), orDash(d), orDash(out["REASON"]))
}

func (r *runner) buildJob(it Item, t Task, fix bool) {
	wt := featureWorktree(r.s, it)
	args := fmt.Sprintf("build %d T%d", it.ID, t.N)
	label := fmt.Sprintf("build T%d", t.N)
	if fix {
		r.s.exec("UPDATE tasks SET fixes=fixes+1 WHERE item_id=? AND n=?", it.ID, t.N)
		args += " --fix"
		label = fmt.Sprintf("fix T%d", t.N)
	}
	start := now()
	out, alive := r.agent("factory-builder", it, label, args, wt)
	if !alive {
		return
	}
	if r.changedDuring(it, t.N, start, label) {
		gitRun(wt, "reset", "-q", "--hard", "HEAD")
		gitRun(wt, "clean", "-fdq")
		return
	}
	t = r.s.task(it, strconv.Itoa(t.N))
	if firstWord(out["STATUS"]) != "" {
		r.agentAnswered(it, label)
	}
	switch firstWord(out["STATUS"]) {
	case "done":
	case "blocked", "failed":
		r.block(it, t, fmt.Sprintf("builder %s: %s", firstWord(out["STATUS"]), orDash(out["NOTE"])))
		return
	default:
		if st, _ := gitRun(wt, "status", "--short"); st != "" {
			stat, _ := gitRun(wt, "diff", "--stat")
			r.log("%s %s: no STATUS, work left in worktree → continue", tag(it), label)
			r.failRound(it, t, "previous attempt ran out of budget before finishing (no STATUS block); "+
				"continue from the uncommitted changes, don't restart.\n\ngit status --short:\n"+st+
				"\n\ngit diff --stat:\n"+orDash(stat)+"\n\nlast output:\n"+out["_tail"], true)
			return
		}
		if r.agentDied(it, label) {
			return
		}
		r.block(it, t, "builder returned no STATUS block (see .factory/logs/jobs)")
		return
	}
	ok, summary := runGate(r.s, wt, it.ID, t.N, nil)
	if !ok {
		r.log("%s %s: gate FAIL after build", tag(it), label)
		r.failRound(it, t, "gate failed after the builder finished:\n"+summary, true)
		return
	}
	subject := fmt.Sprintf("%s: T%d %s", kindScope(it), t.N, t.Title)
	if fix {
		subject += fmt.Sprintf(" (fix %d)", t.Fixes)
	}
	gitRun(wt, "add", "-A")
	if o, ok := gitRun(wt, "commit", "-q", "--allow-empty", "--no-verify", "-m", subject); !ok {
		r.block(it, t, "commit failed: "+firstLine(o))
		return
	}
	sha, _ := gitRun(wt, "rev-parse", "HEAD")
	stat, _ := gitRun(wt, "diff", "--shortstat", "HEAD~1", "HEAD")
	r.s.exec("UPDATE tasks SET status='built', sha=?, note=?, updated=? WHERE item_id=? AND n=?", sha, out["NOTE"], now(), it.ID, t.N)
	r.s.event(it.ID, "commit", strings.TrimSpace(sha[:8]+" "+stat), t.N)
	r.log("%s %s → done, gate PASS, committed %s %s", tag(it), label, sha[:8], stat)
}

// changedDuring reports whether task n's job result must be discarded: the task was reset to
// todo (packet rewritten) after the job started, or a re-run reset of the worktree is pending.
func (r *runner) changedDuring(it Item, n int, start float64, label string) bool {
	t := r.s.task(it, strconv.Itoa(n))
	if (t.Updated > start && t.Status == "todo") || r.s.rerunFrom(it.ID) != "" {
		r.log("%s %s: task changed during job; result discarded", tag(it), label)
		return true
	}
	return false
}

func (r *runner) verifyJob(it Item, t Task) {
	start := now()
	label := fmt.Sprintf("verify T%d", t.N)
	out, alive := r.agent("factory-verifier", it, label,
		fmt.Sprintf("verify %d T%d --tests", it.ID, t.N), featureWorktree(r.s, it))
	if !alive || r.changedDuring(it, t.N, start, label) {
		return
	}
	if out["VERDICT"] == "" {
		if r.agentDied(it, label) {
			return // task stays built; nextAction verifies it again
		}
	} else {
		r.agentAnswered(it, label)
	}
	t = r.s.task(it, strconv.Itoa(t.N))
	if strings.ToUpper(firstWord(out["VERDICT"])) == "PASS" {
		r.s.exec("UPDATE tasks SET status='verified', updated=? WHERE item_id=? AND n=?", now(), it.ID, t.N)
		r.s.event(it.ID, "task", "verified", t.N)
		r.s.refreshItemStatus(it.ID)
		r.log("%s verify T%d → PASS", tag(it), t.N)
		return
	}
	reason := out["TOP"]
	if out["VERDICT"] == "" {
		reason = "verifier returned no VERDICT block"
	}
	r.log("%s verify T%d → FAIL: %s", tag(it), t.N, orDash(reason))
	r.failRound(it, t, orDash(reason), r.s.getDoc("verify", it.ID, t.N) == "")
}

// failRound records a failed attempt: back to the builder in fix mode, or blocked after 2 fix rounds.
func (r *runner) failRound(it Item, t Task, findings string, writeDoc bool) {
	if writeDoc {
		r.s.putDoc("verify", "Verdict: FAIL\n\n## Findings\n- [blocking] "+findings, it.ID, t.N)
	}
	if t.Fixes >= 2 {
		r.block(it, t, fmt.Sprintf("still failing after %d fix rounds: %s", t.Fixes, firstLine(findings)))
		return
	}
	r.s.exec("UPDATE tasks SET status='failed', note=?, updated=? WHERE item_id=? AND n=?", firstLine(findings), now(), it.ID, t.N)
	r.s.event(it.ID, "task", "failed: "+firstLine(findings), t.N)
}

// block marks a task blocked; nextAction then schedules a rescope (or needs-you).
func (r *runner) block(it Item, t Task, reason string) {
	r.s.exec("UPDATE tasks SET status='blocked', note=?, updated=? WHERE item_id=? AND n=?", reason, now(), it.ID, t.N)
	r.s.event(it.ID, "task", "blocked: "+reason, t.N)
	r.log("%s T%d blocked: %s", tag(it), t.N, reason)
}

// maxRescopes is how many times an item may be sent to the overseer for a rescope
// before it goes back to backlog as "needs you".
const maxRescopes = 2

// rescopeJob asks the overseer to replan an item whose task ran out of retries.
// On a clean rescope the todo tasks get a fresh fix budget; anything else (no
// rescoped DECISION, or a task still blocked) sends the item back to backlog.
func (r *runner) rescopeJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "rescope", fmt.Sprintf("rescope %d", it.ID), featureWorktree(r.s, it))
	if !alive {
		return
	}
	if out["DECISION"] == "" {
		if r.agentDied(it, "rescope") {
			return // retry next tick; the rescope isn't counted yet
		}
	} else {
		r.agentAnswered(it, "rescope")
	}
	r.s.exec("UPDATE items SET rescopes=rescopes+1 WHERE id=?", it.ID)
	it = r.reload(it)
	reason := orDash(out["REASON"])
	still := false
	for _, t := range r.s.tasks(it) {
		if t.Status == "blocked" {
			still = true
			break
		}
	}
	if firstWord(out["DECISION"]) != "rescoped" || still {
		r.s.needsYou(it, "rescope: "+reason)
		r.log("%s needs you: rescope: %s", tag(it), reason)
		return
	}
	r.s.exec("UPDATE tasks SET fixes=0 WHERE item_id=? AND status='todo'", it.ID)
	r.s.event(it.ID, "item", "rescoped: "+reason, 0)
	r.log("%s rescoped (%d/%d): %s", tag(it), it.Rescopes, maxRescopes, reason)
}

func (r *runner) judgeJob(it Item) {
	out, alive := r.agent("factory-overseer", it, "judge", fmt.Sprintf("judge %d", it.ID), featureWorktree(r.s, it))
	if !alive {
		return
	}
	it = r.reload(it)
	if !allVerified(r.s.tasks(it)) {
		r.s.refreshItemStatus(it.ID)
		r.log("%s judge → tasks added; back to building", tag(it))
		return
	}
	reason := orDash(out["REASON"])
	if out["DECISION"] == "" {
		if r.agentDied(it, "judge") {
			return // item stays judging; nextAction schedules the judge again
		}
	} else {
		r.agentAnswered(it, "judge")
	}
	switch firstWord(out["DECISION"]) {
	case "merge":
		r.s.setStatus(it, "merging", "")
		r.log("%s judge → merge", tag(it))
	case "park", "needs-human":
		r.s.needsYou(it, "judge: "+reason)
		r.log("%s needs you: %s", tag(it), "judge: "+reason)
	case "tasks-added":
		r.s.needsYou(it, "judge said tasks-added but added none")
		r.log("%s needs you: judge said tasks-added but added none", tag(it))
	default:
		r.s.needsYou(it, "judge returned no DECISION block")
		r.log("%s needs you: judge returned no DECISION block", tag(it))
	}
}
