package models

import "time"

type ObjectStorage struct {
	ID                uint      `gorm:"primaryKey"`
	Vendor            string    `json:"vendor"`
	Region            string    `json:"region"`
	RegionNameCN      string    `json:"region_name_cn"`
	StorageClass      string    `json:"storage_class"` // 标准存储, 低频存储, 归档
	PricePerGBMonthly float64   `json:"price_per_gb_monthly"`
	RequestPricePerK  float64   `json:"request_price_per_k"` // 每千次请求价格
	CreatedAt         time.Time `json:"created_at"`
}
