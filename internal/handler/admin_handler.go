package handler

import (
	"net/http"
	"os"

	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/repository"
	"github.com/labstack/echo/v4"
)

type AdminHandler struct {
	users      *repository.UserRepository
	scoreboard *repository.ScoreboardRepository
}

func NewAdminHandler(users *repository.UserRepository, scoreboard *repository.ScoreboardRepository) *AdminHandler {
	return &AdminHandler{users: users, scoreboard: scoreboard}
}

// ResetDB drops all rows from scoreboard and users. Requires the
// X-Admin-Key header to match the RESET_DB_KEY env var.
func (h *AdminHandler) ResetDB(c echo.Context) error {
	expected := os.Getenv("RESET_DB_KEY")
	if expected == "" {
		return jsonError(c, http.StatusServiceUnavailable, "reset endpoint is not configured")
	}
	if c.Request().Header.Get("X-Admin-Key") != expected {
		return jsonError(c, http.StatusUnauthorized, "invalid admin key")
	}

	if err := h.scoreboard.DeleteAll(); err != nil {
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	if err := h.users.DeleteAll(); err != nil {
		return jsonError(c, http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "database reset"})
}
