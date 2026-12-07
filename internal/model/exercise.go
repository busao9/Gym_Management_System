// Package model 定义了系统中使用的数据模型
package model

import (
	"time"

	"gorm.io/gorm"
)

// Exercise 表示系统中的健身锻炼
type Exercise struct {
	ID          uint           `json:"id" gorm:"primaryKey"`                                // 主键ID
	Name        string         `json:"name" gorm:"type:varchar(100);not null"`              // 锻炼名称
	Category    string         `json:"category" gorm:"type:varchar(20);not null;index"`     // 锻炼类别：胸部/背部/腿部/肩部/手臂/核心/有氧
	MuscleGroup string         `json:"muscle_group" gorm:"type:varchar(20);not null;index"` // 主要针对的肌肉群
	Difficulty  string         `json:"difficulty" gorm:"type:varchar(20);not null;index"`   // 难度级别：初级/中级/高级
	Description string         `json:"description" gorm:"type:text"`                        // 锻炼描述
	ImageURL    string         `json:"image_url" gorm:"type:varchar(255)"`                  // 演示图片或GIF的URL
	IsCustom    bool           `json:"is_custom" gorm:"default:false"`                      // 是否为用户自定义锻炼
	UserID      uint           `json:"user_id" gorm:"default:0;index"`                      // 0表示系统锻炼，用户ID表示自定义锻炼
	CreatedAt   time.Time      `json:"created_at"`                                          // 创建时间
	UpdatedAt   time.Time      `json:"updated_at"`                                          // 更新时间
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`                                      // 软删除标记
}
