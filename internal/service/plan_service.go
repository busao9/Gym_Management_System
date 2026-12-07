// Package service 定义了系统中使用的业务逻辑服务
package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/gym-management-system/internal/model"
	"github.com/gym-management-system/internal/repository"
	"gorm.io/gorm"
)

// 错误定义
var (
	ErrPlanNotFound       = errors.New("计划不存在")
	ErrMainPlanExists     = errors.New("已存在主要计划")
	ErrSpecificPlanExists = errors.New("已存在具体计划")
	ErrInvalidPlanType    = errors.New("无效的计划类型")
	ErrInvalidDateRange   = errors.New("无效的日期范围")
)

// MainPlanInput 主要计划输入结构体
type MainPlanInput struct {
	Type               string  `json:"type" binding:"required"`
	Name               string  `json:"name" binding:"required"`
	EndDate            string  `json:"end_date" binding:"required"`
	TargetWeightChange float64 `json:"target_weight_change" binding:"required"`
	CurrentWeight      float64 `json:"current_weight" binding:"required"`
	InitialWeight      float64 `json:"initial_weight" binding:"required"`
}

// SpecificPlanInput 具体计划输入结构体
type SpecificPlanInput struct {
	Name           string `json:"name" binding:"required"`
	Description    string `json:"description"`
	WorkoutDays    int    `json:"workout_days" binding:"required,min=1,max=7"`
	RestDays       int    `json:"rest_days" binding:"required,min=0,max=6"`
	CycleDayData   string `json:"cycle_day_data"`
	CycleStartDate string `json:"cycle_start_date"`
}

// PlanService 训练计划服务接口
type PlanService interface {
	// 主要计划相关方法
	CreateMainPlan(input *MainPlanInput, userID uint) (*model.MainPlan, error)
	GetMainPlan(userID uint) (*model.MainPlan, error)
	UpdateMainPlan(input *MainPlanInput, userID uint) (*model.MainPlan, error)
	DeleteMainPlan(userID uint) error

	// 具体计划相关方法
	CreateSpecificPlan(input *SpecificPlanInput, userID uint) (*model.SpecificPlan, error)
	GetSpecificPlan(userID uint) (*model.SpecificPlan, error)
	UpdateSpecificPlan(input *SpecificPlanInput, userID uint) (*model.SpecificPlan, error)
	DeleteSpecificPlan(userID uint) error
}

// planService 训练计划服务实现
type planService struct {
	planRepo      repository.PlanRepository       // 计划数据仓库
	analyticsRepo *repository.AnalyticsRepository // 分析数据仓库，用于创建身体指标记录
	cache         interface{ Delete(string) error } // 缓存，用于清除推荐缓存
}

// NewPlanService 创建训练计划服务实例
func NewPlanService(planRepo repository.PlanRepository, analyticsRepo *repository.AnalyticsRepository, cache ...interface{ Delete(string) error }) PlanService {
	var cacheInstance interface{ Delete(string) error }
	if len(cache) > 0 {
		cacheInstance = cache[0]
	}
	return &planService{planRepo: planRepo, analyticsRepo: analyticsRepo, cache: cacheInstance}
}

// --- 主要计划实现 ---

// CreateMainPlan 创建主要计划
// 参数：
// - input: 主要计划输入信息
// - userID: 用户ID
// 返回值：
// - *model.MainPlan: 创建的主要计划
// - error: 错误信息
func (s *planService) CreateMainPlan(input *MainPlanInput, userID uint) (*model.MainPlan, error) {
	// 验证计划类型
	planType := model.PlanType(input.Type)
	if !isValidPlanType(planType) {
		return nil, ErrInvalidPlanType
	}

	// 解析结束日期
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, ErrInvalidDateRange
	}

	// 验证日期范围
	startDate := time.Now().Truncate(24 * time.Hour) // 今天
	if endDate.Before(startDate) {
		return nil, ErrInvalidDateRange
	}

	// 创建新计划
	plan := &model.MainPlan{
		UserID:             userID,
		Type:               planType,
		Name:               input.Name,
		StartDate:          startDate,
		EndDate:            endDate,
		TargetWeightChange: input.TargetWeightChange,
		CurrentWeight:      input.CurrentWeight,
		InitialWeight:      input.InitialWeight,
	}

	// 首先删除已有的计划（包括已删除的）
	if err := s.planRepo.DeleteMainPlanWithUnscoped(userID); err != nil {
		return nil, err
	}

	// 然后创建新计划
	if err := s.planRepo.CreateMainPlan(plan); err != nil {
		return nil, err
	}

	// 创建身体指标记录
	if s.analyticsRepo != nil {
		// 尝试获取最近的身体指标记录
		latestMetric, err := s.analyticsRepo.GetLatestBodyMetric(userID)

		bodyMetric := &model.BodyMetric{
			UserID:     userID,
			Weight:     input.CurrentWeight,
			RecordedAt: time.Now(),
		}

		// 如果有最近的身体指标记录，使用其中的其他数据
		if err == nil && latestMetric != nil {
			bodyMetric.Height = latestMetric.Height
			bodyMetric.Measurements = latestMetric.Measurements
		}

		_ = s.analyticsRepo.CreateBodyMetric(bodyMetric)
	}

	// 清除推荐缓存，确保下次获取推荐时使用最新的主要计划类型
	if s.cache != nil {
		cacheKey := fmt.Sprintf("recommendations:%d", userID)
		_ = s.cache.Delete(cacheKey)
	}

	// 清除推荐缓存，确保下次获取推荐时使用最新的主要计划类型
	if s.cache != nil {
		cacheKey := fmt.Sprintf("recommendations:%d", userID)
		_ = s.cache.Delete(cacheKey)
	}

	return plan, nil
}

// GetMainPlan 获取主要计划
// 参数：
// - userID: 用户ID
// 返回值：
// - *model.MainPlan: 用户的主要计划
// - error: 错误信息
func (s *planService) GetMainPlan(userID uint) (*model.MainPlan, error) {
	plan, err := s.planRepo.GetMainPlanByUserID(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPlanNotFound
	}
	return plan, err
}

// UpdateMainPlan 更新主要计划
// 参数：
// - input: 主要计划更新信息
// - userID: 用户ID
// 返回值：
// - *model.MainPlan: 更新后的主要计划
// - error: 错误信息
func (s *planService) UpdateMainPlan(input *MainPlanInput, userID uint) (*model.MainPlan, error) {
	// 获取现有计划
	plan, err := s.planRepo.GetMainPlanByUserID(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPlanNotFound
	} else if err != nil {
		return nil, err
	}

	// 验证计划类型
	planType := model.PlanType(input.Type)
	if !isValidPlanType(planType) {
		return nil, ErrInvalidPlanType
	}

	// 解析结束日期
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, ErrInvalidDateRange
	}

	// 验证日期范围
	startDate := time.Now().Truncate(24 * time.Hour) // 今天
	if endDate.Before(startDate) {
		return nil, ErrInvalidDateRange
	}

	// 更新计划
	plan.Type = planType
	plan.Name = input.Name
	plan.EndDate = endDate
	plan.TargetWeightChange = input.TargetWeightChange
	plan.CurrentWeight = input.CurrentWeight
	plan.InitialWeight = input.InitialWeight

	if err := s.planRepo.UpdateMainPlan(plan); err != nil {
		return nil, err
	}

	// 创建身体指标记录
	if s.analyticsRepo != nil {
		// 尝试获取最近的身体指标记录
		latestMetric, err := s.analyticsRepo.GetLatestBodyMetric(userID)

		bodyMetric := &model.BodyMetric{
			UserID:     userID,
			Weight:     input.CurrentWeight,
			RecordedAt: time.Now(),
		}

		// 如果有最近的身体指标记录，使用其中的其他数据
		if err == nil && latestMetric != nil {
			bodyMetric.Height = latestMetric.Height
			bodyMetric.Measurements = latestMetric.Measurements
		}

		_ = s.analyticsRepo.CreateBodyMetric(bodyMetric)
	}

	// 清除推荐缓存，确保下次获取推荐时使用最新的主要计划类型
	if s.cache != nil {
		cacheKey := fmt.Sprintf("recommendations:%d", userID)
		_ = s.cache.Delete(cacheKey)
	}

	return plan, nil
}

// DeleteMainPlan 删除主要计划
// 参数：
// - userID: 用户ID
// 返回值：
// - error: 错误信息
func (s *planService) DeleteMainPlan(userID uint) error {
	err := s.planRepo.DeleteMainPlan(userID)
	if err != nil {
		return err
	}

	// 清除推荐缓存，确保下次获取推荐时使用默认的健康计划类型
	if s.cache != nil {
		cacheKey := fmt.Sprintf("recommendations:%d", userID)
		_ = s.cache.Delete(cacheKey)
	}

	return nil
}

// --- 具体计划实现 ---

// CreateSpecificPlan 创建具体计划
// 参数：
// - input: 具体计划输入信息
// - userID: 用户ID
// 返回值：
// - *model.SpecificPlan: 创建的具体计划
// - error: 错误信息
func (s *planService) CreateSpecificPlan(input *SpecificPlanInput, userID uint) (*model.SpecificPlan, error) {
	var cycleStartDate time.Time
	var err error

	if input.CycleStartDate != "" {
		cycleStartDate, err = time.Parse("2006-01-02", input.CycleStartDate)
		if err != nil {
			return nil, ErrInvalidDateRange
		}
	} else {
		cycleStartDate = time.Now()
	}

	plan := &model.SpecificPlan{
		UserID:         userID,
		Name:           input.Name,
		Description:    input.Description,
		WorkoutDays:    input.WorkoutDays,
		RestDays:       input.RestDays,
		CycleDayData:   input.CycleDayData,
		CycleStartDate: cycleStartDate,
	}

	// 首先删除已有的计划（包括已删除的）
	if err := s.planRepo.DeleteSpecificPlanWithUnscoped(userID); err != nil {
		return nil, err
	}

	// 然后创建新计划
	if err := s.planRepo.CreateSpecificPlan(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// GetSpecificPlan 获取具体计划
// 参数：
// - userID: 用户ID
// 返回值：
// - *model.SpecificPlan: 用户的具体计划
// - error: 错误信息
func (s *planService) GetSpecificPlan(userID uint) (*model.SpecificPlan, error) {
	plan, err := s.planRepo.GetSpecificPlanByUserID(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPlanNotFound
	}
	return plan, err
}

// UpdateSpecificPlan 更新具体计划
// 参数：
// - input: 具体计划更新信息
// - userID: 用户ID
// 返回值：
// - *model.SpecificPlan: 更新后的具体计划
// - error: 错误信息
func (s *planService) UpdateSpecificPlan(input *SpecificPlanInput, userID uint) (*model.SpecificPlan, error) {
	plan, err := s.planRepo.GetSpecificPlanByUserID(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPlanNotFound
	} else if err != nil {
		return nil, err
	}

	plan.Name = input.Name
	plan.Description = input.Description
	plan.WorkoutDays = input.WorkoutDays
	plan.RestDays = input.RestDays
	plan.CycleDayData = input.CycleDayData

	if input.CycleStartDate != "" {
		cycleStartDate, err := time.Parse("2006-01-02", input.CycleStartDate)
		if err != nil {
			return nil, ErrInvalidDateRange
		}
		plan.CycleStartDate = cycleStartDate
	}

	if err := s.planRepo.UpdateSpecificPlan(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// DeleteSpecificPlan 删除具体计划
// 参数：
// - userID: 用户ID
// 返回值：
// - error: 错误信息
func (s *planService) DeleteSpecificPlan(userID uint) error {
	return s.planRepo.DeleteSpecificPlan(userID)
}

// isValidPlanType 验证计划类型
func isValidPlanType(planType model.PlanType) bool {
	return planType == model.PlanTypeMuscleGain ||
		planType == model.PlanTypeFatLoss ||
		planType == model.PlanTypeHealth ||
		planType == model.PlanTypeStrength
}
