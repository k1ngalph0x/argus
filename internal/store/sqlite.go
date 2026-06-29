package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Incident struct {
	IncidentID      string          `json:"incident_id"`
	ProjectID       string          `json:"project_id"`
	FiredAt         time.Time       `json:"fired_at"`
	ResolvedAt      *time.Time      `json:"resolved_at,omitempty"`
	AffectedService string          `json:"affected_service"`
	Signal          string          `json:"signal"`
	Mode            string          `json:"mode"`
	Confidence      float64         `json:"confidence"`
	Diagnosis       json.RawMessage `json:"diagnosis"`
	Verification    json.RawMessage `json:"verification,omitempty"`
	UserFeedback    *string         `json:"user_feedback,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db}, nil
}

func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS incidents (
		incident_id       TEXT PRIMARY KEY,
		project_id        TEXT NOT NULL DEFAULT 'default',
		fired_at          DATETIME NOT NULL,
		resolved_at       DATETIME,
		affected_service  TEXT NOT NULL,
		signal            TEXT NOT NULL,
		mode              TEXT NOT NULL,
		confidence        REAL NOT NULL,
		diagnosis_json    TEXT NOT NULL,
		verification_json TEXT,
		user_feedback     TEXT,
		created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	_, _ = db.Exec(`ALTER TABLE incidents ADD COLUMN project_id TEXT NOT NULL DEFAULT 'default'`)

	_, err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_incidents_fired_at ON incidents(fired_at DESC);
		CREATE INDEX IF NOT EXISTS idx_incidents_service  ON incidents(affected_service);
		CREATE INDEX IF NOT EXISTS idx_incidents_mode     ON incidents(mode);
		CREATE INDEX IF NOT EXISTS idx_incidents_project  ON incidents(project_id);
	`)
	return err
}

func (s *Store) Insert(inc Incident) error {
	if inc.ProjectID == "" {
		inc.ProjectID = "default"
	}
	_, err := s.db.Exec(`
		INSERT INTO incidents (
			incident_id, project_id, fired_at, resolved_at, affected_service, signal,
			mode, confidence, diagnosis_json, verification_json, user_feedback, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		inc.IncidentID, inc.ProjectID, inc.FiredAt, inc.ResolvedAt, inc.AffectedService, inc.Signal,
		inc.Mode, inc.Confidence, string(inc.Diagnosis), nullableString(inc.Verification), inc.UserFeedback, inc.CreatedAt,
	)
	return err
}

func nullableString(b json.RawMessage) interface{} {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}

type ListFilter struct {
	ProjectID string
	Mode      string
	Service   string
	Limit     int
	Since     time.Time
}

const selectCols = `incident_id, project_id, fired_at, resolved_at, affected_service, signal,
	mode, confidence, diagnosis_json, verification_json, user_feedback, created_at`

func scanIncident(sc interface{ Scan(...interface{}) error }) (Incident, error) {
	var inc Incident
	var diagStr string
	var verStr, feedback sql.NullString
	var resolved sql.NullTime
	err := sc.Scan(
		&inc.IncidentID, &inc.ProjectID, &inc.FiredAt, &resolved, &inc.AffectedService, &inc.Signal,
		&inc.Mode, &inc.Confidence, &diagStr, &verStr, &feedback, &inc.CreatedAt,
	)
	if err != nil {
		return inc, err
	}
	if resolved.Valid {
		inc.ResolvedAt = &resolved.Time
	}
	inc.Diagnosis = json.RawMessage(diagStr)
	if verStr.Valid {
		inc.Verification = json.RawMessage(verStr.String)
	}
	if feedback.Valid {
		inc.UserFeedback = &feedback.String
	}
	return inc, nil
}

func (s *Store) List(f ListFilter) ([]Incident, error) {
	query := `SELECT ` + selectCols + ` FROM incidents WHERE 1=1`
	args := []interface{}{}

	if f.ProjectID != "" {
		query += " AND project_id = ?"
		args = append(args, f.ProjectID)
	}
	if f.Mode != "" {
		query += " AND mode = ?"
		args = append(args, f.Mode)
	}
	if f.Service != "" {
		query += " AND affected_service = ?"
		args = append(args, f.Service)
	}
	if !f.Since.IsZero() {
		query += " AND fired_at >= ?"
		args = append(args, f.Since)
	}
	query += " ORDER BY fired_at DESC"
	if f.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, f.Limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Incident
	for rows.Next() {
		inc, err := scanIncident(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, inc)
	}
	return out, rows.Err()
}

func (s *Store) Get(id string) (*Incident, error) {
	row := s.db.QueryRow(`SELECT `+selectCols+` FROM incidents WHERE incident_id = ?`, id)
	inc, err := scanIncident(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inc, nil
}

func (s *Store) Close() error { return s.db.Close() }