package domain

import (
	"time"

	"github.com/google/uuid"
)

type PermissionType string

const (
	PermissionRead  PermissionType = "read"
	PermissionWrite PermissionType = "write"
	PermissionAdmin PermissionType = "admin"
)

type Permission struct {
	Id             uuid.UUID `db:"id" json:"id"`
	DocumentId     uuid.UUID `db:"document_id" json:"document_id"`
	UserId         uuid.UUID `db:"user_id" json:"user_id"`
	PermissionType string    `db:"permission_type" json:"permission_type"`
	GrantedBy      uuid.UUID `db:"granted_by" json:"granted_by"`
	ExpiresAt      time.Time `db:"expires_at" json:"expires_at"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}

func (p PermissionType) IsValid() bool {
	switch p {
	case PermissionRead, PermissionWrite, PermissionAdmin:
		return true
	default:
		return false
	}
}

func (p PermissionType) String() string {
	return string(p)
}
