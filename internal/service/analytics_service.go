// Package service 定义了系统中使用的业务逻辑服务
package service

import (
	"errors"
	"time"

	"github.com/gym-management-system/internal/model"
)

var (
	ErrMetricNotFound = errors.New("metric not found")
)

// AnalyticsRepository 定义分析仓库接口
type AnalyticsRepository interface {
	CreateBodyMetric(metric *model.BodyMetric) error
	GetBodyMetricByID(id uint, userID uint) (*model.BodyMetric, error)
	UpdateBodyMetric(metric *model.BodyMetric) error
	DeleteBodyMetric(id uint, userID uint) error
	GetBodyMetrics(userID uint, startDate, endDate time.Time) ([]model.BodyMetric, error)
	GetStrengthProgress(userID uint, exerciseID uint, startDate, endDate time.Time) ([]struct {
		Date        time.Time `json:"date"`
		Exercise    string    `json:"exercise"`
		MaxWeight   float64   `json:"max_weight"`
		AvgWeight   float64   `json:"avg_weight"`
		TotalVolume float64   `json:"total_volume"`
	}, error)
	GetTrainingFrequency(userID uint, startDate, endDate time.Time) (struct {
		ByWeek                  map[string]int `json:"by_week"`
		ByMonth                 map[string]int `json:"by_month"`
		MuscleGroupDistribution map[string]int `json:"muscle_group_distribution"`
	}, error)
	GetAchievements(userID uint) (struct {
		TotalWorkouts       int     `json:"total_workouts"`
		ConsecutiveDays     int     `json:"consecutive_days"`
		LongestStreak       int     `json:"longest_streak"`
		TotalVolume         float64 `json:"total_volume"`
		PreviousMonthVolume float64 `json:"previous_month_volume"`
	}, error)
	GetPersonalBests(userID uint) ([]struct {
		Exercise  string    `json:"exercise"`
		MaxWeight float64   `json:"max_weight"`
		Date      time.Time `json:"date"`
	}, error)
}

// AnalyticsService 处理分析相关的业务逻辑
type AnalyticsService struct {
	analyticsRepo AnalyticsRepository // 分析仓库
}

// NewAnalyticsService 创建一个新的AnalyticsService实例
func NewAnalyticsService(analyticsRepo AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{
		analyticsRepo: analyticsRepo,
	}
}

// CreateBodyMetricInput 表示创建身体指标记录的输入
type CreateBodyMetricInput struct {
	Height       float64            `json:"height" binding:"gte=0"`
	Weight       float64            `json:"weight" binding:"required,gt=0"`
	Measurements model.Measurements `json:"measurements"`
	RecordedAt   time.Time          `json:"recorded_at"`
}

// UpdateBodyMetricInput 表示更新身体指标记录的输入
type UpdateBodyMetricInput struct {
	Height       float64            `json:"height" binding:"gte=0"`
	Weight       float64            `json:"weight" binding:"required,gt=0"`
	Measurements model.Measurements `json:"measurements"`
	RecordedAt   time.Time          `json:"recorded_at" binding:"required"`
}

// CreateBodyMetric 创建一个新的身体指标记录
func (s *AnalyticsService) CreateBodyMetric(input *CreateBodyMetricInput, userID uint) (*model.BodyMetric, error) {
	// 创建身体指标记录
	metric := &model.BodyMetric{
		UserID:       userID,
		Height:       input.Height,
		Weight:       input.Weight,
		Measurements: input.Measurements,
		RecordedAt:   input.RecordedAt,
	}

	// 如果没有提供记录日期，设置为当前时间
	if metric.RecordedAt.IsZero() {
		metric.RecordedAt = time.Now()
	}

	// 保存到数据库
	if err := s.analyticsRepo.CreateBodyMetric(metric); err != nil {
		return nil, err
	}

	return metric, nil
}

// GetBodyMetricByID 根据ID获取身体指标记录
func (s *AnalyticsService) GetBodyMetricByID(id uint, userID uint) (*model.BodyMetric, error) {
	return s.analyticsRepo.GetBodyMetricByID(id, userID)
}

// UpdateBodyMetric 更新身体指标记录
func (s *AnalyticsService) UpdateBodyMetric(id uint, input *UpdateBodyMetricInput, userID uint) (*model.BodyMetric, error) {
	// 获取要更新的记录
	metric, err := s.analyticsRepo.GetBodyMetricByID(id, userID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	metric.Height = input.Height
	metric.Weight = input.Weight
	metric.Measurements = input.Measurements
	metric.RecordedAt = input.RecordedAt

	// 保存到数据库
	if err := s.analyticsRepo.UpdateBodyMetric(metric); err != nil {
		return nil, err
	}

	return metric, nil
}

// DeleteBodyMetric 删除身体指标记录
func (s *AnalyticsService) DeleteBodyMetric(id uint, userID uint) error {
	return s.analyticsRepo.DeleteBodyMetric(id, userID)
}

// GetBodyMetrics 返回用户在日期范围内的所有身体指标
func (s *AnalyticsService) GetBodyMetrics(userID uint, startDate, endDate time.Time) ([]model.BodyMetric, error) {
	return s.analyticsRepo.GetBodyMetrics(userID, startDate, endDate)
}

// GetStrengthProgress 返回特定锻炼随时间的力量进度
func (s *AnalyticsService) GetStrengthProgress(userID uint, exerciseID uint, startDate, endDate time.Time) ([]struct {
	Date        time.Time `json:"date"`
	Exercise    string    `json:"exercise"`
	MaxWeight   float64   `json:"max_weight"`
	AvgWeight   float64   `json:"avg_weight"`
	TotalVolume float64   `json:"total_volume"`
}, error) {
	return s.analyticsRepo.GetStrengthProgress(userID, exerciseID, startDate, endDate)
}

// GetTrainingFrequency 返回用户的训练频率统计
func (s *AnalyticsService) GetTrainingFrequency(userID uint, startDate, endDate time.Time) (struct {
	ByWeek                  map[string]int `json:"by_week"`
	ByMonth                 map[string]int `json:"by_month"`
	MuscleGroupDistribution map[string]int `json:"muscle_group_distribution"`
}, error) {
	return s.analyticsRepo.GetTrainingFrequency(userID, startDate, endDate)
}

// GetAchievements 返回用户的成就
func (s *AnalyticsService) GetAchievements(userID uint) (struct {
	TotalWorkouts       int     `json:"total_workouts"`
	ConsecutiveDays     int     `json:"consecutive_days"`
	LongestStreak       int     `json:"longest_streak"`
	TotalVolume         float64 `json:"total_volume"`
	PreviousMonthVolume float64 `json:"previous_month_volume"`
}, error) {
	return s.analyticsRepo.GetAchievements(userID)
}

// GetPersonalBests 返回用户每个锻炼的个人最佳成绩
func (s *AnalyticsService) GetPersonalBests(userID uint) ([]struct {
	Exercise  string    `json:"exercise"`
	MaxWeight float64   `json:"max_weight"`
	Date      time.Time `json:"date"`
}, error) {
	return s.analyticsRepo.GetPersonalBests(userID)
}
