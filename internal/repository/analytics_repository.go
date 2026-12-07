// Package repository 定义了系统中使用的数据仓库
package repository

import (
	"time"

	"github.com/gym-management-system/internal/model"
	"gorm.io/gorm"
)

// AnalyticsRepository 处理分析和统计相关的数据库操作
type AnalyticsRepository struct {
	db *gorm.DB // 数据库连接
}

// NewAnalyticsRepository 创建一个新的AnalyticsRepository实例
func NewAnalyticsRepository(db *gorm.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

// CreateBodyMetric 创建一个新的身体指标记录
func (r *AnalyticsRepository) CreateBodyMetric(metric *model.BodyMetric) error {
	return r.db.Create(metric).Error
}

// GetBodyMetrics 返回用户在日期范围内的所有身体指标
func (r *AnalyticsRepository) GetBodyMetrics(userID uint, startDate, endDate time.Time) ([]model.BodyMetric, error) {
	var metrics []model.BodyMetric
	query := r.db.Where("user_id = ?", userID)

	if !startDate.IsZero() {
		query = query.Where("recorded_at >= ?", startDate)
	}

	if !endDate.IsZero() {
		query = query.Where("recorded_at <= ?", endDate)
	}

	err := query.Order("recorded_at ASC").Find(&metrics).Error
	return metrics, err
}

// GetBodyMetricByID 根据ID和用户ID获取单个身体指标记录
func (r *AnalyticsRepository) GetBodyMetricByID(id uint, userID uint) (*model.BodyMetric, error) {
	var metric model.BodyMetric
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&metric).Error; err != nil {
		return nil, err
	}
	return &metric, nil
}

// UpdateBodyMetric 更新身体指标记录
func (r *AnalyticsRepository) UpdateBodyMetric(metric *model.BodyMetric) error {
	return r.db.Save(metric).Error
}

// DeleteBodyMetric 删除身体指标记录
func (r *AnalyticsRepository) DeleteBodyMetric(id uint, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.BodyMetric{}).Error
}

// GetLatestBodyMetric 获取用户最近的身体指标记录
func (r *AnalyticsRepository) GetLatestBodyMetric(userID uint) (*model.BodyMetric, error) {
	var metric model.BodyMetric
	err := r.db.Where("user_id = ?", userID).Order("recorded_at DESC").First(&metric).Error
	if err != nil {
		return nil, err
	}
	return &metric, nil
}

// GetStrengthProgress 返回特定锻炼随时间的力量进度
func (r *AnalyticsRepository) GetStrengthProgress(userID uint, exerciseID uint, startDate, endDate time.Time) ([]struct {
	Date        time.Time `json:"date"`
	Exercise    string    `json:"exercise"`
	MaxWeight   float64   `json:"max_weight"`
	AvgWeight   float64   `json:"avg_weight"`
	TotalVolume float64   `json:"total_volume"`
}, error) {
	// 定义具有精确返回类型的结果变量
	var results []struct {
		Date        time.Time `json:"date"`
		Exercise    string    `json:"exercise"`
		MaxWeight   float64   `json:"max_weight"`
		AvgWeight   float64   `json:"avg_weight"`
		TotalVolume float64   `json:"total_volume"`
	}

	// 查询获取力量进度
	query := r.db.Table("workout_sessions as ws").
		Select("ws.date, e.name as exercise, MAX(wd.weight) as max_weight, AVG(wd.weight) as avg_weight, SUM(wd.weight * wd.reps) as total_volume").
		Joins("JOIN workout_details as wd ON ws.id = wd.session_id").
		Joins("JOIN exercises as e ON wd.exercise_id = e.id").
		Where("ws.user_id = ?", userID).
		Group("ws.date, e.name").
		Order("ws.date ASC")

	// 如果提供了日期则添加日期过滤
	if !startDate.IsZero() {
		query = query.Where("ws.date >= ?", startDate)
	}

	if !endDate.IsZero() {
		query = query.Where("ws.date <= ?", endDate)
	}

	err := query.Scan(&results).Error
	return results, err
}

// GetTrainingFrequency 返回用户的训练频率统计
func (r *AnalyticsRepository) GetTrainingFrequency(userID uint, startDate, endDate time.Time) (struct {
	ByWeek                  map[string]int `json:"by_week"`
	ByMonth                 map[string]int `json:"by_month"`
	MuscleGroupDistribution map[string]int `json:"muscle_group_distribution"`
}, error) {
	// 定义结果结构体
	type WeeklyResult struct {
		Week  string `json:"week"`
		Count int    `json:"count"`
	}

	type MonthlyResult struct {
		Month string `json:"month"`
		Count int    `json:"count"`
	}

	type MuscleGroupResult struct {
		MuscleGroup string `json:"muscle_group"`
		Count       int    `json:"count"`
	}

	// 要返回的结果
	result := struct {
		ByWeek                  map[string]int `json:"by_week"`
		ByMonth                 map[string]int `json:"by_month"`
		MuscleGroupDistribution map[string]int `json:"muscle_group_distribution"`
	}{
		ByWeek:                  make(map[string]int),
		ByMonth:                 make(map[string]int),
		MuscleGroupDistribution: make(map[string]int),
	}

	// 获取每周训练频率
	var weeklyResults []WeeklyResult
	weeklyQuery := r.db.Table("workout_sessions").
		Select("DATE_FORMAT(date, '%Y-%U') as week, COUNT(*) as count").
		Where("user_id = ?", userID).
		Group("week").
		Order("week ASC")

	if !startDate.IsZero() {
		weeklyQuery = weeklyQuery.Where("date >= ?", startDate)
	}

	if !endDate.IsZero() {
		weeklyQuery = weeklyQuery.Where("date <= ?", endDate)
	}

	if err := weeklyQuery.Scan(&weeklyResults).Error; err != nil {
		return result, err
	}

	// 填充每周训练频率映射
	for _, res := range weeklyResults {
		result.ByWeek[res.Week] = res.Count
	}

	// 获取每月训练频率
	var monthlyResults []MonthlyResult
	monthlyQuery := r.db.Table("workout_sessions").
		Select("DATE_FORMAT(date, '%Y-%m') as month, COUNT(*) as count").
		Where("user_id = ?", userID).
		Group("month").
		Order("month ASC")

	if !startDate.IsZero() {
		monthlyQuery = monthlyQuery.Where("date >= ?", startDate)
	}

	if !endDate.IsZero() {
		monthlyQuery = monthlyQuery.Where("date <= ?", endDate)
	}

	if err := monthlyQuery.Scan(&monthlyResults).Error; err != nil {
		return result, err
	}

	// 填充每月训练频率映射
	for _, res := range monthlyResults {
		result.ByMonth[res.Month] = res.Count
	}

	// 获取肌肉群分布
	var muscleGroupResults []MuscleGroupResult
	muscleGroupQuery := r.db.Table("workout_details as wd").
		Select("e.muscle_group, COUNT(*) as count").
		Joins("JOIN workout_sessions as ws ON wd.session_id = ws.id").
		Joins("JOIN exercises as e ON wd.exercise_id = e.id").
		Where("ws.user_id = ?", userID).
		Group("e.muscle_group").
		Order("count DESC")

	if !startDate.IsZero() {
		muscleGroupQuery = muscleGroupQuery.Where("ws.date >= ?", startDate)
	}

	if !endDate.IsZero() {
		muscleGroupQuery = muscleGroupQuery.Where("ws.date <= ?", endDate)
	}

	if err := muscleGroupQuery.Scan(&muscleGroupResults).Error; err != nil {
		return result, err
	}

	// 填充肌肉群分布映射
	for _, res := range muscleGroupResults {
		result.MuscleGroupDistribution[res.MuscleGroup] = res.Count
	}

	return result, nil
}

// GetAchievements 返回用户的成就
func (r *AnalyticsRepository) GetAchievements(userID uint) (struct {
	TotalWorkouts       int     `json:"total_workouts"`
	ConsecutiveDays     int     `json:"consecutive_days"`
	LongestStreak       int     `json:"longest_streak"`
	TotalVolume         float64 `json:"total_volume"`
	PreviousMonthVolume float64 `json:"previous_month_volume"`
}, error) {
	// 要返回的结果
	result := struct {
		TotalWorkouts       int     `json:"total_workouts"`
		ConsecutiveDays     int     `json:"consecutive_days"`
		LongestStreak       int     `json:"longest_streak"`
		TotalVolume         float64 `json:"total_volume"`
		PreviousMonthVolume float64 `json:"previous_month_volume"`
	}{
		TotalWorkouts:       0,
		ConsecutiveDays:     0,
		LongestStreak:       0,
		TotalVolume:         0,
		PreviousMonthVolume: 0,
	}

	// 使用int64获取总训练次数，用于Count方法
	var totalWorkouts int64
	if err := r.db.Model(&model.WorkoutSession{}).Where("user_id = ?", userID).Count(&totalWorkouts).Error; err != nil {
		return result, err
	}
	result.TotalWorkouts = int(totalWorkouts)

	// 获取总训练时长（分钟）
	var totalDuration int
	var workoutSessions []model.WorkoutSession
	if err := r.db.Where("user_id = ?", userID).Find(&workoutSessions).Error; err != nil {
		return result, err
	}

	for _, session := range workoutSessions {
		totalDuration += session.Duration
	}
	result.TotalVolume = float64(totalDuration)

	// 获取上个月的训练时长
	now := time.Now()
	startOfCurrentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	startOfPreviousMonth := startOfCurrentMonth.AddDate(0, -1, 0)

	var previousMonthDuration int
	if err := r.db.Model(&model.WorkoutSession{}).
		Where("user_id = ? AND date >= ? AND date < ?", userID, startOfPreviousMonth, startOfCurrentMonth).
		Select("COALESCE(SUM(duration), 0)").
		Scan(&previousMonthDuration).Error; err != nil {
		return result, err
	}

	result.PreviousMonthVolume = float64(previousMonthDuration)

	// 计算连续天数
	var workoutDates []time.Time
	if err := r.db.Model(&model.WorkoutSession{}).
		Select("DISTINCT date").
		Where("user_id = ?", userID).
		Order("date ASC").
		Pluck("date", &workoutDates).Error; err != nil {
		return result, err
	}

	if len(workoutDates) == 0 {
		result.ConsecutiveDays = 0
		result.LongestStreak = 0
	} else {
		consecutiveDays := 1
		longestStreak := 1
		for i := 0; i < len(workoutDates)-1; i++ {
			currentDate := workoutDates[i]
			nextDate := workoutDates[i+1]
			// 检查是否是连续的（相差1天）
			if nextDate.Sub(currentDate).Hours() <= 24 {
				consecutiveDays++
				if consecutiveDays > longestStreak {
					longestStreak = consecutiveDays
				}
			} else {
				break
			}
		}
		result.ConsecutiveDays = consecutiveDays
		result.LongestStreak = longestStreak
	}

	return result, nil
}

// GetPersonalBests 返回用户每个锻炼的个人最佳成绩
func (r *AnalyticsRepository) GetPersonalBests(userID uint) ([]struct {
	Exercise  string    `json:"exercise"`
	MaxWeight float64   `json:"max_weight"`
	Date      time.Time `json:"date"`
}, error) {
	// 定义具有精确返回类型的结果变量
	var results []struct {
		Exercise  string    `json:"exercise"`
		MaxWeight float64   `json:"max_weight"`
		Date      time.Time `json:"date"`
	}

	// 查询获取个人最佳成绩
	r.db.Raw(`
		SELECT e.name as exercise, MAX(wd.weight) as max_weight, 
		       (SELECT ws2.date FROM workout_sessions ws2 
		        JOIN workout_details wd2 ON ws2.id = wd2.session_id 
		        WHERE wd2.exercise_id = e.id AND ws2.user_id = ? 
		        ORDER BY wd2.weight DESC LIMIT 1) as date
		FROM workout_sessions ws
		JOIN workout_details wd ON ws.id = wd.session_id
		JOIN exercises e ON wd.exercise_id = e.id
		WHERE ws.user_id = ?
		GROUP BY e.id, e.name
		ORDER BY max_weight DESC
	`, userID, userID).Scan(&results)
	return results, nil
}
