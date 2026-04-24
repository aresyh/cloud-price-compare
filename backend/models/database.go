package models

import "time"

// Database 云数据库产品
type Database struct {
	ID              uint      `gorm:"primaryKey"`
	Vendor          string    `json:"vendor"`           // huawei, alibaba, aws
	Region          string    `json:"region"`           // 区域代码
	RegionNameCN    string    `json:"region_name_cn"`  // 中文名称
	Engine          string    `json:"engine"`           // 数据库引擎：MySQL, PostgreSQL, MongoDB, Redis
	InstanceType    string    `json:"instance_type"`    // 实例类型
	Series          string    `json:"series"`           // 系列
	VCPUs           int       `json:"vcpus"`
	MemoryGB        float64   `json:"memory_gb"`
	StorageGB       int       `json:"storage_gb"`
	HourlyPrice     float64   `json:"hourly_price"`     // 按需价格
	MonthlyPrice    float64   `json:"monthly_price"`    // 包月价格
	CreatedAt       time.Time `json:"created_at"`
}
