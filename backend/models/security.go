package models

import "time"

// Security 安全产品
type Security struct {
	ID              uint      `gorm:"primaryKey"`
	Vendor          string    `json:"vendor"`           // huawei, alibaba, aws
	Region          string    `json:"region"`           // 区域代码
	RegionNameCN    string    `json:"region_name_cn"`  // 中文名称
	ServiceType     string    `json:"service_type"`     // 服务类型：WAF, DDoS, 防火墙等
	InstanceType    string    `json:"instance_type"`    // 实例类型
	Series          string    `json:"series"`           // 系列
	ProtectionLevel string    `json:"protection_level"` // 防护等级
	HourlyPrice     float64   `json:"hourly_price"`     // 按需价格
	MonthlyPrice    float64   `json:"monthly_price"`    // 包月价格
	CreatedAt       time.Time `json:"created_at"`
}
