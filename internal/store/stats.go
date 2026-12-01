package store

// GateStat aggregates one gate's recent runs.
type GateStat struct {
	Name string
	Runs int
	Pass float64
	Secs float64
}

// AgentStat aggregates one agent's recorded runs.
type AgentStat struct {
	Agent string
	Runs  int
	Cost  float64
	Secs  float64
	In    float64
	Out   float64
}

// MergedAt returns the ts of the item's latest "merged" status event (0 when none).
func (s *Store) MergedAt(itemID int) (float64, error) {
	var d float64
	if err := s.db.QueryRow("SELECT COALESCE(max(ts),0) FROM events WHERE item_id=? AND kind='status' AND msg LIKE 'merged%'", itemID).Scan(&d); err != nil {
		return 0, err
	}
	return d, nil
}

// TaskTotals returns the task count, total fix rounds and number of blocked tasks.
func (s *Store) TaskTotals() (count, fixes, blocked int, err error) {
	if err := s.db.QueryRow("SELECT count(*), COALESCE(sum(fixes),0), COALESCE(sum(status='blocked'),0) FROM tasks").Scan(&count, &fixes, &blocked); err != nil {
		return 0, 0, 0, err
	}
	return count, fixes, blocked, nil
}

// RecentGateStats aggregates the latest limit gate runs grouped by name.
func (s *Store) RecentGateStats(limit int) ([]GateStat, error) {
	rows, err := s.db.Query("SELECT name, count(*), avg(ok), avg(secs) FROM (SELECT * FROM gate_runs ORDER BY id DESC LIMIT ?) GROUP BY name", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GateStat
	for rows.Next() {
		var g GateStat
		if err := rows.Scan(&g.Name, &g.Runs, &g.Pass, &g.Secs); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// AgentRunStats aggregates all agent runs grouped by agent, in agent order.
func (s *Store) AgentRunStats() ([]AgentStat, error) {
	rows, err := s.db.Query(`SELECT agent, count(*), sum(cost_usd), avg(secs),
		avg(input_tokens+cache_read+cache_creation), avg(output_tokens) FROM agent_runs GROUP BY agent ORDER BY agent`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AgentStat
	for rows.Next() {
		var a AgentStat
		if err := rows.Scan(&a.Agent, &a.Runs, &a.Cost, &a.Secs, &a.In, &a.Out); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AgentRunTools lists (agent, tools string) for every recorded agent run.
func (s *Store) AgentRunTools() ([][2]string, error) {
	rows, err := s.db.Query(`SELECT agent, COALESCE(tools,'') FROM agent_runs`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var agent, ts string
		if err := rows.Scan(&agent, &ts); err != nil {
			return nil, err
		}
		out = append(out, [2]string{agent, ts})
	}
	return out, rows.Err()
}

// MergedItemCosts returns each merged item's total agent cost.
func (s *Store) MergedItemCosts() ([]float64, error) {
	rows, err := s.db.Query(`SELECT sum(r.cost_usd) FROM agent_runs r JOIN items i ON i.id=r.item_id
		WHERE i.status='merged' GROUP BY r.item_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []float64
	for rows.Next() {
		var c float64
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// RunTotals sums an item's agent runs; started is COALESCE(min(ts-secs),0).
func (s *Store) RunTotals(itemID int) (runs int, cost, secs, input, output, started float64, err error) {
	err = s.db.QueryRow("SELECT count(*), COALESCE(sum(cost_usd),0), COALESCE(sum(secs),0), COALESCE(sum(input_tokens+cache_read+cache_creation),0), COALESCE(sum(output_tokens),0), COALESCE(min(ts-secs),0) FROM agent_runs WHERE item_id=?", itemID).
		Scan(&runs, &cost, &secs, &input, &output, &started)
	if err != nil {
		return 0, 0, 0, 0, 0, 0, err
	}
	return runs, cost, secs, input, output, started, nil
}
