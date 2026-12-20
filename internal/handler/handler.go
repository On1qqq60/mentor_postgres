package handler

import (
	"short_url/internal/models"
	"short_url/internal/service"

	"github.com/google/uuid"

	"github.com/gofiber/fiber/v2"
)

type urlHandler struct {
	srv service.URLService
}

func NewHandlerURL(srv service.URLService) *urlHandler {
	return &urlHandler{srv: srv}
}

func (h *urlHandler) CreateURLHandler(c *fiber.Ctx) error {
	var req models.CreateReqDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	url, err := h.srv.CreateShortURL(c.UserContext(), req.InputURL)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.CreateResDTO{
		ID:        url.ID,
		InputURL:  url.InputURL,
		ShortCode: url.ShortCode,
		CreatedAt: url.CreatedAt,
	})
}

func (h *urlHandler) RedirectByShortURLHandler(c *fiber.Ctx) error {
	code := c.Params("end")

	inputURL, err := h.srv.GiveInputURLByCode(c.UserContext(), code)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Redirect(inputURL, fiber.StatusFound)
}

func (h *urlHandler) GiveAllURLHandler(c *fiber.Ctx) error {
	urls, err := h.srv.GiveAllShortURL(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	if urls == nil {
		urls = []models.URL{}
	}

	return c.Status(fiber.StatusOK).JSON(urls)
}

func (h *urlHandler) GiveByIDURLHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный id",
		})
	}

	url, err := h.srv.GiveURLByID(c.UserContext(), id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(url)
}

func (h *urlHandler) DeleteURLHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Невалидный id",
		})
	}

	err = h.srv.DeleteShortURL(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
