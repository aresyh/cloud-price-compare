
package scrapers

import (
	"bytes"
	"cloud-price-compare/backend/models"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
)

// AlibabaScraper 阿里云价格抓取器
type AlibabaScraper struct {
	db *gorm.DB
}

// NewAlibabaScraper 创建阿里云抓取器
func NewAlibabaScraper(db *gorm.DB) *AlibabaScraper {
	return &AlibabaScraper{db: db}
}

// Name 返回抓取器名称
func (a *AlibabaScraper) Name() string {
	return "alibaba"
}

// TargetService 返回目标服务类型
func (a *AlibabaScraper) TargetService() string {
	return "all"
}

// ValueItem 值项
type ValueItem struct {
	Value string `json:"value"`
}

// PrePayFilter 预付过滤器
type PrePayFilter struct {
	FilterType string      `json:"filterType"`
	AttrCode   string      `json:"attrCode"`
	ValueList  []ValueItem `json:"valueList"`
}

// ConditionFilter 条件过滤器
type ConditionFilter struct {
	FilterType string      `json:"filterType"`
	AttrCode   string      `json:"attrCode"`
	ValueList  []ValueItem `json:"valueList"`
}

// AlibabaPriceRequest 阿里云价格请求结构
type AlibabaPriceRequest struct {
	SaleProductCode        string           `json:"saleProductCode"`
	BillItemCode           string           `json:"billItemCode"`
	PrePayResultFilterList []PrePayFilter   `json:"prePayResultFilterList"`
	ConditionFilterList    []ConditionFilter `json:"conditionFilterList"`
	PriceDetailType        string           `json:"priceDetailType"`
	Limit                  int              `json:"limit"`
	Lang                   string           `json:"lang"`
	RegionList             []string         `json:"regionList"`
	BillModel              string           `json:"billModel"`
	PriceType              string           `json:"priceType"`
	NextToken              string           `json:"nextToken"`
}

// PriceValue 价格值结构（嵌套在 values 数组中）
type PriceValue struct {
	Name  string  `json:"name"`
	Value string  `json:"value"`
}

// PriceDetail 价格详情（prePay 的每个字段都是这个格式）
type PriceDetail struct {
	Currency  string  `json:"currency"`
	Price     float64 `json:"price"`
	PriceUnit string  `json:"priceUnit"`
	YearPrice float64 `json:"yearPrice"`
}

// PrePayPrices 预付费价格
type PrePayPrices struct {
	Month1 PriceDetail `json:"1:Month"`
	Year1  PriceDetail `json:"1:Year"`
	Year3  PriceDetail `json:"3:Year"`
	Year5  PriceDetail `json:"5:Year"`
}

// PostPayPrices 按需付费价格
type PostPayPrices struct {
	Currency  string  `json:"currency"`
	Price     float64 `json:"price"`
	PriceUnit string  `json:"priceUnit"`
	YearPrice float64 `json:"yearPrice"`
}

// AlibabaPriceItem 单个价格项（来自 values 数组）
type AlibabaPriceItem struct {
	RegionCode      PriceValue   `json:"$priceDetailRegionCode$"`
	InstanceType    PriceValue   `json:"instance_type"`
	InstanceFamily  PriceValue   `json:"instance_type_family"`
	Cpu             PriceValue   `json:"cpu"`
	Memory          PriceValue   `json:"mem"`
	ProcessorModel  PriceValue   `json:"physical_processor_model"`
	PostPay         PostPayPrices `json:"postPay"`
	PrePay          PrePayPrices  `json:"prePay"`
}

// AlibabaPriceResponse 阿里云价格响应结构
type AlibabaPriceResponse struct {
	Code string `json:"code"`
	Data struct {
		TotalCount int                  `json:"totalCount"`
		NextToken  string               `json:"nextToken"`
		Values     []AlibabaPriceItem  `json:"values"` // 真实数据在 values
	} `json:"data"`
}

// priceData 临时存储单个实例的所有价格
type priceData struct {
	instanceType string
	family       string
	vcpu         string
	memory       string
	processor    string
	regionCode   string
	regionName   string
	postPay      float64 // 按需价格
	month1       float64 // 1月
	year1        float64 // 1年
	year3        float64 // 3年
	year5        float64 // 5年
}

// Scrape 执行抓取（只抓北京区域做测试）
func (a *AlibabaScraper) Scrape() error {
	log.Println("=== 开始抓取阿里云 ECS 价格数据 ===")

	// 先删除该厂商已有数据
	result := a.db.Where("vendor = ?", "alibaba").Delete(&models.ComputeInstance{})
	if result.Error != nil {
		log.Printf("警告: 删除旧数据失败: %v", result.Error)
	}
	log.Printf("已删除旧数据: %d 条", result.RowsAffected)

	// 测试：只抓北京区域 + CPU
	regionCode := "cn-beijing"
	regionName := "华北2（北京）"
	arch := "X86"
	typeName := "CPU"

	log.Printf("测试抓取: %s (%s), %s", regionCode, regionName, typeName)

	instancePrices := make(map[string]*priceData)

	err := a.fetchPricesByRegionArch(regionCode, regionName, arch, typeName, instancePrices)
	if err != nil {
		log.Printf("抓取失败: %v", err)
		return err
	}

	inserted := a.savePrices(instancePrices, typeName)
	log.Printf("测试完成！保存 %d 条数据", inserted)

	return nil
}

// fetchPricesByRegionArch 按区域和架构抓取价格
func (a *AlibabaScraper) fetchPricesByRegionArch(regionCode, regionName, arch, typeName string, instancePrices map[string]*priceData) error {
	nextToken := ""
	page := 0

	for {
		page++
		if page > 10 { // 防止无限循环
			break
		}

		reqBody := AlibabaPriceRequest{
			SaleProductCode: "ecs",
			BillItemCode:    "instance_type",
			PrePayResultFilterList: []PrePayFilter{
				{FilterType: "equal", AttrCode: "orderTime", ValueList: []ValueItem{
					{Value: "1:Month"},
					{Value: "1:Year"},
					{Value: "3:Year"},
					{Value: "5:Year"},
				}},
			},
			ConditionFilterList: []ConditionFilter{
				{FilterType: "equal", AttrCode: "vm_os_kind", ValueList: []ValueItem{{Value: "linux"}}},
				{FilterType: "equal", AttrCode: "cpu_architecture", ValueList: []ValueItem{{Value: arch}}},
			},
			PriceDetailType: "general_discount_price",
			Limit:           1000,
			Lang:            "zh",
			RegionList:      []string{regionCode},
			BillModel:       "",
			PriceType:       "yearPrice",
			NextToken:       nextToken,
		}

		resp, err := a.doRequest(reqBody)
		if err != nil {
			return err
		}

		log.Printf("    第 %d 页: 返回 %d 条, 总 %d 条", page, len(resp.Data.Values), resp.Data.TotalCount)

		// 解析 values 数组中的数据
		for _, item := range resp.Data.Values {
			key := item.InstanceType.Value
			if _, ok := instancePrices[key]; !ok {
				family := strings.TrimPrefix(item.InstanceFamily.Value, "ecs.")
				instancePrices[key] = &priceData{
					instanceType: item.InstanceType.Value,
					family:       family,
					vcpu:         item.Cpu.Value,
					memory:       item.Memory.Value,
					processor:    item.ProcessorModel.Value,
					regionCode:   item.RegionCode.Value,
					regionName:   regionName,
				}
			}

			// 设置价格
			instancePrices[key].postPay = item.PostPay.Price
			instancePrices[key].month1 = item.PrePay.Month1.Price
			instancePrices[key].year1 = item.PrePay.Year1.Price
			instancePrices[key].year3 = item.PrePay.Year3.Price
			instancePrices[key].year5 = item.PrePay.Year5.Price
		}

		nextToken = resp.Data.NextToken
		if nextToken == "" || nextToken == "null" {
			break
		}
	}

	return nil
}

// doRequest 发送 HTTP 请求
func (a *AlibabaScraper) doRequest(reqBody AlibabaPriceRequest) (*AlibabaPriceResponse, error) {
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("POST", "https://buy-api.aliyun.com/pricingDetail/queryPricingDetailList.json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var result AlibabaPriceResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("decode response failed: %w", err)
	}

	if result.Code != "200" {
		return nil, fmt.Errorf("API error code=%s", result.Code)
	}

	return &result, nil
}

// savePrices 批量保存价格数据
func (a *AlibabaScraper) savePrices(instancePrices map[string]*priceData, instanceType string) int {
	if len(instancePrices) == 0 {
		return 0
	}

	count := 0
	for _, pd := range instancePrices {
		vcpu := parseFloat(pd.vcpu)
		memory := parseFloat(pd.memory) / 1024 // 转换为 GiB

		inst := models.ComputeInstance{
			Vendor:            "alibaba",
			Region:            pd.regionCode,
			RegionNameCN:      pd.regionName,
			Type:              instanceType,
			Series:            pd.family,
			InstanceType:      pd.instanceType,
			VCPUs:             int(vcpu),
			MemoryGB:          memory,
			AcceleratorCard:   pd.processor,
			Network:           "",
			InstanceFamily:    pd.family,
			NetworkGBP:        0,
			HourlyPrice:       pd.postPay,
			MonthlyPrice:      pd.month1,
			OneYearPrice:      pd.year1,
			TwoYearPrice:      0, // 阿里云没有单独2年价格
			ThreeYearPrice:    pd.year3,
			FiveYearPrice:     pd.year5,
			CreatedAt:         time.Now(),
		}

		result := a.db.Create(&inst)
		if result.Error == nil {
			count++
		} else {
			log.Printf("保存失败 %s: %v", pd.instanceType, result.Error)
		}
	}

	return count
}

// parseFloat 安全解析浮点数
func parseFloat(s string) float64 {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	if err != nil {
		return 0
	}
	return f
}
