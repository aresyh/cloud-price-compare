package models

import "time"

// News 每日资讯模型
type News struct {
	ID         uint      `gorm:"primaryKey"`
	Title      string    `json:"title"`       // 标题
	URL        string    `json:"url"`         // 原文链接
	Source     string    `json:"source"`      // 来源
	Category   string    `json:"category"`    // 分类：AI, 大模型, Tokens, Agent
	PublishedAt time.Time `json:"published_at"`// 发布时间
	Summary    string    `json:"summary"`     // 摘要
	CreatedAt  time.Time `json:"created_at"`
}
