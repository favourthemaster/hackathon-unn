package auth

import (
	"errors"
	"hackathon-unn/src/internal/dto"
	"hackathon-unn/src/internal/errs"
	"hackathon-unn/src/utils"
	"log"

	"github.com/gofiber/fiber/v2"
)

// AuthHandler provides HTTP handlers for authentication endpoints.
type AuthHandler struct {
	AuthService
}

// NewAuthHandler creates a new AuthHandler with the provided AuthService.
func NewAuthHandler(as AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: as,
	}
}

// Register handles user registration requests.
func (h *AuthHandler) Register(c *fiber.Ctx) error {

	ctx := c.Context()
	var req dto.RegisterRequest

	if err := c.BodyParser(&req); err != nil {
		log.Printf("Error parsing request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(
			err, "Failed to parse request body"))
	}

	// Validate the request
	if validationErr := utils.ValidateStruct(req); validationErr != nil {
		log.Printf("Validation error: %v", validationErr)
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(
			validationErr, "Validation failed"))
	}

	sess, err := store.Get(c)
	if err != nil {
		log.Printf("Error retrieving session: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(
			err, "Failed to retrieve session"))
	}

	res, err := h.AuthService.Register(ctx, &req, sess)
	if err != nil {
		log.Printf("Error during registration: %v", err)

		if errors.Is(err, errs.ErrUserAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(utils.ErrorResponse(
				err, "A user with this email address already exists"))
		}

		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(
			err, "Registration failed"))
	}

	return c.Status(fiber.StatusOK).JSON(utils.SuccessResponse(res, "User registered successfully"))
}

// Login handles user login requests.
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	ctx := c.Context()
	var req dto.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		log.Printf("Error parsing request body: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(
			err, "Failed to parse request body"))
	}

	// Validate the request
	if validationErr := utils.ValidateStruct(req); validationErr != nil {
		log.Printf("Validation error: %v", validationErr)
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(
			validationErr, "Validation failed"))
	}

	sess, err := store.Get(c)
	if err != nil {
		log.Printf("Error retrieving session: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(
			err, "Failed to retrieve session"))
	}

	loggedInUser, err := h.AuthService.Login(ctx, &req, sess)
	if err != nil {
		log.Printf("Error during login: %v", err)

		if errors.Is(err, errs.ErrUserNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(utils.ErrorResponse(
				err, "This user does not exist"))
		}

		if errors.Is(err, errs.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(utils.ErrorResponse(
				err, "Invalid email or password"))
		}

		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(
			err, "Login failed"))
	}

	return c.Status(fiber.StatusOK).JSON(utils.SuccessResponse(loggedInUser, "Login successful"))
}

// Logout handles user logout requests.
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	ctx := c.Context()
	var req dto.LogoutRequest

	sess, err := store.Get(c)
	if err != nil {
		log.Printf("Error retrieving session: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(
			err, "Failed to retrieve session"))
	}

	err = h.AuthService.Logout(ctx, &req, sess)
	if err != nil {
		log.Printf("Error deleting session: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(err, "The Session could not be removed"))
	}

	return c.Status(fiber.StatusOK).JSON(utils.SuccessResponse(nil, "Logout successful"))
}
