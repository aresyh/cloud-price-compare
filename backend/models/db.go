package models

import (
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// InitDB 初始化数据库
func InitDB(dbPath string) (*gorm.DB, error) {
	absPath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(absPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移所有模型
	err = db.AutoMigrate(
		&ComputeInstance{},
		&BlockStorage{},
		&ObjectStorage{},
		&LLMToken{},
		&Database{},
		&Middleware{},
		&Security{},
		&News{},
	)
	if err != nil {
		return nil, err
	}

	return db, nil
}
