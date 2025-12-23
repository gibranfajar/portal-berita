package routes

import (
	"go-portalberita/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API CONNECTED SUCCESS"})
	})

	r.GET("/articles", handlers.GetArticles)
	r.GET("/articles/:id", handlers.GetArticle)
	r.POST("/articles", handlers.CreateArticle)
	r.PATCH("/articles/:id", handlers.UpdateArticle)
	r.DELETE("/articles/:id", handlers.DeleteArticle)
}
