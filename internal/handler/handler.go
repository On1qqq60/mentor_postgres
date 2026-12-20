package handler

import (
	"errors"
	"short_url/internal/models"
	"short_url/internal/render"
	"short_url/internal/service"

	"github.com/google/uuid"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

type urlHandler struct {
	srv service.URLService
}

func NewHandlerURL(srv service.URLService) *urlHandler {
	return &urlHandler{srv: srv}
}

func SetupApp(h *urlHandler, user, password string) *fiber.App {
	app := fiber.New()
	auth := basicauth.New(basicauth.Config{
		Users: map[string]string{
			user: password,
		},
		Unauthorized: func(c *fiber.Ctx) error {
			render.Status(c, fiber.StatusUnauthorized)
			return render.JSON(c, models.ErrorResponse{Error: "unauthorized"})
		},
	})

	api := app.Group("/urls", auth)
	api.Post("/", h.CreateURLHandler)
	api.Get("/", h.GiveAllURLHandler)
	api.Get("/:id", h.GiveByIDURLHandler)
	api.Put("/:id", h.UpdateURLHandler)
	api.Delete("/:id", h.DeleteURLHandler)
	app.Get("/:end", h.RedirectByShortURLHandler)

	return app
}

func (h *urlHandler) CreateURLHandler(c *fiber.Ctx) error {
	var req models.CreateReqDTO
	if err := c.BodyParser(&req); err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	url, err := h.srv.CreateShortURL(c.UserContext(), req.InputURL, req.Alias)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusCreated)
	return render.JSON(c, models.CreateResDTO{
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
		return writeServiceError(c, err)
	}

	return c.Redirect(inputURL, fiber.StatusFound)
}

func (h *urlHandler) GiveAllURLHandler(c *fiber.Ctx) error {
	urls, err := h.srv.GiveAllShortURL(c.UserContext())
	if err != nil {
		return writeServiceError(c, err)
	}

	if urls == nil {
		urls = []models.URL{}
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, urls)
}

func (h *urlHandler) GiveByIDURLHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, models.ErrorResponse{
			Error: "Невалидный id",
		})
	}

	url, err := h.srv.GiveURLByID(c.UserContext(), id)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, url)
}

func (h *urlHandler) UpdateURLHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, models.ErrorResponse{
			Error: "Невалидный id",
		})
	}

	var req models.UpdateReqDTO
	if err := c.BodyParser(&req); err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, models.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	url, err := h.srv.UpdateShortURL(c.UserContext(), id, req.InputURL, req.Alias)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, url)
}

func (h *urlHandler) DeleteURLHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, models.ErrorResponse{
			Error: "Невалидный id",
		})
	}

	err = h.srv.DeleteShortURL(c.UserContext(), id)
	if err != nil {
		return writeServiceError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func writeServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidRequest):
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, models.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service.ErrAliasTaken):
		render.Status(c, fiber.StatusConflict)
		return render.JSON(c, models.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service.ErrNotFound):
		render.Status(c, fiber.StatusNotFound)
		return render.JSON(c, models.ErrorResponse{Error: err.Error()})
	default:
		render.Status(c, fiber.StatusInternalServerError)
		return render.JSON(c, models.ErrorResponse{Error: "internal error"})
	}
}
