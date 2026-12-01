package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var historyTaskDocRe = regexp.MustCompile(`^T(\d+)-(.+)\.md$`)

// historyImportItems is the inverse of historyWriteItem: it loads every
// <root>/.factory/history/<NNN>-<slug>/ dir into s, skipping ids already present.
func historyImportItems(s *Store, root string) (imported, skipped int, err error) {
	dirs, err := filepath.Glob(filepath.Join(root, ".factory", "history", "[0-9]*"))
	if err != nil {
		return 0, 0, err
	}
	sort.Strings(dirs)
	branch := ""
	for _, idir := range dirs {
		b, err := os.ReadFile(filepath.Join(idir, "item.json"))
		if err != nil {
			return imported, skipped, err
		}
		var h historyItem
		if err := json.Unmarshal(b, &h); err != nil {
			return imported, skipped, fmt.Errorf("%s: %w", idir, err)
		}
		var one int
		if s.db.QueryRow("SELECT 1 FROM items WHERE id=?", h.ID).Scan(&one) == nil {
			skipped++
			continue
		}
		status := "merged"
		if h.Status == "dropped" {
			status = "dropped"
		}
		parked := h.Status == "parked" // parked is gone: import as ready, resuming its tasks below
		if parked {
			status = "ready"
		}
		if branch == "" {
			// mainBranchErr errors when HEAD can't be resolved; only ask inside a git checkout.
			if _, gerr := gitOut(s.root, "symbolic-ref", "--short", "HEAD"); gerr == nil {
				b, merr := mainBranchErr(s)
				if merr != nil {
					return imported, skipped, merr
				}
				branch = b
			}
		}
		sha := ""
		if branch != "" {
			sha, _ = gitOut(root, "log", "-1", "--format=%H", "--grep=^Factory-Item: "+strconv.Itoa(h.ID)+"$", branch)
		}
		tx, err := s.db.Begin()
		if err != nil {
			return imported, skipped, err
		}
		txExec := func(q string, args ...any) {
			if err == nil {
				_, err = tx.Exec(q, args...)
			}
		}
		reason := h.ParkReason
		if parked {
			reason = ""
		}
		txExec(`INSERT INTO items(id,slug,title,kind,scope,priority,status,base,created,updated,park_reason,merged_sha)
		      VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, h.ID, h.Slug, h.Title, h.Kind, h.Scope, h.Priority, status, h.Base,
			h.Created, h.Updated, reason, sha)
		for _, t := range h.Tasks {
			tStatus, fixes, note := t.Status, t.Fixes, t.Note
			if parked && (tStatus == "blocked" || tStatus == "failed") {
				tStatus, fixes, note = "todo", 0, ""
			}
			txExec(`INSERT INTO tasks(item_id,n,title,covers,deps,status,sha,fixes,note,updated) VALUES(?,?,?,?,?,?,?,?,?,?)`,
				h.ID, t.N, t.Title, t.Covers, t.Deps, tStatus, t.Sha, fixes, note, h.Updated)
		}
		for _, e := range h.Events {
			txExec("INSERT INTO events(ts,item_id,task_n,kind,msg) VALUES(?,?,?,?,?)", e.TS, h.ID, e.Task, e.Kind, e.Msg)
		}
		if u := h.Usage; u.Runs > 0 {
			txExec(`INSERT INTO agent_runs(ts,item_id,label,agent,secs,cost_usd,input_tokens,output_tokens) VALUES(?,?,?,?,?,?,?,?)`,
				h.Updated, h.ID, "imported", "history", u.Secs, u.CostUSD, u.InputTokens, u.OutputTokens)
		}
		mds, _ := filepath.Glob(filepath.Join(idir, "*.md"))
		sort.Strings(mds)
		for _, p := range mds {
			body, rerr := os.ReadFile(p)
			if rerr != nil {
				err = rerr
				break
			}
			name, n, kind := filepath.Base(p), 0, ""
			if m := historyTaskDocRe.FindStringSubmatch(name); m != nil {
				n, _ = strconv.Atoi(m[1])
				kind = m[2]
			} else {
				kind = strings.TrimSuffix(name, ".md")
			}
			txExec(`INSERT INTO docs(item_id,task_n,kind,body,updated) VALUES(?,?,?,?,?)
			      ON CONFLICT(item_id,task_n,kind) DO UPDATE SET body=excluded.body, updated=excluded.updated`,
				h.ID, n, kind, string(body), now())
		}
		if err != nil {
			tx.Rollback()
			return imported, skipped, fmt.Errorf("%s: %w", idir, err)
		}
		if err := tx.Commit(); err != nil {
			return imported, skipped, err
		}
		imported++
	}
	return imported, skipped, nil
}

type historyTask struct {
	N      int    `json:"n"`
	Title  string `json:"title"`
	Covers string `json:"covers"`
	Deps   string `json:"deps"`
	Status string `json:"status"`
	Sha    string `json:"sha,omitempty"`
	Note   string `json:"note,omitempty"`
	Fixes  int    `json:"fixes"`
}

type historyUsage struct {
	Runs         int     `json:"runs"`
	CostUSD      float64 `json:"cost_usd"`
	Secs         float64 `json:"secs"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
}

type historyEvent struct {
	TS   float64 `json:"ts"`
	Task int     `json:"task,omitempty"`
	Kind string  `json:"kind"`
	Msg  string  `json:"msg"`
}

type historyItem struct {
	Version    int            `json:"version"`
	ID         int            `json:"id"`
	Slug       string         `json:"slug"`
	Title      string         `json:"title"`
	Kind       string         `json:"kind"`
	Scope      string         `json:"scope"`
	Priority   int            `json:"priority"`
	Status     string         `json:"status"`
	ParkReason string         `json:"park_reason"`
	Base       string         `json:"base"`
	Created    float64        `json:"created"`
	Updated    float64        `json:"updated"`
	Tasks      []historyTask  `json:"tasks"`
	Usage      historyUsage   `json:"usage"`
	Events     []historyEvent `json:"events"`
}

const historyMsgMax = 300

func historyItemDir(dir string, it Item) string {
	return filepath.Join(dir, ".factory", "history", fid(it.ID)+"-"+it.Slug)
}

// historyWriteItem serializes one item (header, tasks, usage, events, docs)
// into historyItemDir, replacing whatever an earlier write left there.
func historyWriteItem(s *Store, it Item, dir string) error {
	h := historyItem{Version: 1, ID: it.ID, Slug: it.Slug, Title: it.Title, Kind: it.Kind, Scope: it.Scope,
		Priority: it.Priority, Status: it.Status, ParkReason: it.ParkReason, Base: it.Base,
		Created: it.Created, Updated: it.Updated, Tasks: []historyTask{}, Events: []historyEvent{}}
	ts, err := s.tasksErr(it)
	if err != nil {
		return err
	}
	for _, t := range ts {
		h.Tasks = append(h.Tasks, historyTask{N: t.N, Title: t.Title, Covers: t.Covers, Deps: t.Deps,
			Status: t.Status, Sha: t.Sha, Note: t.Note, Fixes: t.Fixes})
	}
	u := &h.Usage
	if err := s.db.QueryRow("SELECT count(*), COALESCE(sum(cost_usd),0), COALESCE(sum(secs),0), COALESCE(sum(input_tokens),0), COALESCE(sum(output_tokens),0) FROM agent_runs WHERE item_id=?", it.ID).
		Scan(&u.Runs, &u.CostUSD, &u.Secs, &u.InputTokens, &u.OutputTokens); err != nil {
		return err
	}
	rows, err := s.db.Query("SELECT COALESCE(ts,0), COALESCE(task_n,0), COALESCE(kind,''), COALESCE(msg,'') FROM events WHERE item_id=? ORDER BY id", it.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var e historyEvent
		if err := rows.Scan(&e.TS, &e.Task, &e.Kind, &e.Msg); err != nil {
			rows.Close()
			return err
		}
		if len(e.Msg) > historyMsgMax {
			e.Msg = e.Msg[:historyMsgMax]
		}
		h.Events = append(h.Events, e)
	}
	rows.Close()

	idir := historyItemDir(dir, it)
	if err := os.RemoveAll(idir); err != nil {
		return err
	}
	if err := os.MkdirAll(idir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(idir, "item.json"), append(b, '\n'), 0o644); err != nil {
		return err
	}
	docs, err := s.db.Query("SELECT COALESCE(task_n,0), COALESCE(kind,''), COALESCE(body,'') FROM docs WHERE item_id=? ORDER BY task_n, kind", it.ID)
	if err != nil {
		return err
	}
	defer docs.Close()
	for docs.Next() {
		var n int
		var kind, body string
		if err := docs.Scan(&n, &kind, &body); err != nil {
			return err
		}
		name := kind + ".md"
		if n != 0 {
			name = fmt.Sprintf("T%d-%s.md", n, kind)
		}
		if !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		if err := os.WriteFile(filepath.Join(idir, name), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return docs.Err()
}
