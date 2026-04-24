package handlers

import (
	"cloud-price-compare/backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CompareFilter 对比查询筛选条件
type CompareFilter struct {
	Vendor      *string `json:"vendor"`
	Region      *string `json:"region"`
	Series      *string `json:"series"`
	Type        *string `json:"type"` // 新增：CPU / GPU 类型筛选
	ServiceType string  `json:"service_type"`
}

// CompareRequest 对比查询请求
type CompareRequest struct {
	Filters []CompareFilter `json:"filters"`
}

// CompareResponse 对比查询响应
type CompareResponse struct {
	ServiceType string        `json:"service_type"`
	Results     []interface{} `json:"results"`
}

// CompareProducts 对比查询接口
// POST /api/compare
// 根据多个筛选条件（每个厂商一个条件）查询匹配的产品，用于对比
func CompareProducts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置UTF-8编码头，解决中文乱码问题
		c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		var req CompareRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if len(req.Filters) == 0 {
			c.JSON(http.StatusOK, CompareResponse{
				ServiceType: "",
				Results:     []interface{}{},
			})
			return
		}

		serviceType := req.Filters[0].ServiceType
		results := make([]interface{}, 0, len(req.Filters))

		for _, filter := range req.Filters {
			var err error

			switch serviceType {
			case "compute":
				var instances []models.ComputeInstance
				query := db.Model(&models.ComputeInstance{})

				if filter.Vendor != nil {
					query = query.Where("vendor = ?", *filter.Vendor)
				}
				if filter.Region != nil {
					query = query.Where("region = ?", *filter.Region)
				}
				if filter.Series != nil {
					query = query.Where("series = ?", *filter.Series)
				}
				if filter.Type != nil {
					query = query.Where("type = ?", *filter.Type)
				}

				err = query.Find(&instances).Error
				if len(instances) > 0 {
					for _, inst := range instances {
						results = append(results, inst)
					}
				}

			case "block_storage":
				var blocks []models.BlockStorage
				query := db.Model(&models.BlockStorage{})

				if filter.Vendor != nil {
					query = query.Where("vendor = ?", *filter.Vendor)
				}
				if filter.Region != nil {
					query = query.Where("region = ?", *filter.Region)
				}
				if filter.Series != nil {
					query = query.Where("series = ?", *filter.Series)
				}

				err = query.Find(&blocks).Error
				for _, b := range blocks {
					results = append(results, b)
				}

			case "object_storage":
				var objects []models.ObjectStorage
				query := db.Model(&models.ObjectStorage{})

				if filter.Vendor != nil {
					query = query.Where("vendor = ?", *filter.Vendor)
				}
				if filter.Region != nil {
					query = query.Where("region = ?", *filter.Region)
				}

				err = query.Find(&objects).Error
				for _, o := range objects {
					results = append(results, o)
				}

			case "llm_token":
				var llms []models.LLMToken
				query := db.Model(&models.LLMToken{})

				if filter.Vendor != nil {
					query = query.Where("vendor = ?", *filter.Vendor)
				}

				err = query.Find(&llms).Error
				for _, l := range llms {
					results = append(results, l)
				}

			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service_type"})
				return
			}

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"code": 0,
			"data": CompareResponse{
				ServiceType: serviceType,
				Results:     results,
			},
		})
	}
}
