package handlers

import (
	"go-portalberita/database"
	"go-portalberita/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

/*
Fungsi untuk memanggil data keseluruhan dari articles
*/
func GetArticles(c *gin.Context) {
	var articles []models.Article
	database.DB.Find(&articles)
	c.JSON(http.StatusOK, gin.H{"data": articles})
}

/*
Fungsi untuk menambahkan article baru
*/
func CreateArticle(c *gin.Context) {
	var article models.Article
	if err := c.ShouldBindJSON(&article); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&article)
	c.JSON(http.StatusOK, gin.H{"message": "Article created successfully", "data": article})
}

/*
Fungsi untuk memanggil data terpilih dari article berdasarkan data id
*/
func GetArticle(c *gin.Context) {
	id := c.Param("id")

	var article models.Article
	if err := database.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": article})
}

/*
Fungsi untuk mengubah data article berdasarkan data id
*/
func UpdateArticle(c *gin.Context) {
	id := c.Param("id")

	var article models.Article
	if err := database.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}

	var input models.Article
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	database.DB.Model(&article).Updates(input)

	c.JSON(http.StatusOK, gin.H{"message": "Article updated successfully", "data": article})
}

/*
Fungsi untuk menghapus data article berdasarkan data id
*/
func DeleteArticle(c *gin.Context) {
	id := c.Param("id")

	var article models.Article
	if err := database.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Record not found!"})
		return
	}

	database.DB.Delete(&article)

	c.JSON(http.StatusOK, gin.H{"message": "Article deleted successfully"})
}
