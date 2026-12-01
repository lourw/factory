package store

import "database/sql"

// Tx runs fn inside a transaction, committing on success and rolling back on
// error; it returns the first error.
func (s *Store) Tx(fn func(tx *sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// HasItem reports whether an item with this id already exists.
func (s *Store) HasItem(id int) (bool, error) {
	var one int
	if err := s.db.QueryRow("SELECT 1 FROM items WHERE id=?", id).Scan(&one); err != nil {
		return false, err
	}
	return true, nil
}

// HistoryRunTotals sums an item's agent runs for history export. Input is
// sum(input_tokens) only — cache columns are excluded, matching the original
// export query (RunTotals, which includes them, is for stats output).
func (s *Store) HistoryRunTotals(itemID int) (runs int, cost, secs float64, input, output int, err error) {
	err = s.db.QueryRow("SELECT count(*), COALESCE(sum(cost_usd),0), COALESCE(sum(secs),0), COALESCE(sum(input_tokens),0), COALESCE(sum(output_tokens),0) FROM agent_runs WHERE item_id=?", itemID).
		Scan(&runs, &cost, &secs, &input, &output)
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}
	return runs, cost, secs, input, output, nil
}

// EventsAll returns the item's events in insertion order.
func (s *Store) EventsAll(itemID int) ([]EventLog, error) {
	rows, err := s.db.Query("SELECT COALESCE(ts,0), COALESCE(task_n,0), COALESCE(kind,''), COALESCE(msg,'') FROM events WHERE item_id=? ORDER BY id", itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EventLog
	for rows.Next() {
		var e EventLog
		if err := rows.Scan(&e.TS, &e.N, &e.Kind, &e.Msg); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// DocBody is one docs row with its body.
type DocBody struct {
	N    int
	Kind string
	Body string
}

// DocsAll returns the item's docs with bodies (ORDER BY task_n, kind).
func (s *Store) DocsAll(itemID int) ([]DocBody, error) {
	rows, err := s.db.Query("SELECT COALESCE(task_n,0), COALESCE(kind,''), COALESCE(body,'') FROM docs WHERE item_id=? ORDER BY task_n, kind", itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DocBody
	for rows.Next() {
		var d DocBody
		if err := rows.Scan(&d.N, &d.Kind, &d.Body); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// GateRowFull is one gate row including its ord.
type GateRowFull struct {
	Name         string
	Cmd          string
	Ord          int
	KnownFailing bool
}

// GateRowsFull returns every gate row with ord (ORDER BY ord, name).
func (s *Store) GateRowsFull() ([]GateRowFull, error) {
	rows, err := s.db.Query("SELECT name, cmd, ord, known_failing FROM gate ORDER BY ord, name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GateRowFull
	for rows.Next() {
		var g GateRowFull
		var kf int
		if err := rows.Scan(&g.Name, &g.Cmd, &g.Ord, &kf); err != nil {
			return nil, err
		}
		g.KnownFailing = kf != 0
		out = append(out, g)
	}
	return out, rows.Err()
}

// GateCount returns the number of gate rows.
func (s *Store) GateCount() (int, error) {
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM gate").Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}
