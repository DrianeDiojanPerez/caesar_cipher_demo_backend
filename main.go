package main

import (
	"log"
	"net/http"
	"os"

	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/db"
	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/handler"
	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/repository"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// In local/dev, source variables from .env. In production (e.g. Fly),
	// values come from real env / secrets and we skip the .env file.
	if os.Getenv("APP_ENV") != "production" {
		if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
			log.Printf("warning: could not load .env: %v", err)
		}
	}

	conn, err := db.Open()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	if err := db.Migrate(conn); err != nil {
		panic(err)
	}

	userRepo := repository.NewUserRepository(conn)
	scoreboardRepo := repository.NewScoreboardRepository(conn)

	userH := handler.NewUserHandler(userRepo, scoreboardRepo)
	scoreboardH := handler.NewScoreboardHandler(scoreboardRepo)
	adminH := handler.NewAdminHandler(userRepo, scoreboardRepo)
	docsH := handler.NewDocsHandler()

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"message": "caesar cipher demo API",
		})
	})

	// API docs (Scalar viewer + OpenAPI spec)
	e.GET("/docs", docsH.UI)
	e.GET("/openapi.yaml", docsH.Spec)

	// Users
	e.POST("/users", userH.Create)

	// Scoreboard
	e.GET("/scoreboard", scoreboardH.Top)
	e.GET("/scoreboard/:user_id", scoreboardH.GetByUser)
	e.POST("/scoreboard/:user_id/results", scoreboardH.AddResults)
	e.POST("/scoreboard/:user_id/reset", scoreboardH.Reset)

	// Admin
	e.POST("/admin/reset-db", adminH.ResetDB)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
