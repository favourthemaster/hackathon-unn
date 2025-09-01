package dto

import (
	"github.com/google/uuid"
)

type CreateTaskRequest struct {
	Title string `json:"title" validate:"required,max=255"`
}

type UpdateTaskRequest struct {
	Title  *string `json:"title" validate:"omitempty,max=255"`
	Status *string `json:"status" validate:"omitempty,oneof=pending done"`
}

type TaskResponse struct {
	ID      uuid.UUID `json:"id"`
	OwnerID uuid.UUID `json:"owner_id"`
	Title   string    `json:"title"`
	Status  string    `json:"status"`
}
