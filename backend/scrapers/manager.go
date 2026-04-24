package scrapers

import (
	"cloud-price-compare/backend/models"
	"log"
	"sync"

	"gorm.io/gorm"
)

// Manager 抓取管理器
type Manager struct {
	scrapers []Scraper
	db       *gorm.DB
}

// NewManager 创建抓取管理器
func NewManager(db *gorm.DB) *Manager {
	m := &Manager{
		db:       db,
		scrapers: make([]Scraper, 0),
	}

	// 注册所有已实现的抓取器
	m.registerScraper(NewHuaweiScraper(db))
	m.registerScraper(NewAlibabaScraper(db))
	m.registerScraper(NewAWSScraper(db))
	m.registerScraper(NewLLMScraper(db))
	m.registerScraper(NewNewsScraper(db))

	return m
}

// registerScraper 注册抓取器
func (m *Manager) registerScraper(s Scraper) {
	m.scrapers = append(m.scrapers, s)
}

// GetScrapers 获取所有抓取器
func (m *Manager) GetScrapers() []Scraper {
	return m.scrapers
}

// GetScrapersByFilter 根据筛选条件获取抓取器
// 如果 vendor 为空，不按厂商筛选
// 如果 serviceType 为空，不按服务类型筛选
// ✅ TargetService='all' 的 scraper 可以匹配任何 serviceType
func (m *Manager) GetScrapersByFilter(vendor string, serviceType string) []Scraper {
	var filtered []Scraper
	for _, s := range m.scrapers {
		match := true
		if vendor != "" && s.Name() != vendor {
			match = false
		}
		// 如果指定了 serviceType，只有当 TargetService 匹配或者是 'all' 才命中
		if serviceType != "" && s.TargetService() != serviceType && s.TargetService() != "all" {
			match = false
		}
		if match {
			filtered = append(filtered, s)
		}
	}
	return filtered
}

// StartScraping 启动抓取，根据筛选条件
// 异步执行，不阻塞
func (m *Manager) StartScraping(vendor string, serviceType string) {
	go func() {
		scrapers := m.GetScrapersByFilter(vendor, serviceType)
		if len(scrapers) == 0 {
			log.Printf("No scrapers match filter: vendor=%s, serviceType=%s\n", vendor, serviceType)
			return
		}

		log.Printf("Starting scraping for %d scrapers...\n", len(scrapers))

		// 清除对应数据
		m.clearData(vendor, serviceType)

		// 并发执行抓取
		var wg sync.WaitGroup
		for _, s := range scrapers {
			wg.Add(1)
			go func(scraper Scraper) {
				defer wg.Done()
				log.Printf("Starting scraper: %s (%s)\n", scraper.Name(), scraper.TargetService())
				err := scraper.Scrape()
				if err != nil {
					log.Printf("Scraper %s failed: %v\n", scraper.Name(), err)
				} else {
					log.Printf("Scraper %s completed successfully\n", scraper.Name())
				}
			}(s)
		}

		wg.Wait()
		log.Println("All scraping completed")
	}()
}

// clearData 清除筛选对应的数据
func (m *Manager) clearData(vendor string, serviceType string) {
	// ✅ 如果只指定了 vendor（单个厂商刷新），交给每个 scraper 自己处理清空
	// 避免在这里清空所有服务类型的数据
	if vendor != "" && serviceType == "" {
		return
	}

	if vendor == "" && serviceType == "" {
		// 清空所有，不处理，后续每个scraper自己处理清空对应厂商服务
		return
	}

	// 根据服务类型处理
	switch serviceType {
	case "compute":
		query := m.db
		if vendor != "" {
			query = query.Where("vendor = ?", vendor)
		}
		query.Delete(&models.ComputeInstance{})
	case "block_storage":
		query := m.db
		if vendor != "" {
			query = query.Where("vendor = ?", vendor)
		}
		query.Delete(&models.BlockStorage{})
	case "object_storage":
		query := m.db
		if vendor != "" {
			query = query.Where("vendor = ?", vendor)
		}
		query.Delete(&models.ObjectStorage{})
	case "llm":
		// LLM只有一个表，直接清空
		m.db.Where("1 = 1").Delete(&models.LLMToken{})
	}
}
