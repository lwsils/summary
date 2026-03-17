package ai

import (
	"strconv"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GenerateSolution(c echo.Context) error {
	questionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid question ID",
		})
	}

	solution, err := h.service.GenerateSolution(c.Request().Context(), questionID)
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    solution,
	})
}

func (h *Handler) GetSolution(c echo.Context) error {
	questionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid question ID",
		})
	}

	solution, err := h.service.GetSolution(c.Request().Context(), questionID)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "AI solution not found",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    solution,
	})
}

func (h *Handler) RegenerateSolution(c echo.Context) error {
	questionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid question ID",
		})
	}

	solution, err := h.service.RegenerateSolution(c.Request().Context(), questionID)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    solution,
	})
}

func (h *Handler) UpdateSolution(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid solution ID",
		})
	}

	var req UpdateSolutionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	solution, err := h.service.UpdateSolution(c.Request().Context(), id, &req)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to update AI solution",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    solution,
	})
}
