// service 包包含动作服务的测试代码
// 负责测试动作的创建、更新、删除和查询等功能
package service

import (
	"testing"

	"github.com/gym-management-system/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockExerciseRepositoryForTest 模拟ExerciseRepository
type MockExerciseRepositoryForTest struct {
	mock.Mock
}

func (m *MockExerciseRepositoryForTest) Create(exercise *model.Exercise) error {
	args := m.Called(exercise)
	return args.Error(0)
}

func (m *MockExerciseRepositoryForTest) FindByID(id uint) (*model.Exercise, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForTest) FindByName(name string) (*model.Exercise, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForTest) FindAll(category, difficulty string, userID uint) ([]model.Exercise, error) {
	args := m.Called(category, difficulty, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForTest) FindCustomExercises(userID uint) ([]model.Exercise, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForTest) Update(exercise *model.Exercise) error {
	args := m.Called(exercise)
	return args.Error(0)
}

func (m *MockExerciseRepositoryForTest) Delete(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func TestExerciseService_GetExercises_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟动作列表
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
			IsCustom:    false,
		},
		{
			ID:          2,
			Name:        "深蹲",
			Category:    "legs",
			MuscleGroup: "legs",
			Difficulty:  "intermediate",
			IsCustom:    false,
		},
	}

	// 设置Mock期望
	mockRepo.On("FindAll", "", "", uint(1)).Return(mockExercises, nil)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	exercises, err := exerciseService.GetExercises("", "", 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercises)
	assert.Len(t, exercises, 2)
	assert.Equal(t, "卧推", exercises[0].Name)
	assert.Equal(t, "深蹲", exercises[1].Name)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_GetCustomExercises_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟自定义动作列表
	mockCustomExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "自定义卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
			IsCustom:    true,
			UserID:      1,
		},
	}

	// 设置Mock期望
	mockRepo.On("FindCustomExercises", uint(1)).Return(mockCustomExercises, nil)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	exercises, err := exerciseService.GetCustomExercises(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercises)
	assert.Len(t, exercises, 1)
	assert.Equal(t, "自定义卧推", exercises[0].Name)
	assert.True(t, exercises[0].IsCustom)
	assert.Equal(t, uint(1), exercises[0].UserID)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_GetExerciseByID_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟系统动作
	mockExercise := &model.Exercise{
		ID:          1,
		Name:        "卧推",
		Category:    "chest",
		MuscleGroup: "chest",
		Difficulty:  "intermediate",
		IsCustom:    false,
	}

	// 设置Mock期望
	mockRepo.On("FindByID", uint(1)).Return(mockExercise, nil)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	exercise, err := exerciseService.GetExerciseByID(1, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercise)
	assert.Equal(t, "卧推", exercise.Name)
	assert.False(t, exercise.IsCustom)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_GetExerciseByID_CustomExercise_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟自定义动作
	mockExercise := &model.Exercise{
		ID:          1,
		Name:        "自定义卧推",
		Category:    "chest",
		MuscleGroup: "chest",
		Difficulty:  "intermediate",
		IsCustom:    true,
		UserID:      1,
	}

	// 设置Mock期望
	mockRepo.On("FindByID", uint(1)).Return(mockExercise, nil)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	exercise, err := exerciseService.GetExerciseByID(1, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercise)
	assert.Equal(t, "自定义卧推", exercise.Name)
	assert.True(t, exercise.IsCustom)
	assert.Equal(t, uint(1), exercise.UserID)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_GetExerciseByID_UnauthorizedAccess(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟其他用户的自定义动作
	mockExercise := &model.Exercise{
		ID:          1,
		Name:        "自定义卧推",
		Category:    "chest",
		MuscleGroup: "chest",
		Difficulty:  "intermediate",
		IsCustom:    true,
		UserID:      2, // 其他用户ID
	}

	// 设置Mock期望
	mockRepo.On("FindByID", uint(1)).Return(mockExercise, nil)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	exercise, err := exerciseService.GetExerciseByID(1, 1) // 用户1尝试访问用户2的自定义动作

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrUnauthorizedExerciseAccess, err)
	assert.Nil(t, exercise)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_GetExerciseByID_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 设置Mock期望 - 返回错误表示动作不存在
	mockRepo.On("FindByID", uint(1)).Return(nil, assert.AnError)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	exercise, err := exerciseService.GetExerciseByID(1, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrExerciseNotFound, err)
	assert.Nil(t, exercise)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_CreateExercise_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 设置Mock期望
	mockRepo.On("Create", mock.Anything).Return(nil)

	exerciseService := NewExerciseService(mockRepo)

	input := &CreateExerciseInput{
		Name:        "自定义深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "intermediate",
		Description: "自定义深蹲动作",
		ImageURL:    "https://example.com/squat.jpg",
	}

	// 执行测试
	exercise, err := exerciseService.CreateExercise(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercise)
	assert.Equal(t, "自定义深蹲", exercise.Name)
	assert.Equal(t, "legs", exercise.Category)
	assert.Equal(t, "legs", exercise.MuscleGroup)
	assert.Equal(t, "intermediate", exercise.Difficulty)
	assert.Equal(t, "自定义深蹲动作", exercise.Description)
	assert.Equal(t, "https://example.com/squat.jpg", exercise.ImageURL)
	assert.True(t, exercise.IsCustom)
	assert.Equal(t, uint(1), exercise.UserID)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_UpdateExercise_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟现有自定义动作
	mockExercise := &model.Exercise{
		ID:          1,
		Name:        "自定义深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "intermediate",
		Description: "自定义深蹲动作",
		ImageURL:    "https://example.com/squat.jpg",
		IsCustom:    true,
		UserID:      1,
	}

	// 设置Mock期望
	mockRepo.On("FindByID", uint(1)).Return(mockExercise, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)

	exerciseService := NewExerciseService(mockRepo)

	input := &UpdateExerciseInput{
		Name:        "更新后的自定义深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "advanced",
		Description: "更新后的自定义深蹲动作",
		ImageURL:    "https://example.com/updated-squat.jpg",
	}

	// 执行测试
	exercise, err := exerciseService.UpdateExercise(1, input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercise)
	assert.Equal(t, "更新后的自定义深蹲", exercise.Name)
	assert.Equal(t, "advanced", exercise.Difficulty)
	assert.Equal(t, "更新后的自定义深蹲动作", exercise.Description)
	assert.Equal(t, "https://example.com/updated-squat.jpg", exercise.ImageURL)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_UpdateExercise_UnauthorizedAccess(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟其他用户的自定义动作
	mockExercise := &model.Exercise{
		ID:          1,
		Name:        "自定义深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "intermediate",
		IsCustom:    true,
		UserID:      2, // 其他用户ID
	}

	// 设置Mock期望
	mockRepo.On("FindByID", uint(1)).Return(mockExercise, nil)

	exerciseService := NewExerciseService(mockRepo)

	input := &UpdateExerciseInput{
		Name:        "更新后的自定义深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "advanced",
		Description: "更新后的自定义深蹲动作",
		ImageURL:    "https://example.com/updated-squat.jpg",
	}

	// 执行测试
	exercise, err := exerciseService.UpdateExercise(1, input, 1) // 用户1尝试更新用户2的自定义动作

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrUnauthorizedExerciseAccess, err)
	assert.Nil(t, exercise)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_UpdateExercise_SystemExercise(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 模拟系统动作
	mockExercise := &model.Exercise{
		ID:          1,
		Name:        "深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "intermediate",
		IsCustom:    false, // 系统动作
	}

	// 设置Mock期望
	mockRepo.On("FindByID", uint(1)).Return(mockExercise, nil)

	exerciseService := NewExerciseService(mockRepo)

	input := &UpdateExerciseInput{
		Name:        "更新后的深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "advanced",
		Description: "更新后的深蹲动作",
		ImageURL:    "https://example.com/updated-squat.jpg",
	}

	// 执行测试
	exercise, err := exerciseService.UpdateExercise(1, input, 1) // 尝试更新系统动作

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrUnauthorizedExerciseAccess, err)
	assert.Nil(t, exercise)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_UpdateExercise_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 设置Mock期望 - 返回错误表示动作不存在
	mockRepo.On("FindByID", uint(1)).Return(nil, assert.AnError)

	exerciseService := NewExerciseService(mockRepo)

	input := &UpdateExerciseInput{
		Name:        "更新后的深蹲",
		Category:    "legs",
		MuscleGroup: "legs",
		Difficulty:  "advanced",
		Description: "更新后的深蹲动作",
		ImageURL:    "https://example.com/updated-squat.jpg",
	}

	// 执行测试
	exercise, err := exerciseService.UpdateExercise(1, input, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrExerciseNotFound, err)
	assert.Nil(t, exercise)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_DeleteExercise_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 设置Mock期望
	mockRepo.On("Delete", uint(1), uint(1)).Return(nil)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	err := exerciseService.DeleteExercise(1, 1)

	// 验证结果
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestExerciseService_DeleteExercise_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockExerciseRepositoryForTest{}

	// 设置Mock期望 - 返回错误表示动作不存在
	mockRepo.On("Delete", uint(1), uint(1)).Return(assert.AnError)

	exerciseService := NewExerciseService(mockRepo)

	// 执行测试
	err := exerciseService.DeleteExercise(1, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrExerciseNotFound, err)
	mockRepo.AssertExpectations(t)
}
