package dto

import "github.com/google/uuid"

// LoginRequest represents the request body for user login
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents the response body for user login
type LoginResponse struct {
	User UserResponse `json:"user"`
}

//----------------------------Register------------------------------------

// RegisterRequest represents the request body for user registration
type RegisterRequest struct {
	Password string `json:"password" validate:"required,min=8,max=64"`
	Email    string `json:"email" validate:"required,email"`
}

// RegisterResponse represents the response body for user registration
type RegisterResponse struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
}

// ----------------------------Logout------------------------------------

// LogoutRequest represents the request body for user logout
type LogoutRequest struct {
}

// LogoutResponse represents the response body for user logout
type LogoutResponse struct {
}
