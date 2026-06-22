package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"application/config"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()

	if err != nil {
		log.Fatal("gagal load file.env", err)

	}

	config.ConnectDatabase()

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
			"message": "server nyala!",
		})
	})

	go func() {
		port := os.Getenv("PORT")
		if err := app.Listen(":" + port); err != nil {
			log.Fatal("server error:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server Berhenti...")

	if err := app.Shutdown(); err != nil {
		log.Fatal("gagal shutdown", err)
	}

	log.Println("Server berhasil shutdown dengan bersih!")

}
