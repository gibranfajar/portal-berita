package main

import (
	"go-portalberita/config"
	"go-portalberita/database"
	"go-portalberita/models"
	"go-portalberita/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()
	database.Connect()

	database.DB.AutoMigrate(&models.Article{})

	r := gin.Default()
	routes.RegisterRoutes(r)

	r.Run(":8080")
}
