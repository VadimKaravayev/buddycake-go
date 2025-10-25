package main

import (
	"events-rest-app/db"
	"events-rest-app/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Println("warning: .env file not found")
	}
	db.InitDB()
	router := gin.Default()

	routes.RegisterRoutes(router)

	router.Run(":8080")
}
