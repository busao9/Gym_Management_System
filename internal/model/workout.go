// Package model 定义了系统中使用的数据模型
package model

import (
	"time"

	"gorm.io/gorm"
)

// WorkoutSession 表示系统中的训练会话
type WorkoutSession struct {
	ID        uint            `json:"id" gorm:"primaryKey"`         // 主键ID
	UserID    uint            `json:"user_id" gorm:"not null"`      // 用户ID
	Name      string          `json:"name" gorm:"not null"`          // 会话名称
	Date      time.Time       `json:"date" gorm:"not null"`          // 训练日期
	Duration  int             `json:"duration" gorm:"not null"`      // 训练时长，单位：分钟
	Rating    int             `json:"rating" gorm:"default:0"`       // 1-5评分
	Notes     string          `json:"notes" gorm:"type:text"`        // 训练备注
	Details   []WorkoutDetail `json:"details" gorm:"foreignKey:SessionID"` // 训练详情
	CreatedAt time.Time       `json:"created_at"`                     // 创建时间
	UpdatedAt time.Time       `json:"updated_at"`                     // 更新时间
	DeletedAt gorm.DeletedAt  `json:"-" gorm:"index"`               // 软删除标记
}

// WorkoutDetail 表示训练会话的详细信息
type WorkoutDetail struct {
	ID           uint           `json:"id" gorm:"primaryKey"`         // 主键ID
	SessionID    uint           `json:"session_id" gorm:"not null"`    // 会话ID
	ExerciseID   uint           `json:"exercise_id" gorm:"not null"`   // 锻炼ID
	Exercise     Exercise       `json:"exercise" gorm:"foreignKey:ExerciseID"` // 锻炼信息
	ExerciseName string         `json:"exercise_name" gorm:"size:100;not null"` // 锻炼名称
	Weight       float64        `json:"weight" gorm:"not null"`        // 重量，单位：公斤
	SetNumber    int            `json:"set_number" gorm:"not null"`    // 组数
	Reps         int            `json:"reps" gorm:"not null"`          // 次数
	RestTime     int            `json:"rest_time" gorm:"not null"`     // 休息时间，单位：秒
	Status       string         `json:"status" gorm:"size:20;default:normal"` // 状态
	CreatedAt    time.Time      `json:"created_at"`                     // 创建时间
	UpdatedAt    time.Time      `json:"updated_at"`                     // 更新时间
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`               // 软删除标记
}

// WorkoutTemplate 表示保存的训练模板
type WorkoutTemplate struct {
	ID          uint           `json:"id" gorm:"primaryKey"`         // 主键ID
	UserID      uint           `json:"user_id" gorm:"not null"`      // 用户ID
	Name        string         `json:"name" gorm:"not null"`          // 模板名称
	Description string         `json:"description" gorm:"type:text"`  // 模板描述
	Details     string         `json:"details" gorm:"type:text"`      // 以JSON字符串形式存储模板详情
	CreatedAt   time.Time      `json:"created_at"`                     // 创建时间
	UpdatedAt   time.Time      `json:"updated_at"`                     // 更新时间
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`               // 软删除标记
}
