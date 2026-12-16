package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Glenrejeki/devcard-qr/backend/internal/model"
)

var ErrNotFound = errors.New("card not found")

// CardStore persists developer cards in a real SQLite relational database.
type CardStore struct {
	db *sql.DB
}

// New opens (or initializes) a SQLite database at dbPath (use ":memory:" for tests).
func New(dbPath string) (*CardStore, error) {
	if dbPath == "" {
		dbPath = ":memory:"
	}

	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite db: %w", err)
	}

	// SQLite works best with a single writer connection in-process to prevent lock contention.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite db: %w", err)
	}

	if dbPath != ":memory:" {
		_, _ = db.Exec(`PRAGMA journal_mode=WAL;`)
		_, _ = db.Exec(`PRAGMA busy_timeout=5000;`)
	}

	s := &CardStore{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate sqlite db: %w", err)
	}
	return s, nil
}

func (s *CardStore) migrate() error {
	const schema = `
	CREATE TABLE IF NOT EXISTS cards (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT '',
		company TEXT NOT NULL DEFAULT '',
		bio TEXT NOT NULL DEFAULT '',
		location TEXT NOT NULL DEFAULT '',
		email TEXT NOT NULL DEFAULT '',
		github TEXT NOT NULL DEFAULT '',
		website TEXT NOT NULL DEFAULT '',
		linkedin TEXT NOT NULL DEFAULT '',
		avatar_url TEXT NOT NULL DEFAULT '',
		skills_json TEXT NOT NULL DEFAULT '[]',
		theme TEXT NOT NULL DEFAULT 'midnight',
		qr_mode TEXT NOT NULL DEFAULT 'url',
		qr_target TEXT NOT NULL DEFAULT '',
		views INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_cards_updated_at ON cards(updated_at DESC);
	CREATE INDEX IF NOT EXISTS idx_cards_theme ON cards(theme);
	`
	_, err := s.db.Exec(schema)
	return err
}

// Close closes the underlying SQLite connection.
func (s *CardStore) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// List returns cards dynamically queried from SQLite with optional search & theme filter.
func (s *CardStore) List(query, theme string) ([]model.DevCard, error) {
	var clauses []string
	var args []any

	q := strings.TrimSpace(query)
	if q != "" {
		like := "%" + strings.ToLower(q) + "%"
		clauses = append(clauses, `(
			LOWER(name) LIKE ? OR
			LOWER(role) LIKE ? OR
			LOWER(company) LIKE ? OR
			LOWER(location) LIKE ? OR
			LOWER(skills_json) LIKE ? OR
			LOWER(github) LIKE ?
		)`)
		args = append(args, like, like, like, like, like, like)
	}

	theme = strings.TrimSpace(theme)
	if theme != "" && theme != "all" {
		clauses = append(clauses, `theme = ?`)
		args = append(args, theme)
	}

	stmt := `
		SELECT id, name, role, company, bio, location, email, github, website, linkedin,
		       avatar_url, skills_json, theme, qr_mode, qr_target, views, created_at, updated_at
		FROM cards
	`
	if len(clauses) > 0 {
		stmt += " WHERE " + strings.Join(clauses, " AND ")
	}
	stmt += " ORDER BY updated_at DESC"

	rows, err := s.db.Query(stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cards := make([]model.DevCard, 0)
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

// Count returns the live total number of cards in SQLite.
func (s *CardStore) Count() int {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM cards`).Scan(&count); err != nil {
		return 0
	}
	return count
}

// Get retrieves a single card by ID.
func (s *CardStore) Get(id string) (model.DevCard, error) {
	row := s.db.QueryRow(`
		SELECT id, name, role, company, bio, location, email, github, website, linkedin,
		       avatar_url, skills_json, theme, qr_mode, qr_target, views, created_at, updated_at
		FROM cards
		WHERE id = ?
	`, id)

	card, err := scanCard(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.DevCard{}, ErrNotFound
	}
	return card, err
}

// Create inserts a new developer card into SQLite.
func (s *CardStore) Create(card model.DevCard) (model.DevCard, error) {
	now := time.Now().UTC()
	card.ID = generateID()
	card.Views = 0
	card.CreatedAt = now
	card.UpdatedAt = now

	skillsJSON, err := json.Marshal(card.Skills)
	if err != nil {
		return model.DevCard{}, err
	}

	_, err = s.db.Exec(`
		INSERT INTO cards (
			id, name, role, company, bio, location, email, github, website, linkedin,
			avatar_url, skills_json, theme, qr_mode, qr_target, views, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		card.ID, card.Name, card.Role, card.Company, card.Bio, card.Location,
		card.Email, card.Github, card.Website, card.LinkedIn, card.AvatarURL,
		string(skillsJSON), card.Theme, card.QRMode, card.QRTarget, card.Views,
		card.CreatedAt.Format(time.RFC3339Nano), card.UpdatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return model.DevCard{}, err
	}
	return card, nil
}

// Update modifies an existing card in SQLite.
func (s *CardStore) Update(id string, card model.DevCard) (model.DevCard, error) {
	existing, err := s.Get(id)
	if err != nil {
		return model.DevCard{}, err
	}

	card.ID = id
	card.Views = existing.Views
	card.CreatedAt = existing.CreatedAt
	card.UpdatedAt = time.Now().UTC()

	skillsJSON, err := json.Marshal(card.Skills)
	if err != nil {
		return model.DevCard{}, err
	}

	_, err = s.db.Exec(`
		UPDATE cards SET
			name = ?, role = ?, company = ?, bio = ?, location = ?, email = ?,
			github = ?, website = ?, linkedin = ?, avatar_url = ?, skills_json = ?,
			theme = ?, qr_mode = ?, qr_target = ?, updated_at = ?
		WHERE id = ?
	`,
		card.Name, card.Role, card.Company, card.Bio, card.Location, card.Email,
		card.Github, card.Website, card.LinkedIn, card.AvatarURL, string(skillsJSON),
		card.Theme, card.QRMode, card.QRTarget, card.UpdatedAt.Format(time.RFC3339Nano), id,
	)
	if err != nil {
		return model.DevCard{}, err
	}
	return card, nil
}

// IncrementViews atomically increments a card's scan/view counter.
func (s *CardStore) IncrementViews(id string) (model.DevCard, error) {
	res, err := s.db.Exec(`UPDATE cards SET views = views + 1 WHERE id = ?`, id)
	if err != nil {
		return model.DevCard{}, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return model.DevCard{}, ErrNotFound
	}
	return s.Get(id)
}

// Delete removes a card by ID from SQLite.
func (s *CardStore) Delete(id string) error {
	res, err := s.db.Exec(`DELETE FROM cards WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanCard(sc scanner) (model.DevCard, error) {
	var c model.DevCard
	var skillsJSON, createdStr, updatedStr string

	err := sc.Scan(
		&c.ID, &c.Name, &c.Role, &c.Company, &c.Bio, &c.Location,
		&c.Email, &c.Github, &c.Website, &c.LinkedIn, &c.AvatarURL,
		&skillsJSON, &c.Theme, &c.QRMode, &c.QRTarget, &c.Views,
		&createdStr, &updatedStr,
	)
	if err != nil {
		return model.DevCard{}, err
	}

	if err := json.Unmarshal([]byte(skillsJSON), &c.Skills); err != nil || c.Skills == nil {
		c.Skills = []string{}
	}
	c.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	c.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return c, nil
}

func generateID() string {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return hex.EncodeToString([]byte(time.Now().Format("15040500")))
	}
	return hex.EncodeToString(buf)
}
