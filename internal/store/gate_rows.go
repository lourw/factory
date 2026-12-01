package store

// GateRow is one row of the gate table: entry name, command, known-failing flag.
type GateRow struct {
	Name, Cmd    string
	KnownFailing bool
}

// GateRows returns the whole gate table in run order (ord, then name).
func (s *Store) GateRows() ([]GateRow, error) {
	rows, err := s.db.Query("SELECT name, cmd, known_failing FROM gate ORDER BY ord, name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GateRow
	for rows.Next() {
		var g GateRow
		var kf int
		if err := rows.Scan(&g.Name, &g.Cmd, &kf); err != nil {
			return nil, err
		}
		g.KnownFailing = kf != 0
		out = append(out, g)
	}
	return out, nil
}
