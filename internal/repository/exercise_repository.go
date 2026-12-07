// Package repository 定义了系统中使用的数据仓库
package repository

import (
	"github.com/gym-management-system/internal/model"
	"gorm.io/gorm"
)

// ExerciseRepository 处理锻炼相关的数据库操作
type ExerciseRepository struct {
	db *gorm.DB // 数据库连接
}

// NewExerciseRepository 创建一个新的ExerciseRepository实例
func NewExerciseRepository(db *gorm.DB) *ExerciseRepository {
	return &ExerciseRepository{db: db}
}

// GetDB 获取数据库实例
func (r *ExerciseRepository) GetDB() *gorm.DB {
	return r.db
}

// Create 在数据库中创建一个新的锻炼
func (r *ExerciseRepository) Create(exercise *model.Exercise) error {
	return r.db.Create(exercise).Error
}

// FindByID 通过ID查找锻炼
func (r *ExerciseRepository) FindByID(id uint) (*model.Exercise, error) {
	var exercise model.Exercise
	err := r.db.First(&exercise, id).Error
	if err != nil {
		return nil, err
	}
	return &exercise, nil
}

// FindAll 返回所有锻炼，可选按类别和难度过滤，包含系统动作和当前用户的自定义动作（如果userID不为0）
func (r *ExerciseRepository) FindAll(category, difficulty string, userID uint) ([]model.Exercise, error) {
	var exercises []model.Exercise
	query := r.db.Where("user_id = ? AND is_custom = ?", 0, false) // 包含系统锻炼

	// 如果userID不为0，还包含当前用户的自定义动作
	if userID != 0 {
		query = query.Or("is_custom = ? AND user_id = ?", true, userID)
	}

	// 应用分类过滤
	if category != "" {
		query = query.Where("category = ?", category)
	}

	// 应用难度过滤
	if difficulty != "" {
		query = query.Where("difficulty = ?", difficulty)
	}

	err := query.Find(&exercises).Error
	return exercises, err
}

// FindCustomExercises 返回特定用户的所有自定义锻炼
func (r *ExerciseRepository) FindCustomExercises(userID uint) ([]model.Exercise, error) {
	var exercises []model.Exercise
	err := r.db.Where("user_id = ? AND is_custom = ?", userID, true).Find(&exercises).Error
	return exercises, err
}

// Update 在数据库中更新锻炼
func (r *ExerciseRepository) Update(exercise *model.Exercise) error {
	return r.db.Save(exercise).Error
}

// Delete 从数据库中删除锻炼
func (r *ExerciseRepository) Delete(id uint, userID uint) error {
	// 只允许删除用户创建的自定义锻炼
	return r.db.Where("id = ? AND user_id = ? AND is_custom = ?", id, userID, true).Delete(&model.Exercise{}).Error
}

// FindByName 根据名称查找锻炼
func (r *ExerciseRepository) FindByName(name string) (*model.Exercise, error) {
	var exercise model.Exercise
	err := r.db.Where("name = ?", name).First(&exercise).Error
	if err != nil {
		return nil, err
	}
	return &exercise, nil
}
