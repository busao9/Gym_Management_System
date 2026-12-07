// service 包包含训练服务的测试代码
// 负责测试训练会话和训练模板的创建、更新、删除和查询等功能
package service

import (
	"testing"
	"time"

	"github.com/gym-management-system/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockWorkoutRepository 模拟WorkoutRepository

type MockWorkoutRepository struct {
	mock.Mock
}

func (m *MockWorkoutRepository) CreateSession(session *model.WorkoutSession) error {
	args := m.Called(session)
	return args.Error(0)
}

func (m *MockWorkoutRepository) FindSessionByID(id uint, userID uint) (*model.WorkoutSession, error) {
	args := m.Called(id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.WorkoutSession), args.Error(1)
}

func (m *MockWorkoutRepository) FindAllSessions(userID uint, startDate time.Time, endDate time.Time) ([]model.WorkoutSession, error) {
	args := m.Called(userID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.WorkoutSession), args.Error(1)
}

func (m *MockWorkoutRepository) UpdateSession(session *model.WorkoutSession) error {
	args := m.Called(session)
	return args.Error(0)
}

func (m *MockWorkoutRepository) DeleteSession(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func (m *MockWorkoutRepository) DeleteWorkoutDetails(sessionID uint) error {
	args := m.Called(sessionID)
	return args.Error(0)
}

func (m *MockWorkoutRepository) CreateTemplate(template *model.WorkoutTemplate) error {
	args := m.Called(template)
	return args.Error(0)
}

func (m *MockWorkoutRepository) FindTemplateByID(id uint, userID uint) (*model.WorkoutTemplate, error) {
	args := m.Called(id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.WorkoutTemplate), args.Error(1)
}

func (m *MockWorkoutRepository) FindAllTemplates(userID uint) ([]model.WorkoutTemplate, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.WorkoutTemplate), args.Error(1)
}

func (m *MockWorkoutRepository) UpdateTemplate(template *model.WorkoutTemplate) error {
	args := m.Called(template)
	return args.Error(0)
}

func (m *MockWorkoutRepository) DeleteTemplate(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func (m *MockWorkoutRepository) GetDB() *gorm.DB {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*gorm.DB)
}

// MockExerciseRepository 模拟ExerciseRepository

type MockExerciseRepository struct {
	mock.Mock
}

func (m *MockExerciseRepository) FindByID(id uint) (*model.Exercise, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Exercise), args.Error(1)
}

func (m *MockExerciseRepository) FindByName(name string) (*model.Exercise, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Exercise), args.Error(1)
}

func (m *MockExerciseRepository) FindAll(category, difficulty string, userID uint) ([]model.Exercise, error) {
	args := m.Called(category, difficulty, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Exercise), args.Error(1)
}

func (m *MockExerciseRepository) Create(exercise *model.Exercise) error {
	args := m.Called(exercise)
	return args.Error(0)
}

func (m *MockExerciseRepository) Update(exercise *model.Exercise) error {
	args := m.Called(exercise)
	return args.Error(0)
}

func (m *MockExerciseRepository) Delete(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func (m *MockExerciseRepository) FindCustomExercises(userID uint) ([]model.Exercise, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Exercise), args.Error(1)
}

// MockRedisCache 模拟RedisCache

type MockRedisCache struct {
	mock.Mock
}

func (m *MockRedisCache) Get(key string, dest interface{}) error {
	args := m.Called(key, dest)
	return args.Error(0)
}

func (m *MockRedisCache) Set(key string, value interface{}, expiration time.Duration) error {
	args := m.Called(key, value, expiration)
	return args.Error(0)
}

func (m *MockRedisCache) Delete(key string) error {
	args := m.Called(key)
	return args.Error(0)
}

func (m *MockRedisCache) Exists(key string) (bool, error) {
	args := m.Called(key)
	return args.Bool(0), args.Error(1)
}

func TestWorkoutService_CreateSession_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	mockExerciseRepo.On("FindByName", "哑铃卧推").Return(&model.Exercise{ID: 1, Name: "哑铃卧推"}, nil)
	mockWorkoutRepo.On("CreateSession", mock.Anything).Return(nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	input := &CreateSessionInput{
		Name:     "测试训练",
		Date:     time.Now(),
		Duration: 60,
		Rating:   5,
		Notes:    "测试笔记",
		Details: []WorkoutDetailInput{
			{
				ExerciseName: "哑铃卧推",
				Weight:       30,
				Reps:         12,
				RestTime:     60,
				SetNumber:    3,
			},
		},
	}

	// 执行测试
	result, err := workoutService.CreateSession(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "测试训练", result.Name)
	assert.Len(t, result.Details, 1)
	mockWorkoutRepo.AssertExpectations(t)
	mockExerciseRepo.AssertExpectations(t)
}

func TestWorkoutService_GetSession_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	session := &model.WorkoutSession{
		ID:     1,
		UserID: 1,
		Name:   "测试训练",
	}

	mockWorkoutRepo.On("FindSessionByID", uint(1), uint(1)).Return(session, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	result, err := workoutService.GetSession(1, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, session.ID, result.ID)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_GetSession_NotFound(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	mockWorkoutRepo.On("FindSessionByID", uint(1), uint(1)).Return(nil, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	result, err := workoutService.GetSession(1, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrWorkoutSessionNotFound, err)
	assert.Nil(t, result)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_CreateTemplate_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	details := []TemplateDetailInput{
		{
			ExerciseID:   1,
			ExerciseName: "哑铃卧推",
			Weight:       30,
			SetNumber:    3,
			TargetReps:   12,
			RestTime:     60,
		},
	}

	mockWorkoutRepo.On("CreateTemplate", mock.Anything).Return(nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	input := &CreateTemplateInput{
		Name:        "测试模板",
		Description: "测试模板描述",
		Details:     details,
	}

	// 执行测试
	result, err := workoutService.CreateTemplate(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "测试模板", result.Name)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_DeleteTemplate_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	mockWorkoutRepo.On("DeleteTemplate", uint(1), uint(1)).Return(nil)
	mockCache.On("Delete", "recommendations:1").Return(nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	err := workoutService.DeleteTemplate(1, 1)

	// 验证结果
	assert.NoError(t, err)
	mockWorkoutRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestWorkoutService_GetAllSessions_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 模拟会话列表
	mockSessions := []model.WorkoutSession{
		{
			ID:     1,
			UserID: 1,
			Name:   "训练1",
		},
		{
			ID:     2,
			UserID: 1,
			Name:   "训练2",
		},
	}

	// 设置Mock期望
	mockWorkoutRepo.On("FindAllSessions", uint(1), mock.Anything, mock.Anything).Return(mockSessions, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	sessions, err := workoutService.GetAllSessions(1, time.Time{}, time.Time{})

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, sessions)
	assert.Len(t, sessions, 2)
	assert.Equal(t, "训练1", sessions[0].Name)
	assert.Equal(t, "训练2", sessions[1].Name)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_UpdateSession_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 模拟现有会话
	existingSession := &model.WorkoutSession{
		ID:     1,
		UserID: 1,
		Name:   "旧训练名称",
		Details: []model.WorkoutDetail{
			{
				SessionID:    1,
				ExerciseID:   1,
				ExerciseName: "旧动作",
				Weight:       20,
				Reps:         10,
				RestTime:     60,
				SetNumber:    3,
			},
		},
	}

	// 模拟更新后的会话
	updatedSession := &model.WorkoutSession{
		ID:     1,
		UserID: 1,
		Name:   "新训练名称",
		Details: []model.WorkoutDetail{
			{
				SessionID:    1,
				ExerciseID:   2,
				ExerciseName: "新动作",
				Weight:       30,
				Reps:         12,
				RestTime:     90,
				SetNumber:    4,
			},
		},
	}

	// 设置Mock期望
	mockWorkoutRepo.On("FindSessionByID", uint(1), uint(1)).Return(existingSession, nil)
	mockWorkoutRepo.On("DeleteWorkoutDetails", uint(1)).Return(nil)
	mockWorkoutRepo.On("UpdateSession", mock.Anything).Return(nil)
	mockWorkoutRepo.On("FindSessionByID", uint(1), uint(1)).Return(updatedSession, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 测试输入
	input := &UpdateSessionInput{
		Name:     "新训练名称",
		Date:     time.Now(),
		Duration: 90,
		Rating:   4,
		Notes:    "更新后的笔记",
		Details: []WorkoutDetailInput{
			{
				ExerciseID:   2,
				ExerciseName: "新动作",
				Weight:       30,
				Reps:         12,
				RestTime:     90,
				SetNumber:    4,
				Status:       "normal",
			},
		},
	}

	// 执行测试
	result, err := workoutService.UpdateSession(1, input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "新训练名称", result.Name)
	assert.Len(t, result.Details, 1)
	assert.Equal(t, "新动作", result.Details[0].ExerciseName)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_UpdateSession_NotFound(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 设置Mock期望，模拟会话不存在
	mockWorkoutRepo.On("FindSessionByID", uint(1), uint(1)).Return(nil, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 测试输入
	input := &UpdateSessionInput{
		Name:     "新训练名称",
		Date:     time.Now(),
		Duration: 90,
		Rating:   4,
		Notes:    "更新后的笔记",
		Details:  []WorkoutDetailInput{},
	}

	// 执行测试
	result, err := workoutService.UpdateSession(1, input, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrWorkoutSessionNotFound, err)
	assert.Nil(t, result)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_DeleteSession_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 设置Mock期望
	mockWorkoutRepo.On("DeleteSession", uint(1), uint(1)).Return(nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	err := workoutService.DeleteSession(1, 1)

	// 验证结果
	assert.NoError(t, err)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_DeleteSession_NotFound(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 设置Mock期望，模拟会话不存在
	mockWorkoutRepo.On("DeleteSession", uint(1), uint(1)).Return(gorm.ErrRecordNotFound)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	err := workoutService.DeleteSession(1, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrWorkoutSessionNotFound, err)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_GetTemplate_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 模拟训练模板
	mockTemplate := &model.WorkoutTemplate{
		ID:          1,
		UserID:      1,
		Name:        "测试模板",
		Description: "测试模板描述",
		Details:     "{\"exercises\":[]}",
	}

	// 设置Mock期望
	mockWorkoutRepo.On("FindTemplateByID", uint(1), uint(1)).Return(mockTemplate, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	result, err := workoutService.GetTemplate(1, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "测试模板", result.Name)
	assert.Equal(t, "测试模板描述", result.Description)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_GetTemplate_NotFound(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 设置Mock期望，模拟模板不存在
	mockWorkoutRepo.On("FindTemplateByID", uint(1), uint(1)).Return(nil, gorm.ErrRecordNotFound)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	result, err := workoutService.GetTemplate(1, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrWorkoutTemplateNotFound, err)
	assert.Nil(t, result)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_GetAllTemplates_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 模拟模板列表
	mockTemplates := []model.WorkoutTemplate{
		{
			ID:          1,
			UserID:      1,
			Name:        "模板1",
			Description: "模板1描述",
			Details:     "{\"exercises\":[]}",
		},
		{
			ID:          2,
			UserID:      1,
			Name:        "模板2",
			Description: "模板2描述",
			Details:     "{\"exercises\":[]}",
		},
	}

	// 设置Mock期望
	mockWorkoutRepo.On("FindAllTemplates", uint(1)).Return(mockTemplates, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	result, err := workoutService.GetAllTemplates(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result, 2)
	assert.Equal(t, "模板1", result[0].Name)
	assert.Equal(t, "模板2", result[1].Name)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_UpdateTemplate(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 模拟现有模板
	existingTemplate := &model.WorkoutTemplate{
		ID:          1,
		UserID:      1,
		Name:        "旧模板名称",
		Description: "旧模板描述",
		Details:     "{\"exercises\":[]}",
	}

	// 模拟更新后的模板
	updatedTemplate := &model.WorkoutTemplate{
		ID:          1,
		UserID:      1,
		Name:        "新模板名称",
		Description: "新模板描述",
		Details:     "{\"exercises\":[{\"name\":\"新动作\",\"sets\":3,\"reps\":12}]}",
	}

	// 设置Mock期望
	mockWorkoutRepo.On("FindTemplateByID", uint(1), uint(1)).Return(existingTemplate, nil)
	mockWorkoutRepo.On("UpdateTemplate", mock.Anything).Return(nil)
	mockWorkoutRepo.On("FindTemplateByID", uint(1), uint(1)).Return(updatedTemplate, nil)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 测试输入
	input := &UpdateTemplateInput{
		Name:        "新模板名称",
		Description: "新模板描述",
		Details: []TemplateDetailInput{
			{
				ExerciseName: "新动作",
				SetNumber:    3,
				TargetReps:   12,
				RestTime:     60,
			},
		},
	}

	// 执行测试
	result, err := workoutService.UpdateTemplate(1, input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "新模板名称", result.Name)
	assert.Equal(t, "新模板描述", result.Description)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestWorkoutService_UpdateTemplate_NotFound(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepository{}
	mockExerciseRepo := &MockExerciseRepository{}
	mockCache := &MockRedisCache{}

	// 设置Mock期望，模拟模板不存在
	mockWorkoutRepo.On("FindTemplateByID", uint(1), uint(1)).Return(nil, gorm.ErrRecordNotFound)

	workoutService := NewWorkoutService(mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 测试输入
	input := &UpdateTemplateInput{
		Name:        "新模板名称",
		Description: "新模板描述",
		Details:     []TemplateDetailInput{},
	}

	// 执行测试
	result, err := workoutService.UpdateTemplate(1, input, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrWorkoutTemplateNotFound, err)
	assert.Nil(t, result)
	mockWorkoutRepo.AssertExpectations(t)
}
