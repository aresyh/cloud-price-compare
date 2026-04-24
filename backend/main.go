package main

import (
	"cloud-price-compare/backend/handlers"
	"cloud-price-compare/backend/models"
	"cloud-price-compare/backend/scrapers"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting Cloud Price Comparison System...")

	// 初始化数据库
	db, err := models.InitDB("../data/cloud-prices.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	_ = db // 暂存，后续使用
	log.Println("Database initialized successfully")

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// 配置CORS允许前端访问
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// 刷新触发channel - 传递刷新参数
	refreshTrigger := make(chan handlers.RefreshTask, 1)

	// 注册API路由
	api := r.Group("/api")
	{
		api.GET("/config", handlers.GetConfig(db))
		api.GET("/products", handlers.GetProducts(db))
		api.POST("/compare", handlers.CompareProducts(db))
		api.POST("/refresh", handlers.RefreshData(db, refreshTrigger))
		api.GET("/news", handlers.GetNews(db))
	}

	// 创建抓取管理器
	scraperManager := scrapers.NewManager(db)
	log.Println("Scraper manager initialized")

	// 配置刷新处理，当收到刷新请求触发抓取
	go func() {
		for task := range refreshTrigger {
			log.Printf("Received refresh trigger: vendor=%s, serviceType=%s, starting scraping...", task.Vendor, task.ServiceType)
			scraperManager.StartScraping(task.Vendor, task.ServiceType)
		}
	}()

	// 已禁用启动时自动抓取数据，改为用户在前端手动触发
	// 异步启动初始数据抓取
	// go func() {
	// 	log.Println("Starting background initial data scraping...")
	// 	scraperManager.StartScraping("", "")
	// 	log.Println("Background scraping started")
	// }()
	log.Println("Auto-scraping on startup is disabled. Please trigger refresh manually via frontend.")

	// 启动服务器
	log.Println("Server starting on 0.0.0.0:8080")
	log.Printf("API is available at http://0.0.0.0:8080/api\n")
	err = r.Run("0.0.0.0:8080")
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
