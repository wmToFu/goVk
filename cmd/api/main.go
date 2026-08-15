package main

import (
	"context"
	"goVkMessanger/internal/app"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// Загружаем переменные из .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
