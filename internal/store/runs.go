package store

// AgentUsage is the cost and token usage of one agent job (zero when unknown).
type AgentUsage struct {
	Cost                                   float64
	In, Out, CacheRead, CacheCreate, Turns int
}

// RecordAgentRun stores the duration, cost and token usage of one agent job.
// tools is a count summary like "Bash:9 Read:5".
func (s *Store) RecordAgentRun(itemID int, label, agent, model string, secs float64, u AgentUsage, tools string) error {
	_, err := s.db.Exec(`INSERT INTO agent_runs(ts,item_id,label,agent,model,secs,cost_usd,input_tokens,output_tokens,
  cache_read,cache_creation,turns,tools) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		now(), itemID, label, agent, model, secs, u.Cost, u.In, u.Out, u.CacheRead, u.CacheCreate, u.Turns, tools)
	return err
}

// AddAgentSession records a live agent session so an interrupted run's leftovers can be deleted later.
func (s *Store) AddAgentSession(id string, itemID int, label string) error {
	_, err := s.db.Exec("INSERT OR REPLACE INTO agent_sessions(id,item_id,label,ts) VALUES(?,?,?,?)", id, itemID, label, now())
	return err
}

// RemoveAgentSession forgets a session once it has been deleted.
func (s *Store) RemoveAgentSession(id string) error {
	_, err := s.db.Exec("DELETE FROM agent_sessions WHERE id=?", id)
	return err
}

// AgentSessions lists the recorded session ids, oldest first.
func (s *Store) AgentSessions() ([]string, error) {
	rows, err := s.db.Query("SELECT id FROM agent_sessions ORDER BY ts, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// RunningJob is one agent job currently running under factory run.
type RunningJob struct {
	ItemID       int
	Label, Agent string
	Started      float64
}

// AddRunningJob records a started agent job and returns its row id.
func (s *Store) AddRunningJob(itemID int, label, agent string) (int64, error) {
	res, err := s.db.Exec("INSERT INTO running_jobs(item_id,label,agent,started) VALUES(?,?,?,?)",
		itemID, label, agent, now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// RemoveRunningJob forgets a job once its process has ended.
func (s *Store) RemoveRunningJob(id int64) error {
	_, err := s.db.Exec("DELETE FROM running_jobs WHERE id=?", id)
	return err
}

// RunningJobs lists the running jobs ordered by item id, then start time.
func (s *Store) RunningJobs() ([]RunningJob, error) {
	rows, err := s.db.Query("SELECT item_id,label,agent,started FROM running_jobs ORDER BY item_id, started")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []RunningJob
	for rows.Next() {
		var j RunningJob
		if err := rows.Scan(&j.ItemID, &j.Label, &j.Agent, &j.Started); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// ClearRunningJobs removes every recorded job (leftovers from a dead run).
func (s *Store) ClearRunningJobs() error {
	_, err := s.db.Exec("DELETE FROM running_jobs")
	return err
}
