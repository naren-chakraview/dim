package rest

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, as the lineage store uses
)

// store keeps a source's checkpoint and the records it has already emitted, in one SQLite
// file. The file is the only state that survives a restart.
type store struct {
	path   string
	source string
	db     *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS checkpoint (
	source TEXT PRIMARY KEY,
	cursor TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS seen (
	source TEXT NOT NULL,
	record_id TEXT NOT NULL,
	modified TEXT NOT NULL,
	PRIMARY KEY (source, record_id)
);`

func openStore(path, source string) (*store, error) {
	s := &store{path: path, source: source}
	if err := s.open(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *store) open() error {
	db, err := sql.Open("sqlite", s.path)
	if err != nil {
		return fmt.Errorf("open checkpoint %q: %w", s.path, err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return fmt.Errorf("initialize checkpoint %q: %w", s.path, err)
	}
	s.db = db
	return nil
}

// ensure makes sure the checkpoint file exists. If it has been removed, the store is
// reopened on a new, empty file and recreated is true: the caller must then re-read from the
// configured start, because the cursor it held is gone.
func (s *store) ensure() (recreated bool, err error) {
	if _, statErr := os.Stat(s.path); statErr == nil {
		return false, nil
	} else if !os.IsNotExist(statErr) {
		return false, fmt.Errorf("check checkpoint %q: %w", s.path, statErr)
	}
	if s.db != nil {
		_ = s.db.Close()
	}
	if err := s.open(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *store) cursor() (string, bool, error) {
	var c string
	err := s.db.QueryRow(`SELECT cursor FROM checkpoint WHERE source = ?`, s.source).Scan(&c)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read checkpoint: %w", err)
	}
	return c, true, nil
}

func (s *store) setCursor(c string) error {
	_, err := s.db.Exec(`INSERT INTO checkpoint (source, cursor) VALUES (?, ?)
		ON CONFLICT(source) DO UPDATE SET cursor = excluded.cursor`, s.source, c)
	if err != nil {
		return fmt.Errorf("write checkpoint: %w", err)
	}
	return nil
}

// alreadyEmitted reports whether this exact version of a record (same ID, same modified
// time) has been emitted. A changed record has a new modified time and is emitted again.
func (s *store) alreadyEmitted(id, modified string) (bool, error) {
	var m string
	err := s.db.QueryRow(`SELECT modified FROM seen WHERE source = ? AND record_id = ?`, s.source, id).Scan(&m)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read seen records: %w", err)
	}
	return m == modified, nil
}

func (s *store) markEmitted(id, modified string) error {
	_, err := s.db.Exec(`INSERT INTO seen (source, record_id, modified) VALUES (?, ?, ?)
		ON CONFLICT(source, record_id) DO UPDATE SET modified = excluded.modified`, s.source, id, modified)
	if err != nil {
		return fmt.Errorf("record emitted record: %w", err)
	}
	return nil
}

func (s *store) close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}
