package scrapers

import (
	"cloud-price-compare/backend/models"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// AWSRegionMappingItem 区域映射项
type AWSRegionMappingItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// AWSRegionMapping 区域映射配置
type AWSRegionMapping map[string]AWSRegionMappingItem

// AWSPriceResponse AWS定价API响应结构
type AWSPriceResponse struct {
	Manifest map[string]interface{}          `json:"manifest"`
	Regions  map[string]map[string]AWSInstance `json:"regions"`
}

// AWSInstance AWS单个实例数据
type AWSInstance struct {
	RateCode           string `json:"rateCode"`
	Price              string `json:"price"`
	Location           string `json:"Location"`
	InstanceFamily     string `json:"Instance Family"`
	VCPU               string `json:"vCPU"`
	InstanceType       string `json:"Instance Type"`
	Memory             string `json:"Memory"`
	Storage            string `json:"Storage"`
	NetworkPerformance string `json:"Network Performance"`
	PLCInstanceFamily  string `json:"plc:InstanceFamily"`
	OperatingSystem    string `json:"Operating System"`
	PreInstalledSW     string `json:"Pre Installed S/W"`
	LicenseModel       string `json:"License Model"`
}

// AWSScraper AWS价格抓取器
type AWSScraper struct {
	db            *gorm.DB
	regionMapping AWSRegionMapping
}

// NewAWSScraper 创建AWS抓取器
func NewAWSScraper(db *gorm.DB) *AWSScraper {
	// 加载区域映射配置
	regionMapping, err := loadAWSRegionMapping()
	if err != nil {
		log.Printf("Warning: failed to load AWS region mapping: %v, using default", err)
	}
	return &AWSScraper{db: db, regionMapping: regionMapping}
}

// loadAWSRegionMapping 加载区域映射配置
func loadAWSRegionMapping() (AWSRegionMapping, error) {
	dataPath := filepath.Join("..", "data", "aws_region_mapping.json")
	data, err := os.ReadFile(dataPath)
	if err != nil {
		// 尝试另一种路径
		dataPath = filepath.Join("data", "aws_region_mapping.json")
		data, err = os.ReadFile(dataPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read region mapping file: %w", err)
		}
	}

	var mapping AWSRegionMapping
	err = json.Unmarshal(data, &mapping)
	if err != nil {
		return nil, fmt.Errorf("failed to parse region mapping json: %w", err)
	}

	return mapping, nil
}

// Name 返回抓取器名称
func (a *AWSScraper) Name() string {
	return "aws"
}

// TargetService 返回目标服务类型
func (a *AWSScraper) TargetService() string {
	return "all"
}

// Scrape 执行抓取
func (a *AWSScraper) Scrape() error {
	log.Println("Starting AWS EC2 price scraping...")

	// 先删除该厂商已有数据
	a.db.Where("vendor = ?", "aws").Delete(&models.ComputeInstance{})

	// 获取需要抓取的区域列表
	regions := a.getRegionsToScrape()
	totalInstances := 0
	successRegions := 0
	failedRegions := 0

	log.Printf("Will scrape %d AWS regions...", len(regions))

	// 遍历所有区域抓取数据
	for regionEnglishName := range regions {
		log.Printf("Fetching AWS EC2 data for: %s", regionEnglishName)

		count, err := a.fetchRegionEC2Data(regionEnglishName)
		if err != nil {
			log.Printf("Warning: failed to fetch %s data: %v", regionEnglishName, err)
			failedRegions++
			continue
		}

		totalInstances += count
		successRegions++
		log.Printf("  Got %d instance types for %s", count, regionEnglishName)

		// 增加一点延迟避免被限流
		time.Sleep(100 * time.Millisecond)
	}

	log.Printf("AWS EC2 scraping completed. Success regions: %d, Failed regions: %d, Total instances: %d",
		successRegions, failedRegions, totalInstances)

	// 如果没有抓取到数据，使用演示数据作为兜底
	if totalInstances == 0 {
		log.Println("Warning: No real data fetched, using demo data as fallback")
		instances := a.generateEC2DemoData()
		for i := range instances {
			a.db.Create(&instances[i])
		}
	}

	return nil
}

// getRegionsToScrape 获取需要抓取的区域列表
func (a *AWSScraper) getRegionsToScrape() AWSRegionMapping {
	// 如果加载了映射配置，返回所有区域
	if len(a.regionMapping) > 0 {
		return a.regionMapping
	}

	// 否则返回默认主要区域
	return AWSRegionMapping{
		"US East (N. Virginia)": {Code: "us-east-1", Name: "美国东部（弗吉尼亚州北部）"},
		"US East (Ohio)":        {Code: "us-east-2", Name: "美国东部（俄亥俄州）"},
		"US West (Oregon)":      {Code: "us-west-2", Name: "美国西部（俄勒冈州）"},
		"EU (Ireland)":          {Code: "eu-west-1", Name: "欧洲地区（爱尔兰）"},
		"Asia Pacific (Singapore)": {Code: "ap-southeast-1", Name: "亚太地区（新加坡）"},
		"Asia Pacific (Tokyo)":    {Code: "ap-northeast-1", Name: "亚太地区（东京）"},
	}
}

// fetchRegionEC2Data 抓取单个区域的EC2数据
func (a *AWSScraper) fetchRegionEC2Data(regionEnglishName string) (int, error) {
	// 构造API URL - 使用Linux系统的定价
	url := fmt.Sprintf(
		"https://b0.p.awsstatic.com/pricing/2.0/meteredUnitMaps/ec2/USD/current/ec2-ondemand-without-sec-sel/%s/Linux/index.json?timestamp=%d",
		strings.ReplaceAll(regionEnglishName, " ", "%20"),
		time.Now().UnixMilli(),
	)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var priceResp AWSPriceResponse
	err = json.NewDecoder(resp.Body).Decode(&priceResp)
	if err != nil {
		return 0, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// 获取区域映射信息
	regionInfo, ok := a.regionMapping[regionEnglishName]
	if !ok {
		regionInfo = AWSRegionMappingItem{
			Code: regionEnglishName,
			Name: regionEnglishName,
		}
	}

	// 解析并保存数据
	count := 0
	for _, regionData := range priceResp.Regions {
		for _, instance := range regionData {
			// 只保存Linux、无预装软件的实例
			if instance.OperatingSystem != "Linux" || instance.PreInstalledSW != "NA" {
				continue
			}

			dbInstance := a.parseInstance(instance, regionInfo.Code, regionInfo.Name)
			if dbInstance != nil {
				result := a.db.Create(dbInstance)
				if result.Error == nil {
					count++
				} else {
					log.Printf("Warning: failed to save instance %s: %v", dbInstance.InstanceType, result.Error)
				}
			}
		}
	}

	return count, nil
}

// parseInstance 解析AWS实例数据为数据库模型
func (a *AWSScraper) parseInstance(awsInstance AWSInstance, regionCode, regionNameCN string) *models.ComputeInstance {
	// 处理Instance Type：如果有空格替换为.
	instanceType := strings.TrimSpace(awsInstance.InstanceType)
	instanceType = strings.ReplaceAll(instanceType, " ", ".")

	// 解析vCPU
	vcpus, err := strconv.Atoi(awsInstance.VCPU)
	if err != nil {
		// 尝试从instanceType中提取
		return nil
	}

	// 解析内存 (例如 "16 GiB" -> 16)
	memoryStr := strings.TrimSpace(strings.Replace(awsInstance.Memory, "GiB", "", 1))
	memoryGB, err := strconv.ParseFloat(memoryStr, 64)
	if err != nil {
		return nil
	}

	// 解析每小时价格
	hourlyPrice, err := strconv.ParseFloat(awsInstance.Price, 64)
	if err != nil {
		return nil
	}

	// 提取系列：Instance Type中第一个.或空格前边的部分
	series := ""
	if dotIdx := strings.Index(instanceType, "."); dotIdx > 0 {
		series = strings.ToLower(instanceType[:dotIdx])
	} else if spaceIdx := strings.Index(instanceType, " "); spaceIdx > 0 {
		series = strings.ToLower(instanceType[:spaceIdx])
	} else {
		series = strings.ToLower(instanceType)
	}

	// 判断类型：
	// - Instance Family含有GPU → GPU
	// - Instance Type前缀是 trn, inf → TPU (Trainium/Inferentia)
	// - Instance Family含有Machine → TPU
	// - 其他 → CPU
	instanceFamilyUpper := strings.ToUpper(awsInstance.InstanceFamily)
	instanceTypeUpper := strings.ToUpper(instanceType)
	instanceTypeLabel := "CPU"
	if strings.Contains(instanceFamilyUpper, "GPU") {
		instanceTypeLabel = "GPU"
	} else if strings.HasPrefix(instanceTypeUpper, "TRN") || 
		strings.HasPrefix(instanceTypeUpper, "INF") || 
		strings.Contains(instanceFamilyUpper, "MACHINE") {
		instanceTypeLabel = "TPU"
	}

	// 使用plc:InstanceFamily字段作为系列分类依据（如果存在）
	instanceFamily := awsInstance.InstanceFamily
	if awsInstance.PLCInstanceFamily != "" {
		instanceFamily = awsInstance.PLCInstanceFamily
	}

	return &models.ComputeInstance{
		Vendor:          "aws",
		Region:          regionCode,
		RegionNameCN:    regionNameCN,
		Type:            instanceTypeLabel,
		Series:          series,
		InstanceType:    instanceType,
		VCPUs:           vcpus,
		MemoryGB:        memoryGB,
		AcceleratorCard: awsInstance.Storage,       // 存储信息
		Network:         awsInstance.NetworkPerformance, // 网络性能
		InstanceFamily:  instanceFamily,            // 实例家族
		HourlyPrice:     hourlyPrice,               // 按需价格（美元）
		MonthlyPrice:    0,                         // AWS没有包月价格
		OneYearPrice:    0,                         // AWS没有包年价格
		TwoYearPrice:    0,
		ThreeYearPrice:  0,
		CreatedAt:       time.Now(),
	}
}

// generateEC2DemoData 生成演示数据（兜底用）
func (a *AWSScraper) generateEC2DemoData() []models.ComputeInstance {
	demoInstances := []struct {
		series       string
		instanceType string
		vcpus        int
		memoryGB     float64
		hourlyPrice  float64
		instanceTypeLabel string
	}{
		{"t3", "t3.micro", 2, 1, 0.0104, "CPU"},
		{"t3", "t3.small", 2, 2, 0.0208, "CPU"},
		{"t3", "t3.medium", 2, 4, 0.0416, "CPU"},
		{"t3", "t3.large", 2, 8, 0.0832, "CPU"},
		{"t3", "t3.xlarge", 4, 16, 0.1664, "CPU"},
		{"m5", "m5.large", 2, 8, 0.096, "CPU"},
		{"m5", "m5.xlarge", 4, 16, 0.192, "CPU"},
		{"m5", "m5.2xlarge", 8, 32, 0.384, "CPU"},
		{"c5", "c5.large", 2, 4, 0.085, "CPU"},
		{"c5", "c5.xlarge", 4, 8, 0.17, "CPU"},
		{"r5", "r5.large", 2, 16, 0.126, "CPU"},
		{"r5", "r5.xlarge", 4, 32, 0.252, "CPU"},
		{"g4dn", "g4dn.xlarge", 4, 16, 0.526, "GPU"},
		{"g4dn", "g4dn.2xlarge", 8, 32, 0.752, "GPU"},
		{"p3", "p3.2xlarge", 8, 61, 3.06, "GPU"},
		{"inf1", "inf1.xlarge", 4, 8, 0.228, "TPU"},
		{"inf1", "inf1.2xlarge", 8, 16, 0.456, "TPU"},
	}

	regions := []struct {
		code string
		name string
	}{
		{"us-east-1", "美国东部（弗吉尼亚州北部）"},
		{"us-east-2", "美国东部（俄亥俄州）"},
		{"us-west-2", "美国西部（俄勒冈州）"},
		{"eu-west-1", "欧洲地区（爱尔兰）"},
	}

	result := make([]models.ComputeInstance, 0, len(demoInstances)*len(regions))
	for _, di := range demoInstances {
		for _, region := range regions {
			result = append(result, models.ComputeInstance{
				Vendor:         "aws",
				Region:         region.code,
				RegionNameCN:   region.name,
				Type:           di.instanceTypeLabel,
				Series:         di.series,
				InstanceType:   di.instanceType,
				VCPUs:          di.vcpus,
				MemoryGB:       di.memoryGB,
				HourlyPrice:    di.hourlyPrice,
				MonthlyPrice:   0,
			})
		}
	}

	return result
}
