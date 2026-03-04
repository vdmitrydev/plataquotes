package quotes

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type PgUpdateRepository struct {
	db *sql.DB
}

func NewPgUpdateRepository(db *sql.DB) *PgUpdateRepository {
	return &PgUpdateRepository{db: db}
}

func (r *PgUpdateRepository) Save(update *Update) error {
	_, err := r.db.Exec(
		`
INSERT INTO updates (id, code, status, quote, created_at, finished_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id)
DO UPDATE SET
	status = $3,
	quote = $4,
	finished_at = $6`,
		update.id,
		update.code,
		update.status,
		update.quote,
		update.createdAt,
		update.finishedAt,
	)

	if err != nil {
		return fmt.Errorf("unable to write to db: %v", err)
	}

	return nil
}

func (r *PgUpdateRepository) Get(id uuid.UUID) (*Update, error) {
	row := r.db.QueryRow("SELECT code, status, quote, created_at, finished_at FROM updates WHERE id = $1", id)

	u := &Update{
		id: id,
	}
	err := row.Scan(&u.code, &u.status, &u.quote, &u.createdAt, &u.finishedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUpdateNotFound
		}
		return nil, fmt.Errorf("unable to read from db: %v", err)
	}

	return u, nil
}

func (r *PgUpdateRepository) GetLatestDone(code string) (*Update, error) {
	row := r.db.QueryRow(`
SELECT id, status, quote, created_at, finished_at
FROM updates
WHERE code = $1 AND status = $2
ORDER BY finished_at DESC LIMIT 1`, code, string(UpdateStatusDone))

	u := &Update{
		code: code,
	}
	err := row.Scan(&u.id, &u.status, &u.quote, &u.createdAt, &u.finishedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUpdateNotFound
		}
		return nil, fmt.Errorf("unable to read from db: %v", err)
	}

	return u, nil
}
