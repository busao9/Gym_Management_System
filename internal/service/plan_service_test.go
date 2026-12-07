// service 包包含计划服务的测试代码
// 负责测试主要计划和具体计划的创建、更新、删除和查询等功能
package service

import (
	"testing"
	"time"

	"github.com/gym-management-system/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockPlanRepository 模拟PlanRepository
type MockPlanRepository struct {
	mock.Mock
}

func (m *MockPlanRepository) CreateMainPlan(plan *model.MainPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepository) GetMainPlanByUserID(userID uint) (*model.MainPlan, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MainPlan), args.Error(1)
}

func (m *MockPlanRepository) UpdateMainPlan(plan *model.MainPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepository) DeleteMainPlan(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockPlanRepository) DeleteMainPlanWithUnscoped(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockPlanRepository) CreateSpecificPlan(plan *model.SpecificPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepository) GetSpecificPlanByUserID(userID uint) (*model.SpecificPlan, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.SpecificPlan), args.Error(1)
}

func (m *MockPlanRepository) UpdateSpecificPlan(plan *model.SpecificPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepository) DeleteSpecificPlan(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockPlanRepository) DeleteSpecificPlanWithUnscoped(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

func TestPlanService_CreateMainPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockRepo.On("DeleteMainPlanWithUnscoped", uint(1)).Return(nil)
	mockRepo.On("CreateMainPlan", mock.Anything).Return(nil)

	planService := NewPlanService(mockRepo, nil, nil)

	endDate := time.Now().AddDate(0, 3, 0).Format("2006-01-02")

	input := &MainPlanInput{
		Type:               "muscle_gain",
		Name:               "增肌计划",
		EndDate:            endDate,
		TargetWeightChange: 5.0,
		CurrentWeight:      70.0,
		InitialWeight:      70.0,
	}

	// 执行测试
	plan, err := planService.CreateMainPlan(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.Equal(t, "增肌计划", plan.Name)
	assert.Equal(t, model.PlanTypeMuscleGain, plan.Type)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_CreateMainPlan_InvalidPlanType(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}

	planService := NewPlanService(mockRepo, nil)

	endDate := time.Now().AddDate(0, 3, 0).Format("2006-01-02")

	input := &MainPlanInput{
		Type:               "invalid_type",
		Name:               "无效计划",
		EndDate:            endDate,
		TargetWeightChange: 5.0,
		CurrentWeight:      70.0,
		InitialWeight:      70.0,
	}

	// 执行测试
	plan, err := planService.CreateMainPlan(input, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidPlanType, err)
	assert.Nil(t, plan)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_CreateMainPlan_InvalidDateRange(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}

	planService := NewPlanService(mockRepo, nil)

	endDate := time.Now().AddDate(0, -1, 0).Format("2006-01-02")

	input := &MainPlanInput{
		Type:               "muscle_gain",
		Name:               "无效日期计划",
		EndDate:            endDate,
		TargetWeightChange: 5.0,
		CurrentWeight:      70.0,
		InitialWeight:      70.0,
	}

	// 执行测试
	plan, err := planService.CreateMainPlan(input, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidDateRange, err)
	assert.Nil(t, plan)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_GetMainPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockPlan := &model.MainPlan{
		ID:      1,
		UserID:  1,
		Name:    "增肌计划",
		Type:    model.PlanTypeMuscleGain,
		EndDate: time.Now().AddDate(0, 3, 0),
	}
	mockRepo.On("GetMainPlanByUserID", uint(1)).Return(mockPlan, nil)

	planService := NewPlanService(mockRepo, nil)

	// 执行测试
	plan, err := planService.GetMainPlan(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.Equal(t, "增肌计划", plan.Name)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_GetMainPlan_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockRepo.On("GetMainPlanByUserID", uint(1)).Return(nil, gorm.ErrRecordNotFound)

	planService := NewPlanService(mockRepo, nil)

	// 执行测试
	plan, err := planService.GetMainPlan(1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrPlanNotFound, err)
	assert.Nil(t, plan)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_UpdateMainPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockPlan := &model.MainPlan{
		ID:      1,
		UserID:  1,
		Name:    "增肌计划",
		Type:    model.PlanTypeMuscleGain,
		EndDate: time.Now().AddDate(0, 3, 0),
	}
	mockRepo.On("GetMainPlanByUserID", uint(1)).Return(mockPlan, nil)
	mockRepo.On("UpdateMainPlan", mock.Anything).Return(nil)

	planService := NewPlanService(mockRepo, nil)

	endDate := time.Now().AddDate(0, 6, 0).Format("2006-01-02")

	input := &MainPlanInput{
		Type:               "muscle_gain",
		Name:               "更新后的增肌计划",
		EndDate:            endDate,
		TargetWeightChange: 8.0,
		CurrentWeight:      70.0,
		InitialWeight:      70.0,
	}

	// 执行测试
	plan, err := planService.UpdateMainPlan(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.Equal(t, "更新后的增肌计划", plan.Name)
	assert.Equal(t, 8.0, plan.TargetWeightChange)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_UpdateMainPlan_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockRepo.On("GetMainPlanByUserID", uint(1)).Return(nil, gorm.ErrRecordNotFound)

	planService := NewPlanService(mockRepo, nil)

	input := &MainPlanInput{
		Type:               "muscle_gain",
		Name:               "测试计划",
		EndDate:            time.Now().AddDate(0, 3, 0).Format("2006-01-02"),
		TargetWeightChange: 5.0,
		CurrentWeight:      70.0,
		InitialWeight:      70.0,
	}

	// 执行测试
	plan, err := planService.UpdateMainPlan(input, 1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrPlanNotFound, err)
	assert.Nil(t, plan)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_DeleteMainPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockRepo.On("DeleteMainPlan", uint(1)).Return(nil)

	planService := NewPlanService(mockRepo, nil)

	// 执行测试
	err := planService.DeleteMainPlan(1)

	// 验证结果
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_CreateSpecificPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockRepo.On("DeleteSpecificPlanWithUnscoped", uint(1)).Return(nil)
	mockRepo.On("CreateSpecificPlan", mock.Anything).Return(nil)

	planService := NewPlanService(mockRepo, nil)

	input := &SpecificPlanInput{
		Name:           "每周训练计划",
		Description:    "详细的每周训练计划",
		WorkoutDays:    5,
		RestDays:       2,
		CycleDayData:   "[{\"muscle_group\": \"chest\"}, {\"muscle_group\": \"back\"}, {\"muscle_group\": \"legs\"}, {\"muscle_group\": \"shoulders\"}, {\"muscle_group\": \"arms\"}]",
		CycleStartDate: time.Now().Format("2006-01-02"),
	}

	// 执行测试
	plan, err := planService.CreateSpecificPlan(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.Equal(t, "每周训练计划", plan.Name)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_GetSpecificPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockPlan := &model.SpecificPlan{
		ID:             1,
		UserID:         1,
		Name:           "每周训练计划",
		WorkoutDays:    5,
		RestDays:       2,
		CycleStartDate: time.Now(),
	}
	mockRepo.On("GetSpecificPlanByUserID", uint(1)).Return(mockPlan, nil)

	planService := NewPlanService(mockRepo, nil)

	// 执行测试
	plan, err := planService.GetSpecificPlan(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.Equal(t, "每周训练计划", plan.Name)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_GetSpecificPlan_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockRepo.On("GetSpecificPlanByUserID", uint(1)).Return(nil, gorm.ErrRecordNotFound)

	planService := NewPlanService(mockRepo, nil)

	// 执行测试
	plan, err := planService.GetSpecificPlan(1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrPlanNotFound, err)
	assert.Nil(t, plan)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_UpdateSpecificPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockPlan := &model.SpecificPlan{
		ID:             1,
		UserID:         1,
		Name:           "每周训练计划",
		WorkoutDays:    5,
		RestDays:       2,
		CycleStartDate: time.Now(),
	}
	mockRepo.On("GetSpecificPlanByUserID", uint(1)).Return(mockPlan, nil)
	mockRepo.On("UpdateSpecificPlan", mock.Anything).Return(nil)

	planService := NewPlanService(mockRepo, nil)

	input := &SpecificPlanInput{
		Name:           "更新后的每周训练计划",
		Description:    "更新后的详细每周训练计划",
		WorkoutDays:    4,
		RestDays:       3,
		CycleDayData:   "[{\"muscle_group\": \"chest\"}, {\"muscle_group\": \"back\"}, {\"muscle_group\": \"legs\"}, {\"muscle_group\": \"full_body\"}]",
		CycleStartDate: time.Now().Format("2006-01-02"),
	}

	// 执行测试
	plan, err := planService.UpdateSpecificPlan(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, plan)
	assert.Equal(t, "更新后的每周训练计划", plan.Name)
	assert.Equal(t, 4, plan.WorkoutDays)
	mockRepo.AssertExpectations(t)
}

func TestPlanService_DeleteSpecificPlan_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockPlanRepository{}
	mockRepo.On("DeleteSpecificPlan", uint(1)).Return(nil)

	planService := NewPlanService(mockRepo, nil)

	// 执行测试
	err := planService.DeleteSpecificPlan(1)

	// 验证结果
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
