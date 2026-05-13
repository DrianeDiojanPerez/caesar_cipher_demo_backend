package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/repository"
	"github.com/labstack/echo/v4"
)

type ScoreboardHandler struct {
	scoreboard *repository.ScoreboardRepository
}

func NewScoreboardHandler(s *repository.ScoreboardRepository) *ScoreboardHandler {
	return &ScoreboardHandler{scoreboard: s}
}

type addResultsRequest struct {
	IsCorrect   bool    `json:"is_correct"`
	TimeSeconds float64 `json:"time_seconds"`
	Points      int     `json:"points"`
}

func (h *ScoreboardHandler) Top(c echo.Context) error {
	limit := 10
	if l := c.QueryParam("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	boards, err := h.scoreboard.Top(limit)
	if err != nil {
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, boards)
}

func (h *ScoreboardHandler) GetByUser(c echo.Context) error {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		return jsonError(c, http.StatusBadRequest, "invalid user_id")
	}
	s, err := h.scoreboard.GetByUserID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return jsonError(c, http.StatusNotFound, "scoreboard not found")
		}
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, s)
}

func (h *ScoreboardHandler) AddResults(c echo.Context) error {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err != nil {
		return jsonError(c, http.StatusBadRequest, "invalid user_id")
	}
	var req addResultsRequest
	if err := c.Bind(&req); err != nil {
		return jsonError(c, http.StatusBadRequest, "invalid body")
	}
	if req.TimeSeconds < 0 || req.Points < 0 {
		return jsonError(c, http.StatusBadRequest, "values must be non-negative")
	}
	s, err := h.scoreboard.AddResults(userID, req.IsCorrect, req.TimeSeconds, req.Points)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return jsonError(c, http.StatusNotFound, "scoreboard not found for user")
		}
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, s)
}

func (h *ScoreboardHandler) Reset(c echo.Context) error {
	userID, err := strconv.ParseInt(c.Param("user_id"), 10, 64)

	if err != nil {
		return jsonError(c, http.StatusBadRequest, "invalid user_id")
	}
	s, err := h.scoreboard.Reset(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return jsonError(c, http.StatusNotFound, "scoreboard not found")
		}
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, s)
}
