package domain

import (
	"time"

	"github.com/google/uuid"
)

type Document struct {
	Id        uuid.UUID `db:"id" json:"id"`
	OwnerId   uuid.UUID `db:"owner_id" json:"owner_id"`
	Title     string    `db:"title" json:"title"`
	FilePath  string    `db:"file_path" json:"file_path"`
	IsPublic  bool      `db:"is_public" json:"is_public"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
