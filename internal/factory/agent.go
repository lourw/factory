package factory

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const defaultAgentCmd = "opencode run --agent {agent} --auto --archived --session {session} --title {title} {message}"

// newSessionID returns a fresh opencode session id: "ses_" plus 26 random alphanumerics.
func newSessionID() string {
	const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	b := make([]byte, 26)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			panic(err)
		}
		b[i] = chars[n.Int64()]
	}
	return "ses_" + string(b)
}

// ---------------------------------------------------------------- agents

var returnRe = regexp.MustCompile(`^[\s>*_` + "`" + `-]*(STATUS|TASK|NOTE|VERDICT|BLOCKING|TOP|DECISION|REASON)[*_` + "`" + `]*\s*:[*_` + "`" + `]*\s*(.*?)[\s*_` + "`" + `]*$`)

// parseReturn extracts the agent's return block (last occurrence of each key wins).
func parseReturn(out string) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if g := returnRe.FindStringSubmatch(l); g != nil {
			m[g[1]] = strings.TrimSpace(g[2])
		}
	}
	return m
}

func firstWord(s string) string {
	f := strings.Fields(strings.ToLower(s))
	if len(f) == 0 {
		return ""
	}
	return strings.Trim(f[0], ".,;:|")
}

func firstLine(s string) string { l, _, _ := strings.Cut(strings.TrimSpace(s), "\n"); return l }

// agent runs one headless agent process in dir and returns its parsed return block.
// alive is false when the run was killed (state must not be updated).
func (r *runner) agent(name string, it Item, label, briefArgs, dir string) (out map[string]string, alive bool) {
	title := strings.TrimSpace(fmt.Sprintf("factory %s %s", fid(it.ID), label))
	msg := fmt.Sprintf("Run `factory brief %s` and follow it exactly. Finish with the return block it specifies.", briefArgs)
	tmpl, err := r.agentCmdTemplate(name)
	if err != nil {
		r.log("%s %s: can't start agent: %v", tag(it), label, err)
		return map[string]string{}, true
	}
	sid := newSessionID()
	cmdStr := strings.NewReplacer("{agent}", shellQuote(name), "{title}", shellQuote(title),
		"{message}", shellQuote(msg), "{dir}", shellQuote(dir), "{session}", shellQuote(sid)).Replace(tmpl)
	logPath := filepath.Join(r.root, ".factory", "logs", "jobs",
		fmt.Sprintf("%s-%s-%s.log", time.Now().Format("20060102-150405"), fid(it.ID), slugify(label)))
	f, err := os.Create(logPath)
	if err != nil {
		r.log("%s %s: can't create log: %v", tag(it), label, err)
		return map[string]string{}, true
	}
	defer f.Close()
	fmt.Fprintf(f, "$ %s\n(cwd %s)\n\n", cmdStr, dir)
	var buf bytes.Buffer
	cmd := exec.Command("bash", "-c", cmdStr)
	cmd.Dir = dir
	cmd.Stdout = io.MultiWriter(f, &buf)
	cmd.Stderr = f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = append(os.Environ(),
		"PATH="+r.exeDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GIT_EDITOR=true", "GIT_MERGE_AUTOEDIT=no",
		"FACTORY_JOB="+label, "FACTORY_ITEM="+strconv.Itoa(it.ID), "FACTORY_BACKEND="+r.backend)
	if env, err := r.s.envForErr(r.s.ctxFor(dir)); err != nil {
		r.storeErr(it, "agent env", err) // run with no extra env
	} else {
		cmd.Env = append(cmd.Env, env...)
	}
	r.log("%s %s → %s", tag(it), label, name)
	start := time.Now()
	hasSession := strings.Contains(tmpl, "{session}")
	if hasSession {
		if err := r.s.addAgentSessionErr(sid, it.ID, label); err != nil {
			r.log("%s %s: bookkeeping: %v", tag(it), label, err)
		}
	}
	r.mu.Lock()
	err = cmd.Start()
	if err == nil {
		r.procs[cmd] = true
	}
	r.mu.Unlock()
	if err != nil {
		if hasSession {
			if derr := r.s.removeAgentSessionErr(sid); derr != nil {
				r.log("%s %s: bookkeeping: %v", tag(it), label, derr)
			}
		}
		r.log("%s %s: can't start agent: %v", tag(it), label, err)
		return map[string]string{}, true
	}
	jid, err := r.s.addRunningJobErr(it.ID, label, name)
	if err != nil {
		r.log("%s %s: bookkeeping: %v", tag(it), label, err)
	} else {
		defer func() {
			if err := r.s.removeRunningJobErr(jid); err != nil {
				r.log("%s %s: bookkeeping: %v", tag(it), label, err)
			}
		}()
	}
	if hasSession {
		defer r.deleteSession(sid)
	}
	werr := cmd.Wait()
	r.mu.Lock()
	delete(r.procs, cmd)
	r.mu.Unlock()
	if r.killed.Load() {
		return nil, false
	}
	secs := time.Since(start).Seconds()
	text := buf.String()
	claude := r.backend == "claude" && os.Getenv("FACTORY_AGENT_CMD") == ""
	parsed, u, calls := parseAgentOutput(claude, text)
	if parsed != text {
		text = parsed
		fmt.Fprintf(f, "\n--- result ---\n%s\n", text)
	}
	fmt.Fprint(f, formatTools(calls))
	out = parseReturn(text)
	out["_tail"] = lastLines(text, 20)
	model := ""
	if claude {
		model = claudeModel(r.s, name)
	}
	if err := r.s.recordAgentRunErr(it.ID, label, name, model, secs, u, toolCounts(calls)); err != nil {
		r.log("%s %s: bookkeeping: %v", tag(it), label, err)
	}
	if werr != nil {
		fmt.Fprintf(f, "\n[exit: %v]\n", werr)
	}
	fmt.Fprintf(f, "\n[%.0fs]\n", secs)
	return out, true
}

// parseAgentOutput extracts the agent's final text, usage and tool calls.
// Only claude output is JSON; other backends' text is returned unchanged so
// stray JSON-looking lines can't swallow the return block.
func parseAgentOutput(claude bool, out string) (text string, u agentUsage, calls []toolCall) {
	if claude {
		if parsed, u, calls, ok := parseClaudeJSON(out); ok {
			return parsed, u, calls
		}
	}
	return out, u, nil
}

// lastLines returns the last n lines of s.
func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// deleteSession removes the agent session sid (FACTORY_SESSION_DELETE_CMD, default opencode).
// Failures are logged, never returned; an already-missing session is not a failure.
func (r *runner) deleteSession(sid string) {
	tmpl := os.Getenv("FACTORY_SESSION_DELETE_CMD")
	if tmpl == "" {
		tmpl = "opencode session delete {session}"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "-c", strings.ReplaceAll(tmpl, "{session}", shellQuote(sid)))
	cmd.Dir = r.root
	cmd.Env = append(os.Environ(), "PATH="+r.exeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err == nil {
		if rerr := r.s.removeAgentSessionErr(sid); rerr != nil {
			r.log("session cleanup %s: %v", sid, rerr)
		}
		return
	}
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 && strings.Contains(strings.ToLower(string(out)), "not found") {
		if rerr := r.s.removeAgentSessionErr(sid); rerr != nil {
			r.log("session cleanup %s: %v", sid, rerr)
		}
		return
	}
	r.log("session cleanup %s: %v", sid, err)
}

func (r *runner) killAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for c := range r.procs {
		if c.Process != nil {
			syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
		}
	}
}
