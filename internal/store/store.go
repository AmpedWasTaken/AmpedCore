// Package store provides local project and run history persistence.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/AmpedWasTaken/AmpedCore/internal/jobs"
	"github.com/AmpedWasTaken/AmpedCore/internal/project"
	_ "modernc.org/sqlite"
)

type Store struct { db *sql.DB }

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil { return nil, err }
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil { return nil, err }
	if err := f.Close(); err != nil { return nil, err }
	db, err := sql.Open("sqlite", path)
	if err != nil { return nil, err }
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	s := &Store{db: db}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, q := range []string{
		"PRAGMA busy_timeout = 3000",
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
	} {
		if _, err := db.ExecContext(ctx, q); err != nil { db.Close(); return nil, err }
	}
	if err := s.migrate(ctx); err != nil { db.Close(); return nil, err }
	return s, nil
}

func OpenDefault() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil { return nil, err }
	return Open(filepath.Join(dir, "ampedcore", "workspace.db"))
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil { return err }
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil { return err }
	if version > 2 { return fmt.Errorf("unsupported workspace schema %d", version) }
	if version == 0 {
		for _, q := range []string{
			"CREATE TABLE IF NOT EXISTS projects (name TEXT PRIMARY KEY, target TEXT NOT NULL, workers INTEGER NOT NULL, timeout INTEGER NOT NULL)",
			"CREATE TABLE IF NOT EXISTS runs (id INTEGER PRIMARY KEY, project TEXT NOT NULL REFERENCES projects(name), created TEXT NOT NULL, payload TEXT NOT NULL)",
			"CREATE INDEX IF NOT EXISTS runs_project_id ON runs(project, id DESC)",
			"PRAGMA user_version = 1",
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil { return err }
		}
	}
	if version < 2 {
		for _, q := range []string{
			"CREATE TABLE IF NOT EXISTS plugins (id TEXT PRIMARY KEY, version TEXT NOT NULL, manifest TEXT NOT NULL)",
			"PRAGMA user_version = 2",
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil { return err }
		}
	}
	return tx.Commit()
}

func (s *Store) SaveProject(ctx context.Context, cfg project.Config) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO projects(name,target,workers,timeout) VALUES(?,?,?,?) ON CONFLICT(name) DO UPDATE SET target=excluded.target,workers=excluded.workers,timeout=excluded.timeout", cfg.Name, cfg.Target, cfg.Workers, cfg.TimeoutSeconds)
	return err
}

func (s *Store) Project(ctx context.Context, name string) (project.Config, error) {
	var cfg project.Config
	err := s.db.QueryRowContext(ctx, "SELECT name,target,workers,timeout FROM projects WHERE name=?", name).Scan(&cfg.Name,&cfg.Target,&cfg.Workers,&cfg.TimeoutSeconds)
	return cfg, err
}

func (s *Store) Projects(ctx context.Context, limit int) ([]project.Config, error) {
	if limit < 1 || limit > 1000 { return nil, fmt.Errorf("invalid project limit") }
	rows, err := s.db.QueryContext(ctx, "SELECT name,target,workers,timeout FROM projects ORDER BY name LIMIT ?", limit)
	if err != nil { return nil, err }
	defer rows.Close()
	result := make([]project.Config, 0)
	for rows.Next() {
		var cfg project.Config
		if err := rows.Scan(&cfg.Name,&cfg.Target,&cfg.Workers,&cfg.TimeoutSeconds); err != nil { return nil, err }
		result = append(result,cfg)
	}
	return result, rows.Err()
}

func (s *Store) SaveRun(ctx context.Context, name string, run jobs.Snapshot) error {
	switch run.State {
	case jobs.Done, jobs.Failed, jobs.Cancelled:
	default: return fmt.Errorf("only terminal runs can be saved")
	}
	payload, err := json.Marshal(run)
	if err != nil { return err }
	if len(payload) > 65536 { return fmt.Errorf("run exceeds storage limit") }
	_, err = s.db.ExecContext(ctx, "INSERT INTO runs(project,created,payload) VALUES(?,?,?)", name, run.Created.UTC().Format(time.RFC3339Nano), string(payload))
	return err
}

func (s *Store) Runs(ctx context.Context, name string, limit int) ([]jobs.Snapshot, error) {
	if limit < 1 || limit > 1000 { return nil, fmt.Errorf("invalid run limit") }
	rows, err := s.db.QueryContext(ctx,"SELECT id,payload FROM runs WHERE project=? ORDER BY id DESC LIMIT ?",name,limit)
	if err != nil { return nil,err }
	defer rows.Close()
	result := make([]jobs.Snapshot,0)
	for rows.Next() {
		var payload string
		var id uint64
		var run jobs.Snapshot
		if err := rows.Scan(&id,&payload); err != nil { return nil,err }
		if err := json.Unmarshal([]byte(payload),&run); err != nil { return nil,err }
		run.ID=id
		result=append(result,run)
	}
	return result,rows.Err()
}
