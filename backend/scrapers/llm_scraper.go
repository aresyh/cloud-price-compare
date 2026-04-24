package scrapers

import (
	"cloud-price-compare/backend/models"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"gorm.io/gorm"
)

// LLMScraper LLM Token价格抓取器
type LLMScraper struct {
	db *gorm.DB
}

// NewLLMScraper 创建LLM抓取器
func NewLLMScraper(db *gorm.DB) *LLMScraper {
	return &LLMScraper{db: db}
}

// Name 返回抓取器名称
func (l *LLMScraper) Name() string {
	return "llm"
}

// TargetService 返回目标服务类型
func (l *LLMScraper) TargetService() string {
	return "llm"
}

// Scrape 执行抓取
func (l *LLMScraper) Scrape() error {
	log.Println("Starting LLM Token price scraping...")

	// 清空已有LLM数据
	l.db.Where("1 = 1").Delete(&models.LLMToken{})

	// 尝试抓取各大厂商公开定价
	// 如果抓取失败，使用预填充的已知当前价格

	var tokens []models.LLMToken

	// 尝试抓取OpenAI价格
	openaiTokens := l.scrapeOpenAI()
	if len(openaiTokens) > 0 {
		tokens = append(tokens, openaiTokens...)
	} else {
		log.Println("OpenAI scraping failed, using pre-filled data")
		tokens = append(tokens, l.getPreFilledOpenAI()...)
	}

	// 尝试抓取Anthropic价格
	anthropicTokens := l.scrapeAnthropic()
	if len(anthropicTokens) > 0 {
		tokens = append(tokens, anthropicTokens...)
	} else {
		log.Println("Anthropic scraping failed, using pre-filled data")
		tokens = append(tokens, l.getPreFilledAnthropic()...)
	}

	// 尝试抓取百度文心一言价格
	baiduTokens := l.scrapeBaidu()
	if len(baiduTokens) > 0 {
		tokens = append(tokens, baiduTokens...)
	} else {
		log.Println("Baidu scraping failed, using pre-filled data")
		tokens = append(tokens, l.getPreFilledBaidu()...)
	}

	// 尝试抓取阿里云通义千问价格
	aliyunTokens := l.scrapeAliyun()
	if len(aliyunTokens) > 0 {
		tokens = append(tokens, aliyunTokens...)
	} else {
		log.Println("Alibaba LLM scraping failed, using pre-filled data")
		tokens = append(tokens, l.getPreFilledAliyun()...)
	}

	// 预填充华为云盘古价格
	tokens = append(tokens, l.getPreFilledHuawei()...)

	// 预填充AWS Bedrock价格
	tokens = append(tokens, l.getPreFilledAWS()...)

	// 预填充字节豆包价格
	tokens = append(tokens, l.getPreFilledByteDance()...)

	// 批量插入数据库
	for i := range tokens {
		err := l.db.Create(&tokens[i]).Error
		if err != nil {
			log.Printf("Warning: failed to insert LLM model %s: %v", tokens[i].ModelName, err)
		}
	}

	log.Printf("LLM Token scraping completed. Inserted %d models\n", len(tokens))
	return nil
}

// scrapeOpenAI 抓取OpenAI价格
func (l *LLMScraper) scrapeOpenAI() []models.LLMToken {
	url := "https://openai.com/pricing"

	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil
	}

	var tokens []models.LLMToken

	// 这里简化处理，OpenAI页面结构经常变化，如果抓取不到返回空使用预填充数据
	// 通过解析页面查找GPT模型价格
	doc.Find(".pricing-table-container").Each(func(i int, s *goquery.Selection) {
		s.Find("tr").Each(func(j int, tr *goquery.Selection) {
			cols := tr.Find("td")
			if cols.Length() < 3 {
				return
			}

			modelName := strings.TrimSpace(cols.Eq(0).Text())
			if modelName == "" {
				return
			}

			inputStr := strings.TrimSpace(cols.Eq(1).Text())
			outputStr := strings.TrimSpace(cols.Eq(2).Text())

			inputStr = strings.ReplaceAll(inputStr, "$", "")
			inputStr = strings.ReplaceAll(inputStr, "/1K tokens", "")
			inputStr = strings.TrimSpace(inputStr)
			inputPrice, _ := strconv.ParseFloat(inputStr, 64)

			outputStr = strings.ReplaceAll(outputStr, "$", "")
			outputStr = strings.ReplaceAll(outputStr, "/1K tokens", "")
			outputStr = strings.TrimSpace(outputStr)
			outputPrice, _ := strconv.ParseFloat(outputStr, 64)

			if inputPrice > 0 || outputPrice > 0 {
				tokens = append(tokens, models.LLMToken{
					Vendor:         "openai",
					ModelName:      l.normalizeModelName(modelName),
					ModelFullName:  modelName,
					InputPricePerK: inputPrice,
					OutputPricePerK: outputPrice,
					Currency:       "USD",
				})
			}
		})
	})

	return tokens
}

// scrapeAnthropic 抓取Anthropic价格
func (l *LLMScraper) scrapeAnthropic() []models.LLMToken {
	url := "https://www.anthropic.com/pricing"

	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	_, err = goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil
	}

	var tokens []models.LLMToken
	// Anthropic定价页面结构，如果抓取不到返回空
	return tokens
}

// scrapeBaidu 抓取百度文心一言价格
func (l *LLMScraper) scrapeBaidu() []models.LLMToken {
	url := "https://cloud.baidu.com/pricing/ernie.html"

	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil
	}

	var tokens []models.LLMToken

	doc.Find("table tr").Each(func(i int, s *goquery.Selection) {
		cols := s.Find("td")
		if cols.Length() < 3 {
			return
		}

		modelName := strings.TrimSpace(cols.Eq(0).Text())
		if modelName == "" || strings.Contains(modelName, "模型名称") {
			return
		}

		inputStr := strings.TrimSpace(cols.Eq(1).Text())
		inputStr = strings.ReplaceAll(inputStr, "元/千tokens", "")
		inputStr = strings.ReplaceAll(inputStr, "元", "")
		inputStr = strings.TrimSpace(inputStr)
		inputPrice, _ := strconv.ParseFloat(inputStr, 64)

		outputStr := strings.TrimSpace(cols.Eq(2).Text())
		outputStr = strings.ReplaceAll(outputStr, "元/千tokens", "")
		outputStr = strings.ReplaceAll(outputStr, "元", "")
		outputStr = strings.TrimSpace(outputStr)
		outputPrice, _ := strconv.ParseFloat(outputStr, 64)

		if inputPrice > 0 || outputPrice > 0 {
			tokens = append(tokens, models.LLMToken{
				Vendor:          "baidu",
				ModelName:       l.normalizeModelName(modelName),
				ModelFullName:   modelName,
				InputPricePerK:  inputPrice,
				OutputPricePerK: outputPrice,
				Currency:        "CNY",
			})
		}
	})

	return tokens
}

// scrapeAliyun 抓取阿里云通义千问价格
func (l *LLMScraper) scrapeAliyun() []models.LLMToken {
	url := "https://help.aliyun.com/zh/dashscope/product-overview/enterprise-edition-billing"

	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	_, err = goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil
	}

	var tokens []models.LLMToken
	// 如果解析失败返回空
	return tokens
}

// normalizeModelName 标准化模型名称
func (l *LLMScraper) normalizeModelName(name string) string {
	lower := strings.ToLower(name)
	name = strings.TrimSpace(name)
	// 提取简短名称
	if strings.Contains(lower, "gpt-4") {
		if strings.Contains(lower, "turbo") {
			return "gpt-4-turbo"
		}
		return "gpt-4"
	}
	if strings.Contains(lower, "gpt-3.5") {
		return "gpt-3.5-turbo"
	}
	if strings.Contains(lower, "claude-3") {
		if strings.Contains(lower, "opus") {
			return "claude-3-opus"
		}
		if strings.Contains(lower, "sonnet") {
			return "claude-3-sonnet"
		}
		if strings.Contains(lower, "haiku") {
			return "claude-3-haiku"
		}
		return "claude-3"
	}
	if strings.Contains(lower, "claude-2") {
		return "claude-2"
	}
	if strings.Contains(lower, "ernie") || strings.Contains(lower, "文心") {
		if strings.Contains(lower, "4") {
			return "ernie-4"
		}
		if strings.Contains(lower, "3.5") || strings.Contains(lower, "turbo") {
			return "ernie-3.5"
		}
		return "ernie"
	}
	if strings.Contains(lower, "qwen") || strings.Contains(lower, "通义") {
		if strings.Contains(lower, "72b") {
			return "qwen-72b"
		}
		if strings.Contains(lower, "14b") {
			return "qwen-14b"
		}
		if strings.Contains(lower, "7b") {
			return "qwen-7b"
		}
		if strings.Contains(lower, "plus") {
			return "qwen-plus"
		}
		return "qwen"
	}
	// 返回第一个词
	parts := strings.Fields(name)
	if len(parts) > 0 {
		return parts[0]
	}
	return name
}

// getPreFilledOpenAI 返回预填充OpenAI当前价格 (2024年价格)
func (l *LLMScraper) getPreFilledOpenAI() []models.LLMToken {
	return []models.LLMToken{
		{
			Vendor:          "openai",
			ModelName:       "gpt-4o",
			ModelFullName:   "GPT-4o",
			InputPricePerK:  0.005,
			OutputPricePerK: 0.015,
			Currency:        "USD",
		},
		{
			Vendor:          "openai",
			ModelName:       "gpt-4-turbo",
			ModelFullName:   "GPT-4 Turbo",
			InputPricePerK:  0.010,
			OutputPricePerK: 0.030,
			Currency:        "USD",
		},
		{
			Vendor:          "openai",
			ModelName:       "gpt-4",
			ModelFullName:   "GPT-4",
			InputPricePerK:  0.030,
			OutputPricePerK: 0.060,
			Currency:        "USD",
		},
		{
			Vendor:          "openai",
			ModelName:       "gpt-3.5-turbo",
			ModelFullName:   "GPT-3.5 Turbo",
			InputPricePerK:  0.0005,
			OutputPricePerK: 0.0015,
			Currency:        "USD",
		},
		{
			Vendor:          "openai",
			ModelName:       "gpt-3.5-turbo-16k",
			ModelFullName:   "GPT-3.5 Turbo 16K",
			InputPricePerK:  0.0015,
			OutputPricePerK: 0.002,
			Currency:        "USD",
		},
	}
}

// getPreFilledAnthropic 返回预填充Anthropic当前价格
func (l *LLMScraper) getPreFilledAnthropic() []models.LLMToken {
	return []models.LLMToken{
		{
			Vendor:          "anthropic",
			ModelName:       "claude-3-opus",
			ModelFullName:   "Claude 3 Opus",
			InputPricePerK:  0.015,
			OutputPricePerK: 0.075,
			Currency:        "USD",
		},
		{
			Vendor:          "anthropic",
			ModelName:       "claude-3-sonnet",
			ModelFullName:   "Claude 3 Sonnet",
			InputPricePerK:  0.003,
			OutputPricePerK: 0.015,
			Currency:        "USD",
		},
		{
			Vendor:          "anthropic",
			ModelName:       "claude-3-haiku",
			ModelFullName:   "Claude 3 Haiku",
			InputPricePerK:  0.00025,
			OutputPricePerK: 0.00125,
			Currency:        "USD",
		},
		{
			Vendor:          "anthropic",
			ModelName:       "claude-2.1",
			ModelFullName:   "Claude 2.1",
			InputPricePerK:  0.008,
			OutputPricePerK: 0.024,
			Currency:        "USD",
		},
	}
}

// getPreFilledBaidu 返回预填充百度文心一言当前价格
func (l *LLMScraper) getPreFilledBaidu() []models.LLMToken {
	return []models.LLMToken{
		{
			Vendor:          "baidu",
			ModelName:       "ernie-4.0",
			ModelFullName:   "文心一言 4.0",
			InputPricePerK:  0.12,
			OutputPricePerK: 0.12,
			Currency:        "CNY",
		},
		{
			Vendor:          "baidu",
			ModelName:       "ernie-3.5-8k",
			ModelFullName:   "文心一言 3.5 8K",
			InputPricePerK:  0.008,
			OutputPricePerK: 0.008,
			Currency:        "CNY",
		},
		{
			Vendor:          "baidu",
			ModelName:       "ernie-3.5-128k",
			ModelFullName:   "文心一言 3.5 128K",
			InputPricePerK:  0.016,
			OutputPricePerK: 0.016,
			Currency:        "CNY",
		},
		{
			Vendor:          "baidu",
			ModelName:       "ernie-turbo",
			ModelFullName:   "文心一言 Turbo",
			InputPricePerK:  0.001,
			OutputPricePerK: 0.001,
			Currency:        "CNY",
		},
	}
}

// getPreFilledAliyun 返回预填充阿里云通义千问当前价格
func (l *LLMScraper) getPreFilledAliyun() []models.LLMToken {
	return []models.LLMToken{
		{
			Vendor:          "aliyun",
			ModelName:       "qwen-plus",
			ModelFullName:   "通义千问 Plus",
			InputPricePerK:  0.008,
			OutputPricePerK: 0.008,
			Currency:        "CNY",
		},
		{
			Vendor:          "aliyun",
			ModelName:       "qwen-turbo",
			ModelFullName:   "通义千问 Turbo",
			InputPricePerK:  0.002,
			OutputPricePerK: 0.002,
			Currency:        "CNY",
		},
		{
			Vendor:          "aliyun",
			ModelName:       "qwen-72b",
			ModelFullName:   "通义千问 72B",
			InputPricePerK:  0.008,
			OutputPricePerK: 0.008,
			Currency:        "CNY",
		},
		{
			Vendor:          "aliyun",
			ModelName:       "qwen-14b",
			ModelFullName:   "通义千问 14B",
			InputPricePerK:  0.003,
			OutputPricePerK: 0.003,
			Currency:        "CNY",
		},
	}
}

// getPreFilledHuawei 返回预填充华为云盘古价格
func (l *LLMScraper) getPreFilledHuawei() []models.LLMToken {
	return []models.LLMToken{
		{
			Vendor:          "huawei",
			ModelName:       "pangu-3.0-176b",
			ModelFullName:   "盘古大模型 3.0 176B",
			InputPricePerK:  0.08,
			OutputPricePerK: 0.08,
			Currency:        "CNY",
		},
		{
			Vendor:          "huawei",
			ModelName:       "pangu-3.0-70b",
			ModelFullName:   "盘古大模型 3.0 70B",
			InputPricePerK:  0.04,
			OutputPricePerK: 0.04,
			Currency:        "CNY",
		},
		{
			Vendor:          "huawei",
			ModelName:       "pangu-3.0-13b",
			ModelFullName:   "盘古大模型 3.0 13B",
			InputPricePerK:  0.008,
			OutputPricePerK: 0.008,
			Currency:        "CNY",
		},
	}
}

// getPreFilledAWS 返回预填充AWS Bedrock价格
func (l *LLMScraper) getPreFilledAWS() []models.LLMToken {
	return []models.LLMToken{
		{
			Vendor:          "aws",
			ModelName:       "anthropic.claude-3-sonnet",
			ModelFullName:   "Anthropic Claude 3 Sonnet (Bedrock)",
			InputPricePerK:  0.003,
			OutputPricePerK: 0.015,
			Currency:        "USD",
		},
		{
			Vendor:          "aws",
			ModelName:       "anthropic.claude-3-haiku",
			ModelFullName:   "Anthropic Claude 3 Haiku (Bedrock)",
			InputPricePerK:  0.00025,
			OutputPricePerK: 0.00125,
			Currency:        "USD",
		},
		{
			Vendor:          "aws",
			ModelName:       "ai21.jamba-1.5-large",
			ModelFullName:   "AI21 Jamba 1.5 Large",
			InputPricePerK:  0.005,
			OutputPricePerK: 0.007,
			Currency:        "USD",
		},
		{
			Vendor:          "aws",
			ModelName:       "meta.llama3-70b",
			ModelFullName:   "Meta Llama 3 70B (Bedrock)",
			InputPricePerK:  0.00265,
			OutputPricePerK: 0.0035,
			Currency:        "USD",
		},
	}
}

// getPreFilledByteDance 返回预填充字节豆包价格
func (l *LLMScraper) getPreFilledByteDance() []models.LLMToken {
	return []models.LLMToken{
		{
			Vendor:          "bytedance",
			ModelName:       "doubao-pro-4k",
			ModelFullName:   "豆包 Pro 4K",
			InputPricePerK:  0.008,
			OutputPricePerK: 0.008,
			Currency:        "CNY",
		},
		{
			Vendor:          "bytedance",
			ModelName:       "doubao-lite-4k",
			ModelFullName:   "豆包 Lite 4K",
			InputPricePerK:  0.001,
			OutputPricePerK: 0.001,
			Currency:        "CNY",
		},
		{
			Vendor:          "bytedance",
			ModelName:       "doubao-pro-128k",
			ModelFullName:   "豆包 Pro 128K",
			InputPricePerK:  0.014,
			OutputPricePerK: 0.014,
			Currency:        "CNY",
		},
	}
}
