package handlers

import (
	"cloud-price-compare/backend/models"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ConfigResponse 配置响应结构
type ConfigResponse struct {
	InfraServices []ServiceInfo       `json:"infra_services"`
	LlmCategory   LlmCategoryInfo     `json:"llm_category"`
	Vendors       []VendorInfo        `json:"vendors"`
	RegionsByVendor map[string][]RegionInfo `json:"regions_by_vendor"`
	SeriesByVendorRegion map[string]map[string][]string `json:"series_by_vendor_region"`
	// ✅ 新增：类型-系列映射关系，用于前端联动过滤
	TypeSeriesByVendor map[string]map[string][]string `json:"type_series_by_vendor"` // vendor -> type -> [series]
}

// ServiceInfo 服务信息
type ServiceInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// LlmCategoryInfo LLM分类信息
type LlmCategoryInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// VendorInfo 厂商信息
type VendorInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// RegionInfo 区域信息
type RegionInfo struct {
	ID     string `json:"id"`
	NameCN string `json:"name_cn"`
}

// AWSRegionMappingItem 区域映射项
type AWSRegionMappingItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// loadAWSRegionMapping 加载 AWS 区域映射配置
func loadAWSRegionMapping() (map[string]AWSRegionMappingItem, error) {
	// 尝试从多个路径加载
	possiblePaths := []string{
		filepath.Join("..", "data", "aws_region_mapping.json"),
		filepath.Join("data", "aws_region_mapping.json"),
		filepath.Join("cloud-price-compare", "data", "aws_region_mapping.json"),
	}

	var data []byte
	var err error
	for _, path := range possiblePaths {
		data, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read region mapping file from all paths: %w", err)
	}

	var mapping map[string]AWSRegionMappingItem
	err = json.Unmarshal(data, &mapping)
	if err != nil {
		return nil, fmt.Errorf("failed to parse region mapping json: %w", err)
	}

	return mapping, nil
}

// AlibabaRegionMappingItem 阿里云区域映射项
type AlibabaRegionMappingItem struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	Classification string `json:"classification"`
}

// loadAlibabaRegionMapping 加载阿里云区域映射配置
func loadAlibabaRegionMapping() (map[string]AlibabaRegionMappingItem, error) {
	// 尝试从多个路径加载
	possiblePaths := []string{
		filepath.Join("..", "data", "alibaba_region_mapping.json"),
		filepath.Join("data", "alibaba_region_mapping.json"),
		filepath.Join("cloud-price-compare", "data", "alibaba_region_mapping.json"),
	}

	var data []byte
	var err error
	for _, path := range possiblePaths {
		data, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read alibaba region mapping file: %w", err)
	}

	var mapping map[string]AlibabaRegionMappingItem
	err = json.Unmarshal(data, &mapping)
	if err != nil {
		return nil, fmt.Errorf("failed to parse alibaba region mapping json: %w", err)
	}

	return mapping, nil
}

// GetConfig 获取配置信息
func GetConfig(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置UTF-8编码头，解决中文乱码问题
		c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		// 定义基础配置
		resp := ConfigResponse{
			InfraServices: []ServiceInfo{
				{ID: "compute", Name: "弹性计算"},
				{ID: "block_storage", Name: "块存储"},
				{ID: "object_storage", Name: "对象存储"},
			},
			LlmCategory: LlmCategoryInfo{
				ID:   "llm_token",
				Name: "LLM Token 定价",
			},
			Vendors: []VendorInfo{
				{ID: "huawei", Name: "华为云"},
				{ID: "alibaba", Name: "阿里云"},
				{ID: "aws", Name: "AWS"},
			},
			RegionsByVendor: make(map[string][]RegionInfo),
			SeriesByVendorRegion: make(map[string]map[string][]string),
			TypeSeriesByVendor: make(map[string]map[string][]string), // ✅ 初始化
		}

		// ✅ 从数据库获取每个厂商的可用区域
		// 弹性计算实例中提取不同厂商的区域和系列
		var computeInstances []models.ComputeInstance
		db.Select("vendor, region, region_name_cn, series, type").Find(&computeInstances)

		// 按厂商分组区域
		vendorRegions := make(map[string]map[string]string) // vendor -> region -> region_name_cn
		vendorRegionSeries := make(map[string]map[string]map[string]bool) // vendor -> region -> series -> bool
		// ✅ 新增：按厂商和类型分组系列
		vendorTypeSeries := make(map[string]map[string]map[string]bool) // vendor -> type -> series -> bool

		for _, inst := range computeInstances {
			if _, ok := vendorRegions[inst.Vendor]; !ok {
				vendorRegions[inst.Vendor] = make(map[string]string)
			}
			vendorRegions[inst.Vendor][inst.Region] = inst.RegionNameCN

			if _, ok := vendorRegionSeries[inst.Vendor]; !ok {
				vendorRegionSeries[inst.Vendor] = make(map[string]map[string]bool)
			}
			if _, ok := vendorRegionSeries[inst.Vendor][inst.Region]; !ok {
				vendorRegionSeries[inst.Vendor][inst.Region] = make(map[string]bool)
			}
			if inst.Series != "" {
				vendorRegionSeries[inst.Vendor][inst.Region][inst.Series] = true
			}

			// ✅ 收集类型-系列关系
			if inst.Type != "" && inst.Series != "" {
				if _, ok := vendorTypeSeries[inst.Vendor]; !ok {
					vendorTypeSeries[inst.Vendor] = make(map[string]map[string]bool)
				}
				if _, ok := vendorTypeSeries[inst.Vendor][inst.Type]; !ok {
					vendorTypeSeries[inst.Vendor][inst.Type] = make(map[string]bool)
				}
				vendorTypeSeries[inst.Vendor][inst.Type][inst.Series] = true
			}
		}

		// 也检查块存储添加区域（但不添加系列，系列只从计算实例来）
		var blockStorages []models.BlockStorage
		db.Select("vendor, region, region_name_cn, series").Find(&blockStorages)
		for _, bs := range blockStorages {
			if _, ok := vendorRegions[bs.Vendor]; !ok {
				vendorRegions[bs.Vendor] = make(map[string]string)
			}
			vendorRegions[bs.Vendor][bs.Region] = bs.RegionNameCN
		}

		// 也检查对象存储添加区域（但不添加系列）
		var objectStorages []models.ObjectStorage
		db.Select("vendor, region, region_name_cn").Find(&objectStorages)
		for _, os := range objectStorages {
			if _, ok := vendorRegions[os.Vendor]; !ok {
				vendorRegions[os.Vendor] = make(map[string]string)
			}
			vendorRegions[os.Vendor][os.Region] = os.RegionNameCN
		}

		// ✅ AWS 区域逻辑优化：
		// 如果数据库中有 AWS 实例数据，优先使用数据库中的区域（保证筛选后有数据）
		// 如果数据库中没有 AWS 数据，则从 aws_region_mapping.json 读取配置
		awsDBRegions := vendorRegions["aws"]
		if len(awsDBRegions) == 0 {
			// 数据库中没有 AWS 数据，从配置文件读取
			awsRegionMapping, err := loadAWSRegionMapping()
			if err == nil && len(awsRegionMapping) > 0 {
				awsRegions := make(map[string]string)
				for _, item := range awsRegionMapping {
					awsRegions[item.Code] = item.Name
				}
				vendorRegions["aws"] = awsRegions
			}
		}

		// ✅ 阿里云区域逻辑：直接从 alibaba_region_mapping.json 读取全部区域
		// 忽略数据库中的区域，使用标准列表
		alibabaRegionMapping, err := loadAlibabaRegionMapping()
		if err == nil && len(alibabaRegionMapping) > 0 {
			alibabaRegions := make(map[string]string)
			for _, item := range alibabaRegionMapping {
				alibabaRegions[item.Code] = item.Name
			}
			vendorRegions["alibaba"] = alibabaRegions
		}

		// 转换为响应结构
		for vendor, regions := range vendorRegions {
			var regionInfos []RegionInfo
			for regionID, nameCN := range regions {
				regionInfos = append(regionInfos, RegionInfo{
					ID:     regionID,
					NameCN: nameCN,
				})
			}
			resp.RegionsByVendor[vendor] = regionInfos

			// 转换series
			if seriesMap, ok := vendorRegionSeries[vendor]; ok {
				resp.SeriesByVendorRegion[vendor] = make(map[string][]string)
				for regionID, seriesSet := range seriesMap {
					var series []string
					for s := range seriesSet {
						if s != "" {
							series = append(series, s)
						}
					}
					resp.SeriesByVendorRegion[vendor][regionID] = series
				}
			}

			// ✅ 转换类型-系列映射关系
			if typeMap, ok := vendorTypeSeries[vendor]; ok {
				resp.TypeSeriesByVendor[vendor] = make(map[string][]string)
				for typeName, seriesSet := range typeMap {
					var series []string
					for s := range seriesSet {
						if s != "" {
							series = append(series, s)
						}
					}
					resp.TypeSeriesByVendor[vendor][typeName] = series
				}
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"code": 0,
			"data": resp,
		})
	}
}
