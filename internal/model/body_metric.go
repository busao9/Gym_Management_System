// Package model 定义了系统中使用的数据模型
package model

import (
	"time"

	"gorm.io/gorm"
)

// BodyMetric 表示用户的身体指标记录
type BodyMetric struct {
	ID           uint           `json:"id" gorm:"primaryKey"`         // 主键ID
	UserID       uint           `json:"user_id" gorm:"not null"`      // 用户ID
	Height       float64        `json:"height" gorm:"default:0"`      // 身高，单位：厘米
	Weight       float64        `json:"weight" gorm:"not null"`       // 体重，单位：公斤
	Measurements Measurements   `json:"measurements" gorm:"embedded"` // 身体围度测量值
	RecordedAt   time.Time      `json:"recorded_at" gorm:"not null"`  // 记录时间
	CreatedAt    time.Time      `json:"created_at"`                   // 创建时间
	UpdatedAt    time.Time      `json:"updated_at"`                   // 更新时间
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`               // 软删除标记
}

// Measurements 表示用户的身体围度测量值
type Measurements struct {
	Chest      float64 `json:"chest" gorm:"default:0"`       // 胸围，单位：厘米
	Waist      float64 `json:"waist" gorm:"default:0"`       // 腰围，单位：厘米
	Hips       float64 `json:"hips" gorm:"default:0"`        // 臀围，单位：厘米
	LeftArm    float64 `json:"left_arm" gorm:"default:0"`    // 左臂围，单位：厘米
	RightArm   float64 `json:"right_arm" gorm:"default:0"`   // 右臂围，单位：厘米
	LeftThigh  float64 `json:"left_thigh" gorm:"default:0"`  // 左大腿围，单位：厘米
	RightThigh float64 `json:"right_thigh" gorm:"default:0"` // 右大腿围，单位：厘米
}
