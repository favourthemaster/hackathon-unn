package user

import (
	"context"
	"errors"
	"hackathon-unn/src/internal/dto"
	"hackathon-unn/src/internal/errs"
	"hackathon-unn/src/internal/models"
	"hackathon-unn/src/utils"
	"strings"

	"github.com/google/uuid"
)

// UserService defines user-related operations for the application.
type UserService interface {
	// GetUserByID retrieves a user by ID.
	GetUserByID(ctx context.Context, userID uuid.UUID) (*models.User, error)
	// GetUserByEmail retrieves a user by email.
	GetUserByEmail(ctx context.Context, emailDTO *dto.GetUserByEmailDTO) (*models.User, error)
	// CreateUser creates a new user.
	CreateUser(ctx context.Context, userDTO *dto.CreateUserDTO) (*models.User, error)
	// UpdateUser updates an existing user.
	UpdateUser(ctx context.Context, user *models.User) (*models.User, error)
	// DeleteUser deletes a user by ID.
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

// userService implements UserService for user management logic.
type userService struct {
	ur UserRepository
}

// NewUserService creates a new UserService instance.
func NewUserService(ur UserRepository) UserService { return &userService{ur: ur} }

func isNotFound(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "record not found"))
}

// GetUserByID retrieves a user by ID.
func (u userService) GetUserByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := u.ur.GetUserByID(ctx, userID)
	if err != nil {
		if isNotFound(err) {
			return nil, errs.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// GetUserByEmail retrieves a user by email.
func (u userService) GetUserByEmail(ctx context.Context, emailDTO *dto.GetUserByEmailDTO) (*models.User, error) {
	user, err := u.ur.GetUserByEmail(ctx, emailDTO.Email)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return user, nil
}

// CreateUser creates a new user.
func (u userService) CreateUser(ctx context.Context, userDTO *dto.CreateUserDTO) (*models.User, error) {
	existingUser, err := u.ur.GetUserByEmail(ctx, userDTO.Email)
	if err != nil && !isNotFound(err) {
		return nil, err
	}
	if existingUser != nil {
		if !existingUser.Verified {
			err := u.ur.DeleteUser(ctx, existingUser.ID, true)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, errs.ErrUserAlreadyExists
		}
	}
	hash, err := utils.HashPassword(userDTO.Password)
	if err != nil {
		return nil, errs.ErrInternalServerError
	}
	newUser := &models.User{
		Email:        userDTO.Email,
		PasswordHash: hash,
		Verified:     true,
	}
	if err := u.ur.CreateUser(ctx, newUser); err != nil {
		if errors.Is(err, errs.ErrUserAlreadyExists) {
			return nil, errs.ErrUserAlreadyExists
		}
		return nil, err
	}
	return newUser, nil
}

// UpdateUser updates an existing user.
func (u userService) UpdateUser(ctx context.Context, user *models.User) (*models.User, error) {
	_, err := u.ur.GetUserByID(ctx, user.ID)
	if err != nil {
		if isNotFound(err) {
			return nil, errs.ErrUserNotFound
		}
		return nil, err
	}
	if err := u.ur.UpdateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// DeleteUser deletes a user by ID.
func (u userService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	_, err := u.ur.GetUserByID(ctx, userID)
	if err != nil {
		if isNotFound(err) {
			return errs.ErrUserNotFound
		}
	}
	return u.ur.DeleteUser(ctx, userID, true)
}
