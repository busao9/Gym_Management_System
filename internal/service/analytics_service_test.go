// service 包包含分析服务的测试代码
// 负责测试身体指标记录、力量进度分析、训练频率统计等功能
package service

import (
	"testing"
	"time"

	"github.com/gym-management-system/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAnalyticsRepository 模拟AnalyticsRepository
type MockAnalyticsRepository struct {
	mock.Mock
}

func (m *MockAnalyticsRepository) CreateBodyMetric(metric *model.BodyMetric) error {
	args := m.Called(metric)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) GetBodyMetricByID(id uint, userID uint) (*model.BodyMetric, error) {
	args := m.Called(id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.BodyMetric), args.Error(1)
}

func (m *MockAnalyticsRepository) UpdateBodyMetric(metric *model.BodyMetric) error {
	args := m.Called(metric)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) DeleteBodyMetric(id uint, userID uint) error {
	args := m.Called(id, userID)
	return args.Error(0)
}

func (m *MockAnalyticsRepository) GetBodyMetrics(userID uint, startDate, endDate time.Time) ([]model.BodyMetric, error) {
	args := m.Called(userID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.BodyMetric), args.Error(1)
}

func (m *MockAnalyticsRepository) GetStrengthProgress(userID uint, exerciseID uint, startDate, endDate time.Time) ([]struct {
	Date        time.Time `json:"date"`
	Exercise    string    `json:"exercise"`
	MaxWeight   float64   `json:"max_weight"`
	AvgWeight   float64   `json:"avg_weight"`
	TotalVolume float64   `json:"total_volume"`
}, error) {
	args := m.Called(userID, exerciseID, startDate, endDate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]struct {
		Date        time.Time `json:"date"`
		Exercise    string    `json:"exercise"`
		MaxWeight   float64   `json:"max_weight"`
		AvgWeight   float64   `json:"avg_weight"`
		TotalVolume float64   `json:"total_volume"`
	}), args.Error(1)
}

func (m *MockAnalyticsRepository) GetTrainingFrequency(userID uint, startDate, endDate time.Time) (struct {
	ByWeek                  map[string]int `json:"by_week"`
	ByMonth                 map[string]int `json:"by_month"`
	MuscleGroupDistribution map[string]int `json:"muscle_group_distribution"`
}, error) {
	args := m.Called(userID, startDate, endDate)
	return args.Get(0).(struct {
		ByWeek                  map[string]int `json:"by_week"`
		ByMonth                 map[string]int `json:"by_month"`
		MuscleGroupDistribution map[string]int `json:"muscle_group_distribution"`
	}), args.Error(1)
}

func (m *MockAnalyticsRepository) GetAchievements(userID uint) (struct {
	TotalWorkouts       int     `json:"total_workouts"`
	ConsecutiveDays     int     `json:"consecutive_days"`
	LongestStreak       int     `json:"longest_streak"`
	TotalVolume         float64 `json:"total_volume"`
	PreviousMonthVolume float64 `json:"previous_month_volume"`
}, error) {
	args := m.Called(userID)
	return args.Get(0).(struct {
		TotalWorkouts       int     `json:"total_workouts"`
		ConsecutiveDays     int     `json:"consecutive_days"`
		LongestStreak       int     `json:"longest_streak"`
		TotalVolume         float64 `json:"total_volume"`
		PreviousMonthVolume float64 `json:"previous_month_volume"`
	}), args.Error(1)
}

func (m *MockAnalyticsRepository) GetPersonalBests(userID uint) ([]struct {
	Exercise  string    `json:"exercise"`
	MaxWeight float64   `json:"max_weight"`
	Date      time.Time `json:"date"`
}, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]struct {
		Exercise  string    `json:"exercise"`
		MaxWeight float64   `json:"max_weight"`
		Date      time.Time `json:"date"`
	}), args.Error(1)
}

func TestAnalyticsService_CreateBodyMetric_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	mockRepo.On("CreateBodyMetric", mock.Anything).Return(nil)

	analyticsService := NewAnalyticsService(mockRepo)

	input := &CreateBodyMetricInput{
		Height: 175.0,
		Weight: 70.0,
		Measurements: model.Measurements{
			Chest:      90.0,
			Waist:      75.0,
			Hips:       85.0,
			LeftArm:    30.0,
			RightArm:   30.0,
			LeftThigh:  50.0,
			RightThigh: 50.0,
		},
		RecordedAt: time.Now(),
	}

	// 执行测试
	metric, err := analyticsService.CreateBodyMetric(input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, metric)
	assert.Equal(t, 175.0, metric.Height)
	assert.Equal(t, 70.0, metric.Weight)
	assert.Equal(t, uint(1), metric.UserID)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetBodyMetricByID_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	mockMetric := &model.BodyMetric{
		ID:     1,
		UserID: 1,
		Height: 175.0,
		Weight: 70.0,
		Measurements: model.Measurements{
			Chest:      90.0,
			Waist:      75.0,
			Hips:       85.0,
			LeftArm:    30.0,
			RightArm:   30.0,
			LeftThigh:  50.0,
			RightThigh: 50.0,
		},
		RecordedAt: time.Now(),
	}
	mockRepo.On("GetBodyMetricByID", uint(1), uint(1)).Return(mockMetric, nil)

	analyticsService := NewAnalyticsService(mockRepo)

	// 执行测试
	metric, err := analyticsService.GetBodyMetricByID(1, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, metric)
	assert.Equal(t, 175.0, metric.Height)
	assert.Equal(t, 70.0, metric.Weight)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_UpdateBodyMetric_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	mockMetric := &model.BodyMetric{
		ID:     1,
		UserID: 1,
		Height: 175.0,
		Weight: 70.0,
		Measurements: model.Measurements{
			Chest:      90.0,
			Waist:      75.0,
			Hips:       85.0,
			LeftArm:    30.0,
			RightArm:   30.0,
			LeftThigh:  50.0,
			RightThigh: 50.0,
		},
		RecordedAt: time.Now(),
	}
	mockRepo.On("GetBodyMetricByID", uint(1), uint(1)).Return(mockMetric, nil)
	mockRepo.On("UpdateBodyMetric", mock.Anything).Return(nil)

	analyticsService := NewAnalyticsService(mockRepo)

	input := &UpdateBodyMetricInput{
		Height: 176.0,
		Weight: 68.0,
		Measurements: model.Measurements{
			Chest:      92.0,
			Waist:      73.0,
			Hips:       84.0,
			LeftArm:    31.0,
			RightArm:   31.0,
			LeftThigh:  51.0,
			RightThigh: 51.0,
		},
		RecordedAt: time.Now(),
	}

	// 执行测试
	metric, err := analyticsService.UpdateBodyMetric(1, input, 1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, metric)
	assert.Equal(t, 176.0, metric.Height)
	assert.Equal(t, 68.0, metric.Weight)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_DeleteBodyMetric_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	mockRepo.On("DeleteBodyMetric", uint(1), uint(1)).Return(nil)

	analyticsService := NewAnalyticsService(mockRepo)

	// 执行测试
	err := analyticsService.DeleteBodyMetric(1, 1)

	// 验证结果
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetBodyMetrics_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	startDate := time.Now().AddDate(0, -1, 0)
	endDate := time.Now()

	mockMetrics := []model.BodyMetric{
		{
			ID:         1,
			UserID:     1,
			Height:     175.0,
			Weight:     70.0,
			RecordedAt: startDate,
		},
		{
			ID:         2,
			UserID:     1,
			Height:     175.0,
			Weight:     69.0,
			RecordedAt: endDate,
		},
	}
	mockRepo.On("GetBodyMetrics", uint(1), startDate, endDate).Return(mockMetrics, nil)

	analyticsService := NewAnalyticsService(mockRepo)

	// 执行测试
	metrics, err := analyticsService.GetBodyMetrics(1, startDate, endDate)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, metrics)
	assert.Len(t, metrics, 2)
	assert.Equal(t, 70.0, metrics[0].Weight)
	assert.Equal(t, 69.0, metrics[1].Weight)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetStrengthProgress_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	startDate := time.Now().AddDate(0, -1, 0)
	endDate := time.Now()

	mockProgress := []struct {
		Date        time.Time `json:"date"`
		Exercise    string    `json:"exercise"`
		MaxWeight   float64   `json:"max_weight"`
		AvgWeight   float64   `json:"avg_weight"`
		TotalVolume float64   `json:"total_volume"`
	}{
		{
			Date:        startDate,
			Exercise:    "卧推",
			MaxWeight:   80.0,
			AvgWeight:   70.0,
			TotalVolume: 420.0,
		},
		{
			Date:        endDate,
			Exercise:    "卧推",
			MaxWeight:   85.0,
			AvgWeight:   75.0,
			TotalVolume: 450.0,
		},
	}
	mockRepo.On("GetStrengthProgress", uint(1), uint(1), startDate, endDate).Return(mockProgress, nil)

	analyticsService := NewAnalyticsService(mockRepo)

	// 执行测试
	progress, err := analyticsService.GetStrengthProgress(1, 1, startDate, endDate)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, progress)
	assert.Len(t, progress, 2)
	assert.Equal(t, 80.0, progress[0].MaxWeight)
	assert.Equal(t, 85.0, progress[1].MaxWeight)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetTrainingFrequency_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	startDate := time.Now().AddDate(0, -1, 0)
	endDate := time.Now()

	mockFrequency := struct {
		ByWeek                  map[string]int `json:"by_week"`
		ByMonth                 map[string]int `json:"by_month"`
		MuscleGroupDistribution map[string]int `json:"muscle_group_distribution"`
	}{
		ByWeek: map[string]int{
			"第1周": 3,
			"第2周": 4,
			"第3周": 3,
			"第4周": 5,
		},
		ByMonth: map[string]int{
			"本月": 15,
		},
		MuscleGroupDistribution: map[string]int{
			"胸部": 4,
			"背部": 3,
			"腿部": 3,
			"肩部": 2,
			"手臂": 3,
		},
	}
	mockRepo.On("GetTrainingFrequency", uint(1), startDate, endDate).Return(mockFrequency, nil)

	analyticsService := NewAnalyticsService(mockRepo)

	// 执行测试
	frequency, err := analyticsService.GetTrainingFrequency(1, startDate, endDate)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, frequency)
	assert.Equal(t, 3, frequency.ByWeek["第1周"])
	assert.Equal(t, 15, frequency.ByMonth["本月"])
	assert.Equal(t, 4, frequency.MuscleGroupDistribution["胸部"])
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetAchievements_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}

	mockAchievements := struct {
		TotalWorkouts       int     `json:"total_workouts"`
		ConsecutiveDays     int     `json:"consecutive_days"`
		LongestStreak       int     `json:"longest_streak"`
		TotalVolume         float64 `json:"total_volume"`
		PreviousMonthVolume float64 `json:"previous_month_volume"`
	}{
		TotalWorkouts:       50,
		ConsecutiveDays:     7,
		LongestStreak:       14,
		TotalVolume:         10000.0,
		PreviousMonthVolume: 2500.0,
	}
	mockRepo.On("GetAchievements", uint(1)).Return(mockAchievements, nil)

	analyticsService := NewAnalyticsService(mockRepo)

	// 执行测试
	achievements, err := analyticsService.GetAchievements(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, achievements)
	assert.Equal(t, 50, achievements.TotalWorkouts)
	assert.Equal(t, 7, achievements.ConsecutiveDays)
	assert.Equal(t, 14, achievements.LongestStreak)
	assert.Equal(t, 10000.0, achievements.TotalVolume)
	assert.Equal(t, 2500.0, achievements.PreviousMonthVolume)
	mockRepo.AssertExpectations(t)
}

func TestAnalyticsService_GetPersonalBests_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockAnalyticsRepository{}
	now := time.Now()

	mockPersonalBests := []struct {
		Exercise  string    `json:"exercise"`
		MaxWeight float64   `json:"max_weight"`
		Date      time.Time `json:"date"`
	}{
		{
			Exercise:  "卧推",
			MaxWeight: 100.0,
			Date:      now.AddDate(0, 0, -7),
		},
		{
			Exercise:  "深蹲",
			MaxWeight: 120.0,
			Date:      now.AddDate(0, 0, -3),
		},
		{
			Exercise:  "硬拉",
			MaxWeight: 140.0,
			Date:      now.AddDate(0, 0, -1),
		},
	}
	mockRepo.On("GetPersonalBests", uint(1)).Return(mockPersonalBests, nil)

	analyticsService := NewAnalyticsService(mockRepo)

	// 执行测试
	personalBests, err := analyticsService.GetPersonalBests(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, personalBests)
	assert.Len(t, personalBests, 3)
	assert.Equal(t, "卧推", personalBests[0].Exercise)
	assert.Equal(t, 100.0, personalBests[0].MaxWeight)
	assert.Equal(t, "深蹲", personalBests[1].Exercise)
	assert.Equal(t, 120.0, personalBests[1].MaxWeight)
	assert.Equal(t, "硬拉", personalBests[2].Exercise)
	assert.Equal(t, 140.0, personalBests[2].MaxWeight)
	mockRepo.AssertExpectations(t)
}
