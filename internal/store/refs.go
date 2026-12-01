package store

// PacketRef is one tracked packet code reference (a task packet's "Read first" entry).
type PacketRef struct {
	ItemID, TaskN, Start, End     int
	Raw, Path, Symbol, Blob, Base string
}

// DeletePacketRefs removes every ref tracked for task n of item itemID.
func (s *Store) DeletePacketRefs(itemID, n int) error {
	_, err := s.db.Exec("DELETE FROM packet_refs WHERE item_id=? AND task_n=?", itemID, n)
	return err
}

// InsertPacketRef tracks one packet ref row.
func (s *Store) InsertPacketRef(r PacketRef) error {
	_, err := s.db.Exec("INSERT INTO packet_refs(item_id,task_n,raw,path,start_line,end_line,symbol,blob,base_commit) VALUES(?,?,?,?,?,?,?,?,?)",
		r.ItemID, r.TaskN, r.Raw, r.Path, r.Start, r.End, r.Symbol, r.Blob, r.Base)
	return err
}

// PacketRefs returns the refs tracked for task n of item itemID in insertion order.
func (s *Store) PacketRefs(itemID, n int) ([]PacketRef, error) {
	rows, err := s.db.Query("SELECT item_id,task_n,raw,path,start_line,end_line,symbol,blob,base_commit FROM packet_refs WHERE item_id=? AND task_n=? ORDER BY rowid", itemID, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PacketRef
	for rows.Next() {
		var r PacketRef
		if err := rows.Scan(&r.ItemID, &r.TaskN, &r.Raw, &r.Path, &r.Start, &r.End, &r.Symbol, &r.Blob, &r.Base); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// UpdatePacketRef rewrites a shifted ref (raw text, lines, blob, base commit),
// matching the old raw text within task n of item itemID.
func (s *Store) UpdatePacketRef(itemID, n int, oldRaw, raw string, start, end int, blob, baseCommit string) error {
	_, err := s.db.Exec("UPDATE packet_refs SET raw=?, start_line=?, end_line=?, blob=?, base_commit=? WHERE item_id=? AND task_n=? AND raw=?",
		raw, start, end, blob, baseCommit, itemID, n, oldRaw)
	return err
}
