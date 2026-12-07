// Package service 定义了系统中使用的业务逻辑服务
package service

import (
	"errors"

	"github.com/gym-management-system/internal/model"
)

var (
	ErrExerciseNotFound           = errors.New("exercise not found")
	ErrUnauthorizedExerciseAccess = errors.New("unauthorized exercise access")
)

// ExerciseRepository 定义运动仓库接口
type ExerciseRepository interface {
	Create(exercise *model.Exercise) error
	FindByID(id uint) (*model.Exercise, error)
	FindByName(name string) (*model.Exercise, error)
	FindAll(category, difficulty string, userID uint) ([]model.Exercise, error)
	FindCustomExercises(userID uint) ([]model.Exercise, error)
	Update(exercise *model.Exercise) error
	Delete(id uint, userID uint) error
}

// ExerciseService 处理锻炼相关的业务逻辑
type ExerciseService struct {
	exerciseRepo ExerciseRepository // 运动仓库
}

// NewExerciseService 创建一个新的ExerciseService实例
func NewExerciseService(exerciseRepo ExerciseRepository) *ExerciseService {
	return &ExerciseService{
		exerciseRepo: exerciseRepo,
	}
}

// CreateExerciseInput 表示创建锻炼的输入
type CreateExerciseInput struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`                                        // 动作名称
	Category    string `json:"category" binding:"required,oneof=chest back legs shoulders arms core cardio"` // 动作类别
	MuscleGroup string `json:"muscle_group" binding:"required"`                                              // 目标肌群
	Difficulty  string `json:"difficulty" binding:"required,oneof=beginner intermediate advanced"`           // 难度级别
	Description string `json:"description"`                                                                  // 动作描述
	ImageURL    string `json:"image_url"`                                                                    // 图片URL
}

// UpdateExerciseInput 表示更新锻炼的输入
type UpdateExerciseInput struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`                                        // 动作名称
	Category    string `json:"category" binding:"required,oneof=chest back legs shoulders arms core cardio"` // 动作类别
	MuscleGroup string `json:"muscle_group" binding:"required"`                                              // 目标肌群
	Difficulty  string `json:"difficulty" binding:"required,oneof=beginner intermediate advanced"`           // 难度级别
	Description string `json:"description"`                                                                  // 动作描述
	ImageURL    string `json:"image_url"`                                                                    // 图片URL
}

// GetExercises 返回所有锻炼，可选按类别和难度过滤，包含系统动作和当前用户的自定义动作
func (s *ExerciseService) GetExercises(category, difficulty string, userID uint) ([]model.Exercise, error) {
	return s.exerciseRepo.FindAll(category, difficulty, userID)
}

// GetCustomExercises 返回特定用户的所有自定义锻炼
func (s *ExerciseService) GetCustomExercises(userID uint) ([]model.Exercise, error) {
	return s.exerciseRepo.FindCustomExercises(userID)
}

// GetExerciseByID 通过ID返回锻炼
func (s *ExerciseService) GetExerciseByID(id uint, userID uint) (*model.Exercise, error) {
	exercise, err := s.exerciseRepo.FindByID(id)
	if err != nil {
		return nil, ErrExerciseNotFound
	}

	// 检查用户是否有权访问此锻炼
	if exercise.IsCustom && exercise.UserID != userID {
		return nil, ErrUnauthorizedExerciseAccess
	}

	return exercise, nil
}

// CreateExercise 为用户创建一个新的自定义锻炼
func (s *ExerciseService) CreateExercise(input *CreateExerciseInput, userID uint) (*model.Exercise, error) {
	exercise := &model.Exercise{
		Name:        input.Name,
		Category:    input.Category,
		MuscleGroup: input.MuscleGroup,
		Difficulty:  input.Difficulty,
		Description: input.Description,
		ImageURL:    input.ImageURL,
		IsCustom:    true,
		UserID:      userID,
	}

	if err := s.exerciseRepo.Create(exercise); err != nil {
		return nil, err
	}

	return exercise, nil
}

// UpdateExercise 更新现有的自定义锻炼
func (s *ExerciseService) UpdateExercise(id uint, input *UpdateExerciseInput, userID uint) (*model.Exercise, error) {
	// 获取锻炼
	exercise, err := s.exerciseRepo.FindByID(id)
	if err != nil {
		return nil, ErrExerciseNotFound
	}

	// 检查用户是否有权限更新此锻炼
	if !exercise.IsCustom || exercise.UserID != userID {
		return nil, ErrUnauthorizedExerciseAccess
	}

	// 更新锻炼
	exercise.Name = input.Name
	exercise.Category = input.Category
	exercise.MuscleGroup = input.MuscleGroup
	exercise.Difficulty = input.Difficulty
	exercise.Description = input.Description
	exercise.ImageURL = input.ImageURL

	if err := s.exerciseRepo.Update(exercise); err != nil {
		return nil, err
	}

	return exercise, nil
}

// DeleteExercise 删除自定义锻炼
func (s *ExerciseService) DeleteExercise(id uint, userID uint) error {
	err := s.exerciseRepo.Delete(id, userID)
	if err != nil {
		return ErrExerciseNotFound
	}
	return nil
}
