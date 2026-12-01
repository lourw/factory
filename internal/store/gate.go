package store

import "database/sql"

// RecordGateRun stores the result of one gate/setup run; tree is the cache key ("" when uncached).
func (s *Store) RecordGateRun(itemID, n int, name string, ok bool, secs float64, log, tree string) error {
	okInt := 0
	if ok {
		okInt = 1
	}
	_, err := s.db.Exec("INSERT INTO gate_runs(ts,item_id,task_n,name,ok,secs,log,tree) VALUES(?,?,?,?,?,?,?,?)", now(), itemID, n, name, okInt, secs, log, tree)
	return err
}

// GateCachePass reports whether the latest run of name with this (non-empty) key passed.
func (s *Store) GateCachePass(name, key string) (bool, error) {
	var ok int
	err := s.db.QueryRow("SELECT ok FROM gate_runs WHERE name=? AND tree=? AND tree<>'' ORDER BY id DESC LIMIT 1", name, key).Scan(&ok)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return ok == 1, nil
}

// GateCmd returns the command configured for gate entry name; no row → sql.ErrNoRows.
func (s *Store) GateCmd(name string) (string, error) {
	var cmd string
	if err := s.db.QueryRow("SELECT cmd FROM gate WHERE name=?", name).Scan(&cmd); err != nil {
		return "", err
	}
	return cmd, nil
}

// GateEnv lists the raw env:<NAME> rows of the gate table as (name, cmd) pairs in name order;
// the "env:" prefix stays on the name.
func (s *Store) GateEnv() ([][2]string, error) {
	rows, err := s.db.Query("SELECT name, cmd FROM gate WHERE name LIKE 'env:%' ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var kv [][2]string
	for rows.Next() {
		var name, val string
		if err := rows.Scan(&name, &val); err != nil {
			return nil, err
		}
		kv = append(kv, [2]string{name, val})
	}
	return kv, rows.Err()
}

// LastGateRun returns the ok and ts of the latest run of name; no row → zero values, nil error.
func (s *Store) LastGateRun(name string) (ok bool, ts float64, err error) {
	var okInt int
	err = s.db.QueryRow("SELECT ok, ts FROM gate_runs WHERE name=? ORDER BY id DESC LIMIT 1", name).Scan(&okInt, &ts)
	if err == sql.ErrNoRows {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}
	return okInt == 1, ts, nil
}
