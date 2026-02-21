package dto

import "github.com/google/uuid"

type UserDTO struct {
	Id    uuid.UUID `json:"user_id"`
	Token string    `json:"token"`
}
