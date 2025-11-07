package main

import (
	"fmt"
	"go-auth/models"
	"go-auth/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// create gin instance

	r := gin.Default()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config := models.Config{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}

	fmt.Println("DB Config: ", config)

	// init db
	models.InitDB(config)

	// r.Use(middlewares.IsAuthorised())
	// load routes
	routes.AuthRoutes(r)

	// run server
	r.Run(":8080")

}
