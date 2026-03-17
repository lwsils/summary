package exam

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

// Exam相关接口

func (h *Handler) CreateExam(c echo.Context) error {
	var req CreateExamRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	exam, err := h.service.CreateExam(c.Request().Context(), &req)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to create exam",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    exam,
	})
}

func (h *Handler) ListExams(c echo.Context) error {
	exams, err := h.service.ListExams(c.Request().Context())
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to fetch exams",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    exams,
	})
}

func (h *Handler) GetExam(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid exam ID",
		})
	}

	exam, err := h.service.GetExam(c.Request().Context(), id)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Exam not found",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    exam,
	})
}

func (h *Handler) UpdateExam(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid exam ID",
		})
	}

	var req UpdateExamRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	exam, err := h.service.UpdateExam(c.Request().Context(), id, &req)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to update exam",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    exam,
	})
}

func (h *Handler) DeleteExam(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid exam ID",
		})
	}

	if err := h.service.DeleteExam(c.Request().Context(), id); err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to delete exam",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    map[string]string{"message": "Exam deleted successfully"},
	})
}

// Question相关接口

func (h *Handler) CreateQuestion(c echo.Context) error {
	examID, err := strconv.Atoi(c.FormValue("exam_id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid exam ID",
		})
	}

	file, err := c.FormFile("image")
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Image file is required",
		})
	}

	question, err := h.service.CreateQuestion(c.Request().Context(), examID, file)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": err.Error(),
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    question,
	})
}

func (h *Handler) ListQuestions(c echo.Context) error {
	var examID *int
	if examIDStr := c.QueryParam("exam_id"); examIDStr != "" {
		id, err := strconv.Atoi(examIDStr)
		if err == nil {
			examID = &id
		}
	}

	questions, err := h.service.ListQuestions(c.Request().Context(), examID)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to fetch questions",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    questions,
	})
}

func (h *Handler) GetQuestion(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid question ID",
		})
	}

	question, err := h.service.GetQuestion(c.Request().Context(), id)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Question not found",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    question,
	})
}

func (h *Handler) UpdateQuestion(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid question ID",
		})
	}

	var req UpdateQuestionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid request",
		})
	}

	question, err := h.service.UpdateQuestion(c.Request().Context(), id, &req)
	if err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to update question",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    question,
	})
}

func (h *Handler) DeleteQuestion(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(400, map[string]interface{}{
			"code":    400,
			"message": "Invalid question ID",
		})
	}

	if err := h.service.DeleteQuestion(c.Request().Context(), id); err != nil {
		return c.JSON(500, map[string]interface{}{
			"code":    500,
			"message": "Failed to delete question",
		})
	}

	return c.JSON(200, map[string]interface{}{
		"code":    0,
		"message": "success",
		"data":    map[string]string{"message": "Question deleted successfully"},
	})
}
