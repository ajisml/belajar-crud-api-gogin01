package main

import (
	"gogin01/db"
	"gogin01/handlers"
	"gogin01/models"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	var err error
	if err = godotenv.Load(); err != nil {
		log.Fatalf("Error load file .env\n")
	}
	database := db.DB()

	if err = database.AutoMigrate(&models.Book{}); err != nil {
		log.Fatalf("Failed auto migrate: %v", err)
	}
	router := gin.Default()

	BookHandler := handlers.NewBookHandler(database)
	api := router.Group("/api")
	{
		api.GET("/books", BookHandler.GetBooks)
	}

	// fmt.Println(os.Getenv("APP_PORT"))
	if err = router.Run(":" + os.Getenv("APP_PORT")); err != nil {
		log.Fatalf(`Failed running server: %v`, err)
	}
}
