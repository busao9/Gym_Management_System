// Package model 定义了系统中使用的数据模型
package model

import (
	"time"

	"gorm.io/gorm"
)

// PlanType 计划类型枚举
type PlanType string

const (
	PlanTypeMuscleGain PlanType = "muscle_gain" // 增肌
	PlanTypeFatLoss    PlanType = "fat_loss"    // 减脂
	PlanTypeHealth     PlanType = "health"      // 保持健康
	PlanTypeStrength   PlanType = "strength"    // 提升力量
)

// MainPlan 主要计划 - 基于健身目标
type MainPlan struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`                   // 计划ID
	UserID             uint           `gorm:"uniqueIndex" json:"user_id"`             // 用户ID（每个用户只能有一个主要计划）
	Type               PlanType       `gorm:"not null;type:varchar(20)" json:"type"`  // 计划类型：增肌、减脂、保持健康、提升力量
	Name               string         `gorm:"not null;type:varchar(100)" json:"name"` // 计划名称
	StartDate          time.Time      `gorm:"not null" json:"start_date"`             // 计划开始日期
	EndDate            time.Time      `gorm:"not null" json:"end_date"`               // 计划结束日期
	TargetWeightChange float64        `json:"target_weight_change"`                   // 目标体重变化（增肌为正，减脂为负）
	CurrentWeight      float64        `json:"current_weight"`                         // 当前体重
	InitialWeight      float64        `json:"initial_weight"`                         // 初始体重
	CreatedAt          time.Time      `json:"created_at"`                             // 创建时间
	UpdatedAt          time.Time      `json:"updated_at"`                             // 更新时间
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`                         // 删除时间（软删除）
	User               User           `gorm:"foreignKey:UserID" json:"-"`             // 关联的用户
}

// SpecificPlan 具体计划 - 训练循环安排
type SpecificPlan struct {
	ID             uint           `gorm:"primaryKey" json:"id"`                   // 计划ID
	UserID         uint           `gorm:"uniqueIndex" json:"user_id"`             // 用户ID（每个用户只能有一个具体计划）
	Name           string         `gorm:"not null;type:varchar(100)" json:"name"` // 计划名称
	Description    string         `gorm:"type:varchar(255)" json:"description"`   // 计划描述
	WorkoutDays    int            `gorm:"not null;default:3" json:"workout_days"` // 训练日数量
	RestDays       int            `gorm:"not null;default:1" json:"rest_days"`    // 休息日数量
	CycleDayData   string         `gorm:"type:text" json:"cycle_day_data"`        // 循环天详细数据（JSON数组字符串）
	CycleStartDate time.Time      `gorm:"not null" json:"cycle_start_date"`       // 循环起始日期
	CreatedAt      time.Time      `json:"created_at"`                             // 创建时间
	UpdatedAt      time.Time      `json:"updated_at"`                             // 更新时间
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`                         // 删除时间（软删除）
	User           User           `gorm:"foreignKey:UserID" json:"-"`             // 关联的用户
}
