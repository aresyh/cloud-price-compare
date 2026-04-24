package models

import "time"

type LLMToken struct {
	ID             uint      `gorm:"primaryKey"`
	Vendor         string    `json:"vendor"` // openai, anthropic, baidu, aliyun, etc.
	ModelName      string    `json:"model_name"`
	ModelFullName  string    `json:"model_full_name"`
	InputPricePerK  float64   `json:"input_price_per_k"` // 每千输入token价格
	OutputPricePerK float64   `json:"output_price_per_k"` // 每千输出token价格
	Currency        string    `json:"currency"` // USD, CNY
	CreatedAt      time.Time `json:"created_at"`
}
