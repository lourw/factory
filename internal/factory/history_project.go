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

// historyImportProject is the inverse of historyWriteProject: it loads
// project setup from <root>/.factory/history/_project/ without overwriting
// anything already set locally.
func historyImportProject(s *Store, root string) (changed []string, err error) {
	d := filepath.Join(root, ".factory", "history", "_project")
	if _, err := os.Stat(d); os.IsNotExist(err) {
		return nil, nil
	}
	for _, kind := range []string{"map", "lessons"} {
		b, err := os.ReadFile(filepath.Join(d, kind+".md"))
		if err != nil || s.getDoc(kind, 0, 0) != "" {
			continue
		}
		if err := s.putDocErr(kind, string(b), 0, 0); err != nil {
			return changed, err
		}
		changed = append(changed, kind)
	}
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM gate").Scan(&n); err != nil {
		return changed, err
	}
	if b, err := os.ReadFile(filepath.Join(d, "gate.json")); err == nil && n == 0 {
		var gates []historyGate
		if json.Unmarshal(b, &gates) == nil && len(gates) > 0 {
			for _, g := range gates {
				kf := 0
				if g.KnownFailing {
					kf = 1
				}
				if _, err := s.execErr(`INSERT INTO gate(name,cmd,ord,known_failing) VALUES(?,?,?,?)
				        ON CONFLICT(name) DO UPDATE SET cmd=excluded.cmd, known_failing=excluded.known_failing`, g.Name, g.Cmd, g.Ord, kf); err != nil {
					return changed, err
				}
			}
			changed = append(changed, "gate")
		}
	}
	if b, err := os.ReadFile(filepath.Join(d, "config.json")); err == nil {
		var cfg map[string]string
		if json.Unmarshal(b, &cfg) == nil {
			for _, k := range historyConfigKeys() {
				if v := cfg[k]; v != "" && s.cfg(k, "") == "" {
					if err := s.setCfgErr(k, v); err != nil {
						return changed, err
					}
					changed = append(changed, "config:"+k)
				}
			}
		}
	}
	return changed, nil
}
