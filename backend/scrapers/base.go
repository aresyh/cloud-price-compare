package scrapers

type Scraper interface {
	Scrape() error
	Name() string
	TargetService() string // 返回目标服务类型
}
