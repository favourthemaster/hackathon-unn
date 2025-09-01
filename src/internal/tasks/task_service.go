package tasks

import (
	"context"
	"github.com/google/uuid"
	"hackathon-unn/src/internal/dto"
	"hackathon-unn/src/internal/models"
)

// TaskService defines CRUD operations for tasks
// All tasks are owned by a user (OwnerID) and stored in Redis.
type TaskService interface {
	CreateTask(ctx context.Context, ownerID uuid.UUID, req *dto.CreateTaskRequest) (*models.Task, error)
	GetTask(ctx context.Context, ownerID, taskID uuid.UUID) (*models.Task, error)
	ListTasks(ctx context.Context, ownerID uuid.UUID) ([]*models.Task, error)
	UpdateTask(ctx context.Context, ownerID, taskID uuid.UUID, req *dto.UpdateTaskRequest) (*models.Task, error)
	DeleteTask(ctx context.Context, ownerID, taskID uuid.UUID) error
}

type taskService struct{ repo TaskRepository }

// NewTaskService returns a TaskService implementation.
func NewTaskService(r TaskRepository) TaskService { return &taskService{repo: r} }

func (s *taskService) CreateTask(ctx context.Context, ownerID uuid.UUID, req *dto.CreateTaskRequest) (*models.Task, error) {
	task := &models.Task{OwnerID: ownerID, Title: req.Title, Status: "pending"}
	if err := s.repo.CreateTask(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *taskService) GetTask(ctx context.Context, ownerID, taskID uuid.UUID) (*models.Task, error) {
	return s.repo.GetTask(ctx, ownerID, taskID)
}

func (s *taskService) ListTasks(ctx context.Context, ownerID uuid.UUID) ([]*models.Task, error) {
	return s.repo.ListTasks(ctx, ownerID)
}

func (s *taskService) UpdateTask(ctx context.Context, ownerID, taskID uuid.UUID, req *dto.UpdateTaskRequest) (*models.Task, error) {
	t, err := s.repo.GetTask(ctx, ownerID, taskID)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		t.Title = *req.Title
	}
	if req.Status != nil {
		t.Status = *req.Status
	}
	if err := s.repo.UpdateTask(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *taskService) DeleteTask(ctx context.Context, ownerID, taskID uuid.UUID) error {
	if _, err := s.repo.GetTask(ctx, ownerID, taskID); err != nil {
		return err
	}
	return s.repo.DeleteTask(ctx, ownerID, taskID)
}
