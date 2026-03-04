package quotes

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Update struct {
	id         uuid.UUID
	code       string
	status     UpdateStatus
	quote      Quote
	createdAt  time.Time
	finishedAt time.Time
}

func NewUpdate(code string) (*Update, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("unable to generate ID: %v", err)
	}

	return &Update{
		id:        id,
		code:      code,
		status:    UpdateStatusProcessing,
		createdAt: time.Now(),
	}, nil
}

func (u *Update) Finish(quote Quote) error {
	if u.status != UpdateStatusProcessing {
		return fmt.Errorf("update already finished")
	}

	if quote != "" {
		u.quote = quote
		u.status = UpdateStatusDone
	} else {
		u.status = UpdateStatusFailed
	}

	u.finishedAt = time.Now()

	return nil
}

type UpdateStatus string

const (
	UpdateStatusProcessing UpdateStatus = "processing"
	UpdateStatusDone       UpdateStatus = "done"
	UpdateStatusFailed     UpdateStatus = "failed"
)

type Quote string
