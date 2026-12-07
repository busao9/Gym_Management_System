// Package repository 定义了系统中使用的数据仓库
package repository

import (
	"time"

	"github.com/gym-management-system/internal/model"
	"gorm.io/gorm"
)

// WorkoutRepository 处理训练相关的数据库操作
type WorkoutRepository struct {
	db *gorm.DB // 数据库连接
}

// NewWorkoutRepository 创建一个新的WorkoutRepository实例
func NewWorkoutRepository(db *gorm.DB) *WorkoutRepository {
	return &WorkoutRepository{db: db}
}

// GetDB 获取数据库实例
func (r *WorkoutRepository) GetDB() *gorm.DB {
	return r.db
}

// CreateSession 创建一个带有详细信息的新训练会话
func (r *WorkoutRepository) CreateSession(session *model.WorkoutSession) error {
	return r.db.Create(session).Error
}

// FindSessionByID 通过ID查找带有详细信息的训练会话
func (r *WorkoutRepository) FindSessionByID(id uint, userID uint) (*model.WorkoutSession, error) {
	var session model.WorkoutSession
	err := r.db.Preload("Details.Exercise").Where("id = ? AND user_id = ?", id, userID).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// FindAllSessions 查找用户的所有训练会话，带有可选的日期过滤
func (r *WorkoutRepository) FindAllSessions(userID uint, startDate, endDate time.Time) ([]model.WorkoutSession, error) {
	var sessions []model.WorkoutSession
	query := r.db.Preload("Details.Exercise").Where("user_id = ?", userID)

	if !startDate.IsZero() {
		query = query.Where("date >= ?", startDate)
	}

	if !endDate.IsZero() {
		query = query.Where("date <= ?", endDate)
	}

	err := query.Order("date DESC").Find(&sessions).Error
	return sessions, err
}

// UpdateSession 更新训练会话
func (r *WorkoutRepository) UpdateSession(session *model.WorkoutSession) error {
	return r.db.Save(session).Error
}

// DeleteWorkoutDetails 删除训练会话的所有详细信息
func (r *WorkoutRepository) DeleteWorkoutDetails(sessionID uint) error {
	return r.db.Where("session_id = ?", sessionID).Delete(&model.WorkoutDetail{}).Error
}

// DeleteSession 删除训练会话及其详细信息
func (r *WorkoutRepository) DeleteSession(id uint, userID uint) error {
	// 首先删除训练详细信息
	if err := r.db.Where("session_id = ?", id).Delete(&model.WorkoutDetail{}).Error; err != nil {
		return err
	}

	// 删除训练会话
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.WorkoutSession{}).Error
}

// CreateTemplate 创建一个新的训练模板
func (r *WorkoutRepository) CreateTemplate(template *model.WorkoutTemplate) error {
	return r.db.Create(template).Error
}

// FindTemplateByID 通过ID查找训练模板
func (r *WorkoutRepository) FindTemplateByID(id uint, userID uint) (*model.WorkoutTemplate, error) {
	var template model.WorkoutTemplate
	// 不再预加载关联数据，因为Details现在是JSON字符串
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// FindAllTemplates 查找用户的所有训练模板
func (r *WorkoutRepository) FindAllTemplates(userID uint) ([]model.WorkoutTemplate, error) {
	var templates []model.WorkoutTemplate
	// 不再预加载关联数据，因为Details现在是JSON字符串
	err := r.db.Where("user_id = ?", userID).Find(&templates).Error
	return templates, err
}

// UpdateTemplate 更新训练模板
func (r *WorkoutRepository) UpdateTemplate(template *model.WorkoutTemplate) error {
	// 直接更新模板，包括Details字段的JSON字符串
	return r.db.Save(template).Error
}

// DeleteTemplate 删除训练模板
func (r *WorkoutRepository) DeleteTemplate(id uint, userID uint) error {
	// 直接删除模板，因为详情现在存储在模板表中
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.WorkoutTemplate{}).Error
}
