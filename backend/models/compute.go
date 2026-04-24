package models

import "time"

type ComputeInstance struct {
	ID               uint      `gorm:"primaryKey"`
	Vendor           string    `json:"vendor"`            // huawei, alibaba, aws
	Region           string    `json:"region"`            // 区域代码：cn-north-4
	RegionNameCN     string    `json:"region_name_cn"`   // 中文名称：华北-北京四
	Type             string    `json:"type"`              // 类型：CPU / GPU / TPU
	Series           string    `json:"series"`            // 系列：pi2, ir3, d3 等
	InstanceType     string    `json:"instance_type"`     // 规格：pi2.8xlarge.4
	VCPUs            int       `json:"vcpus"`
	MemoryGB         float64   `json:"memory_gb"`
	AcceleratorCard  string    `json:"accelerator_card"` // 加速卡/存储信息
	Network          string    `json:"network"`           // 网络性能（如 "20 Gigabit"）
	InstanceFamily   string    `json:"instance_family"`   // 实例家族（如 "General Purpose"）
	NetworkGBP       int       `json:"network_bandwidth_gbps"`
	HourlyPrice      float64   `json:"hourly_price"`      // 按需价格
	MonthlyPrice     float64   `json:"monthly_price"`     // 包月价格
	OneYearPrice     float64   `json:"one_year_price"`    // 包1年
	TwoYearPrice     float64   `json:"two_year_price"`    // 包2年（部分厂商支持）
	ThreeYearPrice   float64   `json:"three_year_price"`  // 包3年
	FiveYearPrice    float64   `json:"five_year_price"`   // 包5年（阿里云等支持）
	CreatedAt        time.Time `json:"created_at"`
}
