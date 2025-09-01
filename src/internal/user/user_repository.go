package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hackathon-unn/src/internal/db"
	"hackathon-unn/src/internal/errs"
	"hackathon-unn/src/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Redis key patterns
const (
	userIDKey      = "user:%s"       // user:{id}
	userEmailIndex = "user:email:%s" // user:email:{email} -> userID
)

// UserRepository defines database operations for user management.
type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
	UpdateUser(ctx context.Context, user *models.User) error
	GetUserByID(ctx context.Context, userID uuid.UUID) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	DeleteUser(ctx context.Context, userID uuid.UUID, permanent bool) error
	ListUsers(ctx context.Context, limit, offset int) ([]models.User, error)
	GetUsersByIDs(ctx context.Context, userIDs []uuid.UUID) ([]*models.User, error)
}

type userRepository struct {
	redis *redis.Client
}

// NewUserRepository creates a new UserRepository instance backed by Redis.
func NewUserRepository() UserRepository {
	return &userRepository{redis: db.GetRedisClient()}
}

func (r *userRepository) userKey(id uuid.UUID) string  { return fmt.Sprintf(userIDKey, id.String()) }
func (r *userRepository) emailKey(email string) string { return fmt.Sprintf(userEmailIndex, email) }

// CreateUser creates a new user in Redis (fail if email exists)
func (r *userRepository) CreateUser(ctx context.Context, user *models.User) error {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	// Set timestamps
	user.CreatedAt = time.Now().UTC()
	user.UpdatedAt = user.CreatedAt
	// Check email index
	if existingID, err := r.redis.Get(ctx, r.emailKey(user.Email)).Result(); err == nil && existingID != "" {
		return errs.ErrUserAlreadyExists
	}
	b, err := json.Marshal(user)
	if err != nil {
		return err
	}
	pipe := r.redis.TxPipeline()
	pipe.Set(ctx, r.userKey(user.ID), b, 0)
	pipe.Set(ctx, r.emailKey(user.Email), user.ID.String(), 0)
	_, err = pipe.Exec(ctx)
	return err
}

// UpdateUser updates an existing user
func (r *userRepository) UpdateUser(ctx context.Context, user *models.User) error {
	user.UpdatedAt = time.Now().UTC()
	b, err := json.Marshal(user)
	if err != nil {
		return err
	}
	return r.redis.Set(ctx, r.userKey(user.ID), b, 0).Err()
}

// GetUserByID retrieves a user by ID from Redis.
func (r *userRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	data, err := r.redis.Get(ctx, r.userKey(userID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, errors.New("record not found")
		}
		return nil, err
	}
	var u models.User
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// GetUserByEmail retrieves a user by email
func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	idStr, err := r.redis.Get(ctx, r.emailKey(email)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, errors.New("record not found")
		}
		return nil, err
	}
	uid, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	return r.GetUserByID(ctx, uid)
}

// DeleteUser deletes a user (always permanent for Redis)
func (r *userRepository) DeleteUser(ctx context.Context, userID uuid.UUID, permanent bool) error {
	u, err := r.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	pipe := r.redis.TxPipeline()
	pipe.Del(ctx, r.userKey(userID))
	pipe.Del(ctx, r.emailKey(u.Email))
	_, err = pipe.Exec(ctx)
	return err
}

// ListUsers retrieves users with naive scan + pagination (inefficient for large data, fine for demo)
func (r *userRepository) ListUsers(ctx context.Context, limit, offset int) ([]models.User, error) {
	var users []models.User
	iter := r.redis.Scan(ctx, 0, "user:*", 0).Iterator()
	count := 0
	for iter.Next(ctx) {
		k := iter.Val()
		// skip email index keys
		if len(k) >= 11 && k[:11] == "user:email:" {
			continue
		}
		data, err := r.redis.Get(ctx, k).Bytes()
		if err != nil {
			continue
		}
		var u models.User
		if json.Unmarshal(data, &u) == nil {
			if count >= offset && (limit <= 0 || len(users) < limit) {
				users = append(users, u)
			}
			count++
		}
	}
	if err := iter.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

// GetUsersByIDs retrieves users by a slice of IDs
func (r *userRepository) GetUsersByIDs(ctx context.Context, userIDs []uuid.UUID) ([]*models.User, error) {
	res := make([]*models.User, 0, len(userIDs))
	for _, id := range userIDs {
		u, err := r.GetUserByID(ctx, id)
		if err == nil {
			res = append(res, u)
		}
	}
	return res, nil
}
