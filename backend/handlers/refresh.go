package handlers

import (
	"cloud-price-compare/backend/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RefreshRequest 刷新请求
// 如果 vendor 不为空，只清空该厂商数据
// 如果 serviceType 不为空，只清空该服务类型数据
// 都为空则清空全部数据重新抓取
type RefreshRequest struct {
	Vendor       *string `json:"vendor"`
	ServiceType  *string `json:"service_type"`
}

// RefreshResponse 刷新响应
type RefreshResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Vendor  *string `json:"vendor"`
	ServiceType *string `json:"service_type"`
}

// RefreshTask 刷新任务
type RefreshTask struct {
	Vendor      string
	ServiceType string
}

// RefreshData 触发数据刷新
// POST /api/refresh
// 清空指定范围的数据，触发后台异步重新抓取
func RefreshData(db *gorm.DB, refreshTrigger chan<- RefreshTask) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置UTF-8编码头，解决中文乱码问题
		c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		var req RefreshRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 执行清空操作
		var message string
		err := clearDataByScope(db, req.Vendor, req.ServiceType)
		if err != nil {
			log.Printf("Failed to clear data: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// 构造响应消息
		switch {
		case req.Vendor != nil && req.ServiceType != nil:
			message = "Cleared " + *req.Vendor + " " + *req.ServiceType + " data. Refresh started."
		case req.Vendor != nil:
			message = "Cleared all data for vendor " + *req.Vendor + ". Refresh started."
		case req.ServiceType != nil:
			message = "Cleared all data for service type " + *req.ServiceType + ". Refresh started."
		default:
			message = "Cleared all data. Full refresh started."
		}

		// 触发后台刷新（通过channel通知刷新管理器）
		vendor := ""
		serviceType := ""
		if req.Vendor != nil {
			vendor = *req.Vendor
		}
		if req.ServiceType != nil {
			serviceType = *req.ServiceType
		}
		
		select {
		case refreshTrigger <- RefreshTask{Vendor: vendor, ServiceType: serviceType}:
			log.Printf("Refresh triggered successfully: vendor=%s, serviceType=%s", vendor, serviceType)
		default:
			log.Println("Refresh trigger channel full, refresh already in progress")
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"code": 0,
			"data": RefreshResponse{
				Status:      "ok",
				Message:     message,
				Vendor:      req.Vendor,
				ServiceType: req.ServiceType,
			},
		})
	}
}

// clearDataByScope 根据范围清空数据
func clearDataByScope(db *gorm.DB, vendor *string, serviceType *string) error {
	if vendor == nil && serviceType == nil {
		// 清空全部表
		if err := db.Exec("DELETE FROM compute_instances").Error; err != nil {
			return err
		}
		if err := db.Exec("DELETE FROM block_storages").Error; err != nil {
			return err
		}
		if err := db.Exec("DELETE FROM object_storages").Error; err != nil {
			return err
		}
		if err := db.Exec("DELETE FROM llmtokens").Error; err != nil {
			return err
		}
		log.Println("Cleared all data from all tables")
		return nil
	}

	// 按服务类型清空
	if serviceType != nil {
		switch *serviceType {
		case "compute":
			if vendor != nil {
				db.Where("vendor = ?", *vendor).Delete(&models.ComputeInstance{})
			} else {
				db.Exec("DELETE FROM compute_instances")
			}
		case "block_storage":
			if vendor != nil {
				db.Where("vendor = ?", *vendor).Delete(&models.BlockStorage{})
			} else {
				db.Exec("DELETE FROM block_storages")
			}
		case "object_storage":
			if vendor != nil {
				db.Where("vendor = ?", *vendor).Delete(&models.ObjectStorage{})
			} else {
				db.Exec("DELETE FROM object_storages")
			}
		case "llm_token":
			if vendor != nil {
				db.Where("vendor = ?", *vendor).Delete(&models.LLMToken{})
			} else {
				db.Exec("DELETE FROM llmtokens")
			}
		}
		return db.Error
	}

	// 按厂商清空所有服务类型
	if vendor != nil {
		db.Where("vendor = ?", *vendor).Delete(&models.ComputeInstance{})
		db.Where("vendor = ?", *vendor).Delete(&models.BlockStorage{})
		db.Where("vendor = ?", *vendor).Delete(&models.ObjectStorage{})
		db.Where("vendor = ?", *vendor).Delete(&models.LLMToken{})
		log.Printf("Cleared all data for vendor: %s", *vendor)
		return db.Error
	}

	return nil
}
