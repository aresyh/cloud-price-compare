package models

import "time"

type BlockStorage struct {
	ID                uint      `gorm:"primaryKey"`
	Vendor            string    `json:"vendor"`
	Region            string    `json:"region"`
	RegionNameCN      string    `json:"region_name_cn"`
	VolumeType        string    `json:"volume_type"` // 通用型SSD, 超高IOSSD, etc.
	Series            string    `json:"series"`
	PricePerGBMonthly float64   `json:"price_per_gb_monthly"` // 每GB每月价格
	CreatedAt         time.Time `json:"created_at"`
}
