// Package repository 定义了系统中使用的数据仓库
package repository

import (
	"github.com/gym-management-system/internal/model"
	"gorm.io/gorm"
)

// PlanRepository 训练计划仓库接口
type PlanRepository interface {
	// 主要计划相关方法
	CreateMainPlan(plan *model.MainPlan) error
	GetMainPlanByUserID(userID uint) (*model.MainPlan, error)
	UpdateMainPlan(plan *model.MainPlan) error
	DeleteMainPlan(userID uint) error
	DeleteMainPlanWithUnscoped(userID uint) error

	// 具体计划相关方法
	CreateSpecificPlan(plan *model.SpecificPlan) error
	GetSpecificPlanByUserID(userID uint) (*model.SpecificPlan, error)
	UpdateSpecificPlan(plan *model.SpecificPlan) error
	DeleteSpecificPlan(userID uint) error
	DeleteSpecificPlanWithUnscoped(userID uint) error
}

// planRepository 训练计划仓库实现
type planRepository struct {
	db *gorm.DB // 数据库连接
}

// NewPlanRepository 创建训练计划仓库实例
func NewPlanRepository(db *gorm.DB) PlanRepository {
	return &planRepository{db: db}
}

// --- 主要计划实现 ---

// CreateMainPlan 创建主要计划
func (r *planRepository) CreateMainPlan(plan *model.MainPlan) error {
	return r.db.Create(plan).Error
}

// GetMainPlanByUserID 根据用户ID获取主要计划
func (r *planRepository) GetMainPlanByUserID(userID uint) (*model.MainPlan, error) {
	var plan model.MainPlan
	result := r.db.Where("user_id = ?", userID).First(&plan)
	if result.Error != nil {
		return nil, result.Error
	}
	return &plan, nil
}

// UpdateMainPlan 更新主要计划
func (r *planRepository) UpdateMainPlan(plan *model.MainPlan) error {
	return r.db.Save(plan).Error
}

// DeleteMainPlan 删除主要计划
func (r *planRepository) DeleteMainPlan(userID uint) error {
	// GORM的Delete方法不会返回ErrRecordNotFound错误，即使没有找到匹配的记录
	// 所以这里直接调用Delete方法，不需要处理ErrRecordNotFound错误
	result := r.db.Where("user_id = ?", userID).Delete(&model.MainPlan{})
	return result.Error
}

// --- 具体计划实现 ---

// CreateSpecificPlan 创建具体计划
func (r *planRepository) CreateSpecificPlan(plan *model.SpecificPlan) error {
	return r.db.Create(plan).Error
}

// GetSpecificPlanByUserID 根据用户ID获取具体计划
func (r *planRepository) GetSpecificPlanByUserID(userID uint) (*model.SpecificPlan, error) {
	var plan model.SpecificPlan
	result := r.db.Where("user_id = ?", userID).First(&plan)
	if result.Error != nil {
		return nil, result.Error
	}
	return &plan, nil
}

// UpdateSpecificPlan 更新具体计划
func (r *planRepository) UpdateSpecificPlan(plan *model.SpecificPlan) error {
	return r.db.Save(plan).Error
}

// DeleteSpecificPlan 删除具体计划
func (r *planRepository) DeleteSpecificPlan(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.SpecificPlan{}).Error
}

// DeleteMainPlanWithUnscoped 删除主要计划（包括已删除的）
func (r *planRepository) DeleteMainPlanWithUnscoped(userID uint) error {
	return r.db.Unscoped().Where("user_id = ?", userID).Delete(&model.MainPlan{}).Error
}

// DeleteSpecificPlanWithUnscoped 删除具体计划（包括已删除的）
func (r *planRepository) DeleteSpecificPlanWithUnscoped(userID uint) error {
	return r.db.Unscoped().Where("user_id = ?", userID).Delete(&model.SpecificPlan{}).Error
}
