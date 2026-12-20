package repo

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"gsubot/internal/schedule"
)

// DB stores compiled group schedules for API reads.
type DB struct {
	sql *sql.DB
}

func OpenDB(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	db := &DB{sql: sqlDB}
	if err := db.migrate(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

func (db *DB) migrate() error {
	_, err := db.sql.Exec(`
CREATE TABLE IF NOT EXISTS group_schedules (
	faculty_slug TEXT NOT NULL,
	group_name   TEXT NOT NULL,
	group_slug   TEXT NOT NULL,
	course       INTEGER NOT NULL,
	faculty_name TEXT NOT NULL,
	payload      TEXT NOT NULL,
	updated_at   TEXT NOT NULL,
	PRIMARY KEY (faculty_slug, group_name)
);
CREATE TABLE IF NOT EXISTS meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`)
	return err
}

// Upsert writes the current compiled groups and drops rows that disappeared.
func (db *DB) Upsert(index schedule.Index, groups []schedule.GroupSchedule) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	keep := map[string]struct{}{}
	stmt, err := tx.Prepare(`
INSERT INTO group_schedules (faculty_slug, group_name, group_slug, course, faculty_name, payload, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(faculty_slug, group_name) DO UPDATE SET
	group_slug=excluded.group_slug,
	course=excluded.course,
	faculty_name=excluded.faculty_name,
	payload=excluded.payload,
	updated_at=excluded.updated_at
`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := index.UpdatedAt
	if now == "" {
		now = time.Now().UTC().Format(time.RFC3339)
	}
	for _, g := range groups {
		payload, err := json.Marshal(g)
		if err != nil {
			return err
		}
		if _, err := stmt.Exec(g.FacultySlug, g.Group, schedule.Slug(g.Group), g.Course, g.Faculty, string(payload), now); err != nil {
			return err
		}
		keep[g.FacultySlug+"\x00"+g.Group] = struct{}{}
	}

	rows, err := tx.Query(`SELECT faculty_slug, group_name FROM group_schedules`)
	if err != nil {
		return err
	}
	var stale [][2]string
	for rows.Next() {
		var fac, name string
		if err := rows.Scan(&fac, &name); err != nil {
			_ = rows.Close()
			return err
		}
		if _, ok := keep[fac+"\x00"+name]; !ok {
			stale = append(stale, [2]string{fac, name})
		}
	}
	_ = rows.Close()
	for _, item := range stale {
		if _, err := tx.Exec(`DELETE FROM group_schedules WHERE faculty_slug=? AND group_name=?`, item[0], item[1]); err != nil {
			return err
		}
	}

	indexJSON, err := json.Marshal(index)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO meta(key, value) VALUES('index', ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, string(indexJSON)); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) LoadAll() (schedule.Index, []schedule.GroupSchedule, error) {
	var idx schedule.Index
	var raw string
	err := db.sql.QueryRow(`SELECT value FROM meta WHERE key='index'`).Scan(&raw)
	if err != nil && err != sql.ErrNoRows {
		return idx, nil, err
	}
	if err == nil {
		if err := json.Unmarshal([]byte(raw), &idx); err != nil {
			return idx, nil, fmt.Errorf("decode db index: %w", err)
		}
	}
	if idx.Groups == nil {
		idx.Groups = map[string][]schedule.GroupIndex{}
	}

	rows, err := db.sql.Query(`SELECT payload FROM group_schedules`)
	if err != nil {
		return idx, nil, err
	}
	defer rows.Close()
	var groups []schedule.GroupSchedule
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return idx, nil, err
		}
		var item schedule.GroupSchedule
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return idx, nil, err
		}
		groups = append(groups, item)
	}
	return idx, groups, rows.Err()
}

func (db *DB) Get(facultySlug, groupName string) (schedule.GroupSchedule, bool, error) {
	var payload string
	err := db.sql.QueryRow(
		`SELECT payload FROM group_schedules WHERE faculty_slug=? AND (group_name=? OR group_slug=?)`,
		facultySlug, groupName, schedule.Slug(groupName),
	).Scan(&payload)
	if err == sql.ErrNoRows {
		return schedule.GroupSchedule{}, false, nil
	}
	if err != nil {
		return schedule.GroupSchedule{}, false, err
	}
	var item schedule.GroupSchedule
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return schedule.GroupSchedule{}, false, err
	}
	return item, true, nil
}
