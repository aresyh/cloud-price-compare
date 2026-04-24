package handlers

import (
	"cloud-price-compare/backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetNews 获取新闻列表
func GetNews(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")

		var news []models.News
		// 获取最新100条新闻，按发布时间倒序
		db.Order("published_at DESC").Limit(100).Find(&news)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"code":    0,
			"data":    news,
		})
	}
}
