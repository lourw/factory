package factory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// historyConfigKeys are config keys shared through history (machine-local paths excluded).
func historyConfigKeys() []string {
	var keys []string
	for k := range configKeys {
		if k == "worktree_root" || k == "cache_dir" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type historyGate struct {
	Name         string `json:"name"`
	Cmd          string `json:"cmd"`
	Ord          int    `json:"ord"`
	KnownFailing bool   `json:"known_failing"`
}

// historyWriteProject exports project-level setup (map, lessons, gate, config)
// to <dir>/.factory/history/_project/.
func historyWriteProject(s *Store, dir string) error {
	d := filepath.Join(dir, ".factory", "history", "_project")
	if err := os.RemoveAll(d); err != nil {
		return err
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	for _, kind := range []string{"map", "lessons"} {
		if body := s.getDoc(kind, 0, 0); body != "" {
			if err := os.WriteFile(filepath.Join(d, kind+".md"), []byte(body), 0o644); err != nil {
				return err
			}
		}
	}
	rows, err := s.db.Query("SELECT name, cmd, ord, known_failing FROM gate ORDER BY ord, name")
	if err != nil {
		return err
	}
	gates := []historyGate{}
	for rows.Next() {
		var g historyGate
		var kf int
		if err := rows.Scan(&g.Name, &g.Cmd, &g.Ord, &kf); err != nil {
			rows.Close()
			return err
		}
		g.KnownFailing = kf != 0
		gates = append(gates, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	cfg := map[string]string{}
	for _, k := range historyConfigKeys() {
		if v := s.cfg(k, ""); v != "" {
			cfg[k] = v
		}
	}
	for name, v := range map[string]any{"gate.json": gates, "config.json": cfg} {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(d, name), append(b, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}
