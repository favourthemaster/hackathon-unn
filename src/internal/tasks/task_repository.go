package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hackathon-unn/src/internal/db"
	"hackathon-unn/src/internal/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	taskKeyPattern      = "task:%s:%s"    // task:{ownerID}:{taskID}
	taskIndexKeyPattern = "task:index:%s" // task:index:{ownerID} -> set of taskIDs
)

type TaskRepository interface {
	CreateTask(ctx context.Context, task *models.Task) error
	GetTask(ctx context.Context, ownerID, taskID uuid.UUID) (*models.Task, error)
	ListTasks(ctx context.Context, ownerID uuid.UUID) ([]*models.Task, error)
	UpdateTask(ctx context.Context, task *models.Task) error
	DeleteTask(ctx context.Context, ownerID, taskID uuid.UUID) error
}

type taskRepository struct{ r *redis.Client }

func NewTaskRepository() TaskRepository { return &taskRepository{r: db.GetRedisClient()} }

func taskKey(ownerID, taskID uuid.UUID) string { return fmt.Sprintf(taskKeyPattern, ownerID, taskID) }
func taskIndexKey(ownerID uuid.UUID) string    { return fmt.Sprintf(taskIndexKeyPattern, ownerID) }

func (t *taskRepository) CreateTask(ctx context.Context, task *models.Task) error {
	if task.ID == uuid.Nil {
		task.ID = uuid.New()
	}
	b, err := json.Marshal(task)
	if err != nil {
		return err
	}
	pipe := t.r.TxPipeline()
	pipe.Set(ctx, taskKey(task.OwnerID, task.ID), b, 0)
	pipe.SAdd(ctx, taskIndexKey(task.OwnerID), task.ID.String())
	_, err = pipe.Exec(ctx)
	return err
}

func (t *taskRepository) GetTask(ctx context.Context, ownerID, taskID uuid.UUID) (*models.Task, error) {
	data, err := t.r.Get(ctx, taskKey(ownerID, taskID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, errors.New("not found")
		}
		return nil, err
	}
	var task models.Task
	if err := json.Unmarshal(data, &task); err != nil {
		return nil, err
	}
	return &task, nil
}

func (t *taskRepository) ListTasks(ctx context.Context, ownerID uuid.UUID) ([]*models.Task, error) {
	ids, err := t.r.SMembers(ctx, taskIndexKey(ownerID)).Result()
	if err != nil {
		return nil, err
	}
	res := make([]*models.Task, 0, len(ids))
	for _, idStr := range ids {
		id, err := uuid.Parse(idStr)
		if err != nil {
			continue
		}
		tsk, err := t.GetTask(ctx, ownerID, id)
		if err == nil {
			res = append(res, tsk)
		}
	}
	return res, nil
}

func (t *taskRepository) UpdateTask(ctx context.Context, task *models.Task) error {
	_, err := t.GetTask(ctx, task.OwnerID, task.ID)
	if err != nil {
		return err
	}
	b, err := json.Marshal(task)
	if err != nil {
		return err
	}
	return t.r.Set(ctx, taskKey(task.OwnerID, task.ID), b, 0).Err()
}

func (t *taskRepository) DeleteTask(ctx context.Context, ownerID, taskID uuid.UUID) error {
	pipe := t.r.TxPipeline()
	pipe.Del(ctx, taskKey(ownerID, taskID))
	pipe.SRem(ctx, taskIndexKey(ownerID), taskID.String())
	_, err := pipe.Exec(ctx)
	return err
}
