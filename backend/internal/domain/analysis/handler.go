package analysis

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

func (h *Handler) CreateCategory(c echo.Context) error {
	var req CreateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	category, err := h.service.CreateCategory(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to create category",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    category,
	})
}

func (h *Handler) ListCategories(c echo.Context) error {
	categories, err := h.service.ListCategories(c.Request().Context())
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to fetch categories",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    categories,
	})
}

func (h *Handler) InitDefaultCategories(c echo.Context) error {
	if err := h.service.InitDefaultCategories(c.Request().Context()); err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": err.Error(),
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    map[string]string{"message": "Default categories initialized"},
	})
}

func (h *Handler) AddErrorAnalysis(c echo.Context) error {
	var req CreateAnalysisRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	analysisRecord, err := h.service.AddErrorAnalysis(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to add error analysis",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    analysisRecord,
	})
}

func (h *Handler) GetQuestionAnalysis(c echo.Context) error {
	questionID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid question ID",
		})
	}

	analyses, err := h.service.GetQuestionAnalysis(c.Request().Context(), questionID)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to fetch error analysis",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    analyses,
	})
}
