package project

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const DefaultProjectID = "default"

type Project struct {
	ProjectID   string    `json:"project_id"`
	Name        string    `json:"name"`
	IngestToken string    `json:"ingest_token"`
	CreatedAt   time.Time `json:"created_at"`
}

type Store struct {
	db    *sql.DB
	cache sync.Map 
}

func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
	CREATE TABLE IF NOT EXISTS projects (
		project_id   TEXT PRIMARY KEY,
		name         TEXT NOT NULL,
		ingest_token TEXT NOT NULL UNIQUE,
		created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_projects_token ON projects(ingest_token);`)
	return err
}

func token(prefix string, n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func (s *Store) Create(name string) (*Project, error) {
	p := &Project{
		ProjectID:   token("prj_", 8),
		Name:        name,
		IngestToken: token("ing_", 20), 
		CreatedAt:   time.Now().UTC(),
	}
	if _, err := s.db.Exec(
		`INSERT INTO projects (project_id, name, ingest_token, created_at) VALUES (?, ?, ?, ?)`,
		p.ProjectID, p.Name, p.IngestToken, p.CreatedAt,
	); err != nil {
		return nil, err
	}
	s.cache.Store(p.IngestToken, p.ProjectID)
	return p, nil
}

func (s *Store) EnsureDefault() (*Project, error) {
	var p Project
	err := s.db.QueryRow(
		`SELECT project_id, name, ingest_token, created_at FROM projects WHERE project_id = ?`,
		DefaultProjectID,
	).Scan(&p.ProjectID, &p.Name, &p.IngestToken, &p.CreatedAt)
	if err == nil {
		s.cache.Store(p.IngestToken, p.ProjectID)
		return &p, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}
	p = Project{ProjectID: DefaultProjectID, Name: "Default", IngestToken: token("ing_", 20), CreatedAt: time.Now().UTC()}
	if _, err := s.db.Exec(
		`INSERT INTO projects (project_id, name, ingest_token, created_at) VALUES (?, ?, ?, ?)`,
		p.ProjectID, p.Name, p.IngestToken, p.CreatedAt,
	); err != nil {
		return nil, err
	}
	s.cache.Store(p.IngestToken, p.ProjectID)
	return &p, nil
}

func (s *Store) ResolveToken(t string) (string, error) {
	if t == "" {
		return "", fmt.Errorf("empty token")
	}
	if v, ok := s.cache.Load(t); ok {
		return v.(string), nil
	}
	var projectID string
	err := s.db.QueryRow(`SELECT project_id FROM projects WHERE ingest_token = ?`, t).Scan(&projectID)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("unknown token")
	}
	if err != nil {
		return "", err
	}
	s.cache.Store(t, projectID)
	return projectID, nil
}

func (s *Store) List() ([]Project, error) {
	rows, err := s.db.Query(`SELECT project_id, name, ingest_token, created_at FROM projects ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ProjectID, &p.Name, &p.IngestToken, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Close() error { return s.db.Close() }