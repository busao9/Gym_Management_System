// service 包包含推荐服务的测试代码
// 负责测试智能训练推荐、初始模板创建等功能
package service

import (
	"testing"
	"time"

	"github.com/gym-management-system/internal/model"
	"github.com/gym-management-system/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockPlanRepositoryForRecommendation 模拟PlanRepository
type MockPlanRepositoryForRecommendation struct {
	mock.Mock
}

func (m *MockPlanRepositoryForRecommendation) CreateMainPlan(plan *model.MainPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepositoryForRecommendation) GetMainPlanByUserID(userID uint) (*model.MainPlan, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MainPlan), args.Error(1)
}

func (m *MockPlanRepositoryForRecommendation) UpdateMainPlan(plan *model.MainPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepositoryForRecommendation) DeleteMainPlan(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockPlanRepositoryForRecommendation) DeleteMainPlanWithUnscoped(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockPlanRepositoryForRecommendation) CreateSpecificPlan(plan *model.SpecificPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepositoryForRecommendation) GetSpecificPlanByUserID(userID uint) (*model.SpecificPlan, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.SpecificPlan), args.Error(1)
}

func (m *MockPlanRepositoryForRecommendation) UpdateSpecificPlan(plan *model.SpecificPlan) error {
	args := m.Called(plan)
	return args.Error(0)
}

func (m *MockPlanRepositoryForRecommendation) DeleteSpecificPlan(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockPlanRepositoryForRecommendation) DeleteSpecificPlanWithUnscoped(userID uint) error {
	args := m.Called(userID)
	return args.Error(0)
}

// MockWorkoutRepositoryForRecommendation 模拟WorkoutRepository
type MockWorkoutRepositoryForRecommendation struct {
	mock.Mock
}

func (m *MockWorkoutRepositoryForRecommendation) CreateSession(session *model.WorkoutSession) error {
	args := m.Called(session)
	return args.Error(0)
}

func (m *MockWorkoutRepositoryForRecommendation) FindSessionByID(id uint, userID uint) (*model.WorkoutSession, error) {
	args := m.Called(id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.WorkoutSession), args.Error(1)
}

func (m *MockWorkoutRepositoryForRecommendation) FindAllSessions(userID uint, startDate time.Time, endDate time.Time) ([]model.WorkoutSession, error) {
	args := m.Called(userID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.WorkoutSession), args.Error(1)
}

func (m *MockWorkoutRepositoryForRecommendation) UpdateSession(session *model.WorkoutSession) error {
	args := m.Called(session)
	return args.Error(0)
}

func (m *MockWorkoutRepositoryForRecommendation) DeleteSession(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func (m *MockWorkoutRepositoryForRecommendation) DeleteWorkoutDetails(sessionID uint) error {
	args := m.Called(sessionID)
	return args.Error(0)
}

func (m *MockWorkoutRepositoryForRecommendation) CreateTemplate(template *model.WorkoutTemplate) error {
	args := m.Called(template)
	return args.Error(0)
}

func (m *MockWorkoutRepositoryForRecommendation) FindTemplateByID(id uint, userID uint) (*model.WorkoutTemplate, error) {
	args := m.Called(id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.WorkoutTemplate), args.Error(1)
}

func (m *MockWorkoutRepositoryForRecommendation) FindAllTemplates(userID uint) ([]model.WorkoutTemplate, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.WorkoutTemplate), args.Error(1)
}

func (m *MockWorkoutRepositoryForRecommendation) UpdateTemplate(template *model.WorkoutTemplate) error {
	args := m.Called(template)
	return args.Error(0)
}

func (m *MockWorkoutRepositoryForRecommendation) DeleteTemplate(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func (m *MockWorkoutRepositoryForRecommendation) GetDB() *gorm.DB {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*gorm.DB)
}

// MockExerciseRepositoryForRecommendation 模拟ExerciseRepository
type MockExerciseRepositoryForRecommendation struct {
	mock.Mock
}

func (m *MockExerciseRepositoryForRecommendation) Create(exercise *model.Exercise) error {
	args := m.Called(exercise)
	return args.Error(0)
}

func (m *MockExerciseRepositoryForRecommendation) FindByID(id uint) (*model.Exercise, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForRecommendation) FindByName(name string) (*model.Exercise, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForRecommendation) FindAll(category, difficulty string, userID uint) ([]model.Exercise, error) {
	args := m.Called(category, difficulty, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForRecommendation) FindCustomExercises(userID uint) ([]model.Exercise, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Exercise), args.Error(1)
}

func (m *MockExerciseRepositoryForRecommendation) Update(exercise *model.Exercise) error {
	args := m.Called(exercise)
	return args.Error(0)
}

func (m *MockExerciseRepositoryForRecommendation) Delete(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

// MockRedisCacheForRecommendation 模拟RedisCache
type MockRedisCacheForRecommendation struct {
	mock.Mock
}

func (m *MockRedisCacheForRecommendation) Get(key string, dest interface{}) error {
	args := m.Called(key, dest)
	return args.Error(0)
}

func (m *MockRedisCacheForRecommendation) Set(key string, value interface{}, expiration time.Duration) error {
	args := m.Called(key, value, expiration)
	return args.Error(0)
}

func (m *MockRedisCacheForRecommendation) Delete(key string) error {
	args := m.Called(key)
	return args.Error(0)
}

func (m *MockRedisCacheForRecommendation) Exists(key string) (bool, error) {
	args := m.Called(key)
	return args.Bool(0), args.Error(1)
}

// NewRecommendationServiceForTest 为测试创建RecommendationService实例
func NewRecommendationServiceForTest(
	planRepo repository.PlanRepository,
	workoutRepo WorkoutRepository,
	exerciseRepo ExerciseRepository,
	cache RedisCache,
) *recommendationService {
	return &recommendationService{
		planRepo:     planRepo,
		workoutRepo:  workoutRepo,
		exerciseRepo: exerciseRepo,
		cache:        cache,
	}
}

func TestRecommendationService_GetRecommendations_Success(t *testing.T) {
	// 准备测试数据
	mockPlanRepo := &MockPlanRepositoryForRecommendation{}
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}
	mockCache := &MockRedisCacheForRecommendation{}

	// 模拟主要计划
	mockMainPlan := &model.MainPlan{
		ID:     1,
		UserID: 1,
		Type:   model.PlanTypeMuscleGain,
	}

	// 模拟具体计划
	mockSpecificPlan := &model.SpecificPlan{
		ID:             1,
		UserID:         1,
		WorkoutDays:    5,
		RestDays:       2,
		CycleStartDate: time.Now().AddDate(0, 0, -1),
		CycleDayData:   "[{\"muscle_group\": \"chest\"}, {\"muscle_group\": \"back\"}, {\"muscle_group\": \"legs\"}, {\"muscle_group\": \"shoulders\"}, {\"muscle_group\": \"arms\"}]",
	}

	// 模拟训练模板
	mockTemplates := []model.WorkoutTemplate{
		{
			ID:     1,
			UserID: 1,
			Name:   "胸肌与三头肌增肌训练",
		},
		{
			ID:     2,
			UserID: 1,
			Name:   "背部与二头肌增肌训练",
		},
	}

	// 模拟动作
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
		},
		{
			ID:          2,
			Name:        "哑铃卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
		},
	}

	// 设置Mock期望
	mockCache.On("Get", "recommendations:1", mock.Anything).Return(gorm.ErrRecordNotFound)
	mockCache.On("Get", "exercises:all", mock.Anything).Return(gorm.ErrRecordNotFound)
	mockPlanRepo.On("GetMainPlanByUserID", uint(1)).Return(mockMainPlan, nil)
	mockPlanRepo.On("GetSpecificPlanByUserID", uint(1)).Return(mockSpecificPlan, nil)
	mockWorkoutRepo.On("FindAllTemplates", uint(1)).Return(mockTemplates, nil)
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(mockExercises, nil)
	mockCache.On("Set", "recommendations:1", mock.Anything, 6*time.Hour).Return(nil)
	mockCache.On("Set", "exercises:all", mock.Anything, 24*time.Hour).Return(nil)

	recommendationService := NewRecommendationServiceForTest(mockPlanRepo, mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	recommendations, err := recommendationService.GetRecommendations(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, recommendations)
	assert.GreaterOrEqual(t, len(recommendations), 1)
	mockPlanRepo.AssertExpectations(t)
	mockWorkoutRepo.AssertExpectations(t)
	mockExerciseRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestRecommendationService_CreateInitialTemplates_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}
	mockCache := &MockRedisCacheForRecommendation{}

	// 模拟动作
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
		},
		{
			ID:          2,
			Name:        "深蹲",
			Category:    "legs",
			MuscleGroup: "legs",
			Difficulty:  "intermediate",
		},
		{
			ID:          3,
			Name:        "引体向上",
			Category:    "back",
			MuscleGroup: "back",
			Difficulty:  "intermediate",
		},
	}

	// 设置Mock期望
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(mockExercises, nil)
	mockWorkoutRepo.On("CreateTemplate", mock.Anything).Return(nil)
	mockCache.On("Delete", "recommendations:1").Return(nil)

	recommendationService := NewRecommendationServiceForTest(nil, mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	err := recommendationService.CreateInitialTemplates(1, model.PlanTypeMuscleGain)

	// 验证结果
	assert.NoError(t, err)
	mockExerciseRepo.AssertExpectations(t)
	mockWorkoutRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestRecommendationService_GetRecommendations_NoTemplates(t *testing.T) {
	// 准备测试数据
	mockPlanRepo := &MockPlanRepositoryForRecommendation{}
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}
	mockCache := &MockRedisCacheForRecommendation{}

	// 模拟主要计划
	mockMainPlan := &model.MainPlan{
		ID:     1,
		UserID: 1,
		Type:   model.PlanTypeMuscleGain,
	}

	// 模拟具体计划
	mockSpecificPlan := &model.SpecificPlan{
		ID:             1,
		UserID:         1,
		WorkoutDays:    5,
		RestDays:       2,
		CycleStartDate: time.Now().AddDate(0, 0, -1),
		CycleDayData:   "[{\"muscle_group\": \"chest\"}, {\"muscle_group\": \"back\"}, {\"muscle_group\": \"legs\"}, {\"muscle_group\": \"shoulders\"}, {\"muscle_group\": \"arms\"}]",
	}

	// 模拟动作
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
		},
	}

	// 设置Mock期望
	mockCache.On("Get", "recommendations:1", mock.Anything).Return(gorm.ErrRecordNotFound)
	mockCache.On("Get", "exercises:all", mock.Anything).Return(gorm.ErrRecordNotFound)
	mockPlanRepo.On("GetMainPlanByUserID", uint(1)).Return(mockMainPlan, nil)
	mockPlanRepo.On("GetSpecificPlanByUserID", uint(1)).Return(mockSpecificPlan, nil)
	mockWorkoutRepo.On("FindAllTemplates", uint(1)).Return([]model.WorkoutTemplate{}, nil)
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(mockExercises, nil)
	mockWorkoutRepo.On("CreateTemplate", mock.Anything).Return(nil)
	mockCache.On("Set", "recommendations:1", mock.Anything, 6*time.Hour).Return(nil)
	mockCache.On("Set", "exercises:all", mock.Anything, 24*time.Hour).Return(nil)
	mockCache.On("Delete", "recommendations:1").Return(nil)

	recommendationService := NewRecommendationServiceForTest(mockPlanRepo, mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	recommendations, err := recommendationService.GetRecommendations(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, recommendations)
	mockPlanRepo.AssertExpectations(t)
	mockWorkoutRepo.AssertExpectations(t)
	mockExerciseRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}

func TestRecommendationService_GetRecommendations_FromCache(t *testing.T) {
	// 准备测试数据
	mockCache := &MockRedisCacheForRecommendation{}

	// 设置Mock期望，模拟缓存命中并填充推荐结果
	mockCache.On("Get", "recommendations:1", mock.MatchedBy(func(dest interface{}) bool {
		if recs, ok := dest.(*[]Recommendation); ok {
			*recs = []Recommendation{{
				Type:        "template",
				Title:       "测试推荐",
				Description: "从缓存获取的推荐",
				Reason:      "缓存命中",
			}}
			return true
		}
		return false
	})).Return(nil)

	recommendationService := NewRecommendationServiceForTest(nil, nil, nil, mockCache)

	// 执行测试
	recommendations, err := recommendationService.GetRecommendations(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, recommendations)
	mockCache.AssertExpectations(t)
}

func TestRecommendationService_FindByMuscleGroup_Success(t *testing.T) {
	// 准备测试数据
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}

	// 模拟动作
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
		},
		{
			ID:          2,
			Name:        "哑铃卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
		},
		{
			ID:          3,
			Name:        "深蹲",
			Category:    "legs",
			MuscleGroup: "legs",
			Difficulty:  "intermediate",
		},
	}

	// 设置Mock期望
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(mockExercises, nil)

	recommendationService := NewRecommendationServiceForTest(nil, nil, mockExerciseRepo, nil)

	// 执行测试
	exercises, err := recommendationService.FindByMuscleGroup("chest")

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercises)
	assert.Len(t, exercises, 2)
	assert.Equal(t, "卧推", exercises[0].Name)
	assert.Equal(t, "哑铃卧推", exercises[1].Name)
	assert.Equal(t, "chest", exercises[0].MuscleGroup)
	assert.Equal(t, "chest", exercises[1].MuscleGroup)
	mockExerciseRepo.AssertExpectations(t)
}

func TestRecommendationService_FindByMuscleGroup_EmptyResult(t *testing.T) {
	// 准备测试数据
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}

	// 模拟动作列表
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "深蹲",
			Category:    "legs",
			MuscleGroup: "legs",
			Difficulty:  "intermediate",
		},
	}

	// 设置Mock期望
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(mockExercises, nil)

	recommendationService := NewRecommendationServiceForTest(nil, nil, mockExerciseRepo, nil)

	// 执行测试，查找不存在的肌肉群
	exercises, err := recommendationService.FindByMuscleGroup("chest")

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, exercises)
	assert.Len(t, exercises, 0)
	mockExerciseRepo.AssertExpectations(t)
}

func TestRecommendationService_FindByMuscleGroup_Error(t *testing.T) {
	// 准备测试数据
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}

	// 设置Mock期望，模拟错误
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(nil, gorm.ErrRecordNotFound)

	recommendationService := NewRecommendationServiceForTest(nil, nil, mockExerciseRepo, nil)

	// 执行测试
	exercises, err := recommendationService.FindByMuscleGroup("chest")

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, exercises)
	mockExerciseRepo.AssertExpectations(t)
}

func TestRecommendationService_CalculateRecommendedWeight_Success(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}

	// 模拟主要计划
	mockMainPlan := &model.MainPlan{
		Type: model.PlanTypeMuscleGain,
	}

	// 设置Mock期望，模拟GetDB方法返回nil，这样会使用默认重量
	mockWorkoutRepo.On("GetDB").Return(nil)

	recommendationService := NewRecommendationServiceForTest(nil, mockWorkoutRepo, nil, nil)

	// 执行测试
	recommendedWeight := recommendationService.calculateRecommendedWeight(1, 1, mockMainPlan)

	// 验证结果，应该返回默认重量20.0
	assert.Equal(t, 20.0, recommendedWeight)
	mockWorkoutRepo.AssertExpectations(t)
}

func TestRecommendationService_CalculateRecommendedWeight_WithDifferentPlanTypes(t *testing.T) {
	// 准备测试数据
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}

	// 设置Mock期望，模拟GetDB方法返回nil，这样会使用默认重量
	mockWorkoutRepo.On("GetDB").Return(nil)

	recommendationService := NewRecommendationServiceForTest(nil, mockWorkoutRepo, nil, nil)

	// 测试增肌计划
	muscleGainPlan := &model.MainPlan{
		Type: model.PlanTypeMuscleGain,
	}
	muscleGainWeight := recommendationService.calculateRecommendedWeight(1, 1, muscleGainPlan)
	assert.Equal(t, 20.0, muscleGainWeight)

	// 测试力量计划
	strengthPlan := &model.MainPlan{
		Type: model.PlanTypeStrength,
	}
	strengthWeight := recommendationService.calculateRecommendedWeight(1, 1, strengthPlan)
	assert.Equal(t, 20.0, strengthWeight)

	// 测试减脂计划
	fatLossPlan := &model.MainPlan{
		Type: model.PlanTypeFatLoss,
	}
	fatLossWeight := recommendationService.calculateRecommendedWeight(1, 1, fatLossPlan)
	assert.Equal(t, 20.0, fatLossWeight)

	// 测试健康计划
	healthPlan := &model.MainPlan{
		Type: model.PlanTypeHealth,
	}
	healthWeight := recommendationService.calculateRecommendedWeight(1, 1, healthPlan)
	assert.Equal(t, 20.0, healthWeight)

	mockWorkoutRepo.AssertExpectations(t)
}

func TestRecommendationService_GetRecommendations_WithDifferentPlanTypes(t *testing.T) {
	// 准备测试数据
	mockPlanRepo := &MockPlanRepositoryForRecommendation{}
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}
	mockCache := &MockRedisCacheForRecommendation{}

	// 模拟模板
	mockTemplates := []model.WorkoutTemplate{
		{
			ID:          1,
			UserID:      1,
			Name:        "胸肌与三头肌增肌训练",
			Description: "增肌训练模板",
			Details:     "{\"exercises\":[]}",
		},
		{
			ID:          2,
			UserID:      1,
			Name:        "全身减脂训练",
			Description: "减脂训练模板",
			Details:     "{\"exercises\":[]}",
		},
	}

	// 模拟动作
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "卧推",
			Category:    "chest",
			MuscleGroup: "chest",
			Difficulty:  "intermediate",
		},
		{
			ID:          2,
			Name:        "深蹲",
			Category:    "legs",
			MuscleGroup: "legs",
			Difficulty:  "intermediate",
		},
	}

	// 测试不同计划类型
	planTypes := []model.PlanType{
		model.PlanTypeMuscleGain,
		model.PlanTypeFatLoss,
		model.PlanTypeStrength,
		model.PlanTypeHealth,
	}

	for _, planType := range planTypes {
		// 模拟主要计划
		mockMainPlan := &model.MainPlan{
			ID:     1,
			UserID: 1,
			Type:   planType,
		}

		// 模拟具体计划
		mockSpecificPlan := &model.SpecificPlan{
			ID:             1,
			UserID:         1,
			WorkoutDays:    5,
			RestDays:       2,
			CycleStartDate: time.Now().AddDate(0, 0, -1),
			CycleDayData:   "[{\"muscle_group\": \"chest\"}, {\"muscle_group\": \"back\"}, {\"muscle_group\": \"legs\"}, {\"muscle_group\": \"shoulders\"}, {\"muscle_group\": \"arms\"}]",
		}

		// 设置Mock期望
		mockCache.On("Get", "recommendations:1", mock.Anything).Return(gorm.ErrRecordNotFound)
		mockCache.On("Get", "exercises:all", mock.Anything).Return(gorm.ErrRecordNotFound)
		mockPlanRepo.On("GetMainPlanByUserID", uint(1)).Return(mockMainPlan, nil)
		mockPlanRepo.On("GetSpecificPlanByUserID", uint(1)).Return(mockSpecificPlan, nil)
		mockWorkoutRepo.On("FindAllTemplates", uint(1)).Return(mockTemplates, nil)
		mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(mockExercises, nil)
		mockCache.On("Set", "recommendations:1", mock.Anything, 6*time.Hour).Return(nil)
		mockCache.On("Set", "exercises:all", mock.Anything, 24*time.Hour).Return(nil)

		recommendationService := NewRecommendationServiceForTest(mockPlanRepo, mockWorkoutRepo, mockExerciseRepo, mockCache)

		// 执行测试
		recommendations, err := recommendationService.GetRecommendations(1)

		// 验证结果
		assert.NoError(t, err)
		assert.NotNil(t, recommendations)
		assert.GreaterOrEqual(t, len(recommendations), 1)

		// 重置mock
		mockPlanRepo.ExpectedCalls = nil
		mockWorkoutRepo.ExpectedCalls = nil
		mockExerciseRepo.ExpectedCalls = nil
		mockCache.ExpectedCalls = nil
	}
}

func TestRecommendationService_GetRecommendations_WithErrorScenarios(t *testing.T) {
	// 准备测试数据
	mockPlanRepo := &MockPlanRepositoryForRecommendation{}
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}
	mockCache := &MockRedisCacheForRecommendation{}

	// 模拟主要计划
	mockMainPlan := &model.MainPlan{
		ID:     1,
		UserID: 1,
		Type:   model.PlanTypeMuscleGain,
	}

	// 模拟具体计划
	mockSpecificPlan := &model.SpecificPlan{
		ID:             1,
		UserID:         1,
		WorkoutDays:    5,
		RestDays:       2,
		CycleStartDate: time.Now().AddDate(0, 0, -1),
		CycleDayData:   "[{\"muscle_group\": \"chest\"}]",
	}

	// 设置Mock期望，模拟错误场景
	mockCache.On("Get", "recommendations:1", mock.Anything).Return(gorm.ErrRecordNotFound)
	mockCache.On("Set", "recommendations:1", mock.Anything, mock.Anything).Return(nil) // 为缓存设置添加期望
	mockPlanRepo.On("GetMainPlanByUserID", uint(1)).Return(mockMainPlan, nil)
	mockPlanRepo.On("GetSpecificPlanByUserID", uint(1)).Return(mockSpecificPlan, nil)
	mockWorkoutRepo.On("FindAllTemplates", uint(1)).Return(nil, gorm.ErrRecordNotFound) // 模拟获取模板失败
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return([]model.Exercise{}, nil)     // 为CreateInitialTemplates添加期望
	mockWorkoutRepo.On("CreateTemplate", mock.Anything).Return(gorm.ErrRecordNotFound)  // 模拟创建模板失败

	recommendationService := NewRecommendationServiceForTest(mockPlanRepo, mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	recommendations, err := recommendationService.GetRecommendations(1)

	// 验证结果，获取模板失败时应该继续执行并返回默认推荐
	assert.NoError(t, err)
	assert.NotNil(t, recommendations)
	assert.GreaterOrEqual(t, len(recommendations), 1)
	mockPlanRepo.AssertExpectations(t)
	mockWorkoutRepo.AssertExpectations(t)
	mockExerciseRepo.AssertExpectations(t) // 验证mockExerciseRepo的所有期望
	mockCache.AssertExpectations(t)
}

func TestRecommendationService_GetRecommendations_WithInvalidCycleData(t *testing.T) {
	// 准备测试数据
	mockPlanRepo := &MockPlanRepositoryForRecommendation{}
	mockWorkoutRepo := &MockWorkoutRepositoryForRecommendation{}
	mockExerciseRepo := &MockExerciseRepositoryForRecommendation{}
	mockCache := &MockRedisCacheForRecommendation{}

	// 模拟主要计划
	mockMainPlan := &model.MainPlan{
		ID:     1,
		UserID: 1,
		Type:   model.PlanTypeMuscleGain,
	}

	// 模拟具体计划，使用无效的循环数据
	mockSpecificPlan := &model.SpecificPlan{
		ID:             1,
		UserID:         1,
		WorkoutDays:    5,
		RestDays:       2,
		CycleStartDate: time.Now().AddDate(0, 0, -1),
		CycleDayData:   "invalid json", // 无效的JSON
	}

	// 模拟模板数据
	mockTemplates := []model.WorkoutTemplate{
		{
			ID:          1,
			UserID:      1,
			Name:        "测试模板",
			Description: "测试模板描述",
			Details:     "{}",
		},
	}

	// 模拟动作数据
	mockExercises := []model.Exercise{
		{
			ID:          1,
			Name:        "测试动作",
			MuscleGroup: "chest",
			Difficulty:  "beginner",
		},
	}

	// 设置Mock期望
	mockCache.On("Get", "recommendations:1", mock.Anything).Return(gorm.ErrRecordNotFound)
	mockCache.On("Set", "recommendations:1", mock.Anything, mock.Anything).Return(nil)
	mockPlanRepo.On("GetMainPlanByUserID", uint(1)).Return(mockMainPlan, nil)
	mockPlanRepo.On("GetSpecificPlanByUserID", uint(1)).Return(mockSpecificPlan, nil)
	mockWorkoutRepo.On("FindAllTemplates", uint(1)).Return(mockTemplates, nil) // 模拟获取模板成功且有数据
	mockExerciseRepo.On("FindAll", "", "", uint(0)).Return(mockExercises, nil)

	recommendationService := NewRecommendationServiceForTest(mockPlanRepo, mockWorkoutRepo, mockExerciseRepo, mockCache)

	// 执行测试
	recommendations, err := recommendationService.GetRecommendations(1)

	// 验证结果，即使循环数据无效也应该返回推荐
	assert.NoError(t, err)
	assert.NotNil(t, recommendations)
	mockPlanRepo.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}
