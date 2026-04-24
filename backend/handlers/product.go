package handlers

import (
	"cloud-price-compare/backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ProductQueryRequest 产品查询请求
type ProductQueryRequest struct {
	ServiceType string `json:"service_type" form:"service_type"`
	Vendor      string `json:"vendor" form:"vendor"`
	Region      string `json:"region" form:"region"`
	Series      string `json:"series" form:"series"`
}

// GetProducts 获取产品列表
// GET /api/products 查询产品
// 根据服务类型、厂商、区域、系列筛选
func GetProducts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置UTF-8编码头，解决中文乱码问题
		c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		var req ProductQueryRequest
		if err := c.ShouldBindQuery(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var result interface{}
		var queryErr error

		// 根据服务类型查询不同表
		switch req.ServiceType {
		case "compute":
			var instances []models.ComputeInstance
			query := db.Model(&models.ComputeInstance{})

			if req.Vendor != "" {
				query = query.Where("vendor = ?", req.Vendor)
			}
			if req.Region != "" {
				query = query.Where("region = ?", req.Region)
			}
			if req.Series != "" {
				query = query.Where("series = ?", req.Series)
			}

			queryErr = query.Find(&instances).Error
			result = instances

		case "block_storage":
			var blocks []models.BlockStorage
			query := db.Model(&models.BlockStorage{})

			if req.Vendor != "" {
				query = query.Where("vendor = ?", req.Vendor)
			}
			if req.Region != "" {
				query = query.Where("region = ?", req.Region)
			}
			if req.Series != "" {
				query = query.Where("series = ?", req.Series)
			}

			queryErr = query.Find(&blocks).Error
			result = blocks

		case "object_storage":
			var objects []models.ObjectStorage
			query := db.Model(&models.ObjectStorage{})

			if req.Vendor != "" {
				query = query.Where("vendor = ?", req.Vendor)
			}
			if req.Region != "" {
				query = query.Where("region = ?", req.Region)
			}

			queryErr = query.Find(&objects).Error
			result = objects

		case "llm_token":
			var llms []models.LLMToken
			query := db.Model(&models.LLMToken{})

			if req.Vendor != "" {
				query = query.Where("vendor = ?", req.Vendor)
			}

			queryErr = query.Find(&llms).Error
			result = llms

		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service_type"})
			return
		}

		if queryErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": queryErr.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"service_type": req.ServiceType,
			"data":         result,
			"total":        countResult(result),
		})
	}
}

// countResult 统计结果数量
func countResult(result interface{}) int {
	switch v := result.(type) {
	case []models.ComputeInstance:
		return len(v)
	case []models.BlockStorage:
		return len(v)
	case []models.ObjectStorage:
		return len(v)
	case []models.LLMToken:
		return len(v)
	default:
		return 0
	}
}
