package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/repository"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	users      *repository.UserRepository
	scoreboard *repository.ScoreboardRepository
}

func NewUserHandler(users *repository.UserRepository, scoreboard *repository.ScoreboardRepository) *UserHandler {
	return &UserHandler{users: users, scoreboard: scoreboard}
}

type createUserRequest struct {
	Username string `json:"username"`
}

func (h *UserHandler) Create(c echo.Context) error {
	var req createUserRequest
	if err := c.Bind(&req); err != nil {
		return jsonError(c, http.StatusBadRequest, "invalid body")
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" {
		return jsonError(c, http.StatusBadRequest, "username is required")
	}

	u, err := h.users.Create(req.Username)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			return jsonError(c, http.StatusConflict, "username already exists")
		}
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}

	if err := h.scoreboard.Initialize(u.UserID); err != nil {
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, u)
}

func (h *UserHandler) Get(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return jsonError(c, http.StatusBadRequest, "invalid id")
	}
	u, err := h.users.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return jsonError(c, http.StatusNotFound, "user not found")
		}
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, u)
}

func (h *UserHandler) GetByUsername(c echo.Context) error {
	u, err := h.users.GetByUsername(c.Param("username"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return jsonError(c, http.StatusNotFound, "user not found")
		}
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, u)
}

func (h *UserHandler) List(c echo.Context) error {
	users, err := h.users.List()
	if err != nil {
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, users)
}

func (h *UserHandler) Delete(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return jsonError(c, http.StatusBadRequest, "invalid id")
	}
	if err := h.users.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return jsonError(c, http.StatusNotFound, "user not found")
		}
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "deleted"})
}

func jsonError(c echo.Context, status int, msg string) error {
	return c.JSON(status, map[string]string{"error": msg})
}
