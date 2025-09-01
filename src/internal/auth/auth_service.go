package auth

import (
	"context"
	"hackathon-unn/src/internal/dto"
	"hackathon-unn/src/internal/errs"
	"hackathon-unn/src/internal/user"
	"hackathon-unn/src/utils"

	"github.com/gofiber/fiber/v2/middleware/session"
)

// AuthService defines authentication-related operations for users.
type AuthService interface {
	// Login authenticates a user with the provided credentials.
	Login(ctx context.Context, req *dto.LoginRequest, sess *session.Session) (*dto.UserResponse, error)
	// Register creates a new user with the provided details.
	Register(ctx context.Context, req *dto.RegisterRequest, sess *session.Session) (*dto.UserResponse, error)
	// Logout logs out the user.
	Logout(ctx context.Context, req *dto.LogoutRequest, sess *session.Session) error
}

// authService implements AuthService for authentication logic.
type authService struct {
	UserService user.UserService
}

// NewAuthService creates a new AuthService instance.
func NewAuthService(us user.UserService) AuthService {
	return &authService{
		UserService: us,
	}
}

// Login authenticates a user with the provided credentials.
func (s *authService) Login(ctx context.Context, req *dto.LoginRequest, sess *session.Session) (*dto.UserResponse, error) {

	getUserByEmailDTO := &dto.GetUserByEmailDTO{
		Email: req.Email,
	}

	loggedInUser, err := s.UserService.GetUserByEmail(ctx, getUserByEmailDTO)
	if err != nil {
		return nil, err
	}

	if loggedInUser == nil {
		return nil, errs.ErrUserNotFound
	}

	if isPasswordValid := utils.ComparePassword(req.Password, loggedInUser.PasswordHash); !isPasswordValid {
		return nil, errs.ErrInvalidCredentials
	}

	if !loggedInUser.Verified {
		return nil, errs.ErrEmailNotVerified
	}

	sess.Set("userID", loggedInUser.ID)
	err = sess.Save()
	if err != nil {
		return nil, err
	}

	res := dto.ToUserResponse(loggedInUser)

	return &res, nil
}

// Register creates a new user with the provided details
func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest, sess *session.Session) (*dto.UserResponse, error) {

	createUserDTO := &dto.CreateUserDTO{
		Email:    req.Email,
		Password: req.Password,
	}

	createdUser, err := s.UserService.CreateUser(ctx, createUserDTO)

	if err != nil {
		return nil, err
	}

	sess.Set("userID", createdUser.ID)
	err = sess.Save()

	res := dto.ToUserResponse(createdUser)

	return &res, nil
}

// Logout logs out the user
func (s *authService) Logout(ctx context.Context, req *dto.LogoutRequest, sess *session.Session) error {
	// Destroy the session
	return sess.Destroy()
}
