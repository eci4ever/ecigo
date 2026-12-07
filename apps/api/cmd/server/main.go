package main

import (
	"context"
	"ecigo/api/internal/server"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	app := server.New(db)
	app.Use("/", static.New("./web-dist", static.Config{
		NotFoundHandler: func(c fiber.Ctx) error { return c.SendFile("./web-dist/index.html") },
	}))
	log.Fatal(app.Listen("0.0.0.0:" + port))
}
