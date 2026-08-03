// Package model 定义 GORM 实体，对应数据库表结构。
package model

import (
	"time"

	"gorm.io/gorm"
)

// Base 抽取各表共有的主键与时间戳字段。
// DeletedAt 启用 GORM 软删除：DELETE 时写 deleted_at，查询默认过滤已删记录。
type Base struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
