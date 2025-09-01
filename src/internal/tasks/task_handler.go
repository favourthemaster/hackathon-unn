package tasks

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"hackathon-unn/src/internal/dto"
	"hackathon-unn/src/utils"
)

type TaskHandler struct {
	Service TaskService
}

func NewTaskHandler(s TaskService) *TaskHandler {
	return &TaskHandler{Service: s}
}

func (h *TaskHandler) CreateTask(c *fiber.Ctx) error {
	var req dto.CreateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(err, "invalid body"))
	}
	if vErr := utils.ValidateStruct(req); vErr != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(vErr, "validation failed"))
	}
	ownerID := c.Locals("userID").(uuid.UUID)
	t, err := h.Service.CreateTask(c.Context(), ownerID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(err, "could not create task"))
	}
	resp := dto.TaskResponse{ID: t.ID, OwnerID: t.OwnerID, Title: t.Title, Status: t.Status}
	return c.Status(fiber.StatusCreated).JSON(utils.SuccessResponse(resp, "task created"))
}

func (h *TaskHandler) ListTasks(c *fiber.Ctx) error {
	ownerID := c.Locals("userID").(uuid.UUID)
	ts, err := h.Service.ListTasks(c.Context(), ownerID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(err, "could not list tasks"))
	}
	res := make([]dto.TaskResponse, 0, len(ts))
	for _, t := range ts {
		res = append(res, dto.TaskResponse{ID: t.ID, OwnerID: t.OwnerID, Title: t.Title, Status: t.Status})
	}
	return c.JSON(utils.SuccessResponse(res, "tasks retrieved"))
}

func (h *TaskHandler) GetTask(c *fiber.Ctx) error {
	ownerID := c.Locals("userID").(uuid.UUID)
	idParam := c.Params("id")
	tid, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(err, "invalid id"))
	}
	t, err := h.Service.GetTask(c.Context(), ownerID, tid)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(utils.ErrorResponse(err, "task not found"))
	}
	resp := dto.TaskResponse{ID: t.ID, OwnerID: t.OwnerID, Title: t.Title, Status: t.Status}
	return c.JSON(utils.SuccessResponse(resp, "task retrieved"))
}

func (h *TaskHandler) UpdateTask(c *fiber.Ctx) error {
	ownerID := c.Locals("userID").(uuid.UUID)
	idParam := c.Params("id")
	tid, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(err, "invalid id"))
	}
	var req dto.UpdateTaskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(err, "invalid body"))
	}
	if vErr := utils.ValidateStruct(req); vErr != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(vErr, "validation failed"))
	}
	t, err := h.Service.UpdateTask(c.Context(), ownerID, tid, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(err, "could not update task"))
	}
	resp := dto.TaskResponse{ID: t.ID, OwnerID: t.OwnerID, Title: t.Title, Status: t.Status}
	return c.JSON(utils.SuccessResponse(resp, "task updated"))
}

func (h *TaskHandler) DeleteTask(c *fiber.Ctx) error {
	ownerID := c.Locals("userID").(uuid.UUID)
	idParam := c.Params("id")
	tid, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(utils.ErrorResponse(err, "invalid id"))
	}
	if err := h.Service.DeleteTask(c.Context(), ownerID, tid); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(utils.ErrorResponse(err, "could not delete task"))
	}
	return c.JSON(utils.SuccessResponse(nil, "task deleted"))
}
