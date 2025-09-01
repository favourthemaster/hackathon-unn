package models

import (
	"github.com/google/uuid"
)

// Task represents a user owned task (stored in Redis only)
type Task struct {
	ID      uuid.UUID `json:"id"`
	OwnerID uuid.UUID `json:"owner_id"`
	Title   string    `json:"title" validate:"required,max=255"`
	Status  string    `json:"status" validate:"required,oneof=pending done"`
}
