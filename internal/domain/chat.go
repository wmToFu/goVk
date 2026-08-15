package domain

import (
	"time"

	"github.com/google/uuid"
)

type ChatType string

const (
	ChatTypeDirect ChatType = "direct"
)

type Chat struct {
	ID        uuid.UUID
	Type      ChatType
	Title     *string
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy uuid.UUID
}
