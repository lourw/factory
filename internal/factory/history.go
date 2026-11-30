package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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
	for _, t := range s.tasks(it) {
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
