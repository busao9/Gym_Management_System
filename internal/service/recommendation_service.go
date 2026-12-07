// Package service 定义了系统中使用的业务逻辑服务
package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gym-management-system/internal/model"
	"github.com/gym-management-system/internal/repository"
)

// RecommendationService 智能推荐服务接口
type RecommendationService interface {
	GetRecommendations(userID uint) ([]Recommendation, error)
	CreateInitialTemplates(userID uint, mainPlanType model.PlanType) error
}

// Recommendation 推荐结果
type Recommendation struct {
	Type         string                   `json:"type"`                    // 推荐类型：template, exercise
	Title        string                   `json:"title"`                   // 推荐标题
	Description  string                   `json:"description"`             // 推荐描述
	TemplateName string                   `json:"template_name,omitempty"` // 模板名称
	TemplateID   uint                     `json:"template_id,omitempty"`   // 模板ID
	Exercises    []ExerciseRecommendation `json:"exercises,omitempty"`     // 推荐的动作
	Reason       string                   `json:"reason"`                  // 推荐理由
}

// ExerciseRecommendation 动作推荐
type ExerciseRecommendation struct {
	ExerciseID        uint    `json:"exercise_id"`
	ExerciseName      string  `json:"exercise_name"`
	Category          string  `json:"category"`
	MuscleGroup       string  `json:"muscle_group"`
	Difficulty        string  `json:"difficulty"`
	Sets              int     `json:"sets"`
	Reps              int     `json:"reps"`
	RecommendedWeight float64 `json:"recommended_weight"`
}

// recommendationService 智能推荐服务实现
type recommendationService struct {
	planRepo     repository.PlanRepository // 计划仓库
	workoutRepo  WorkoutRepository         // 训练仓库
	exerciseRepo ExerciseRepository        // 运动仓库
	cache        RedisCache                // 缓存
}

// NewRecommendationService 创建智能推荐服务实例
func NewRecommendationService(
	planRepo repository.PlanRepository,
	workoutRepo WorkoutRepository,
	exerciseRepo ExerciseRepository,
	cache RedisCache,
) RecommendationService {
	return &recommendationService{
		planRepo:     planRepo,
		workoutRepo:  workoutRepo,
		exerciseRepo: exerciseRepo,
		cache:        cache,
	}
}

// GetRecommendations 获取智能推荐
func (s *recommendationService) GetRecommendations(userID uint) ([]Recommendation, error) {
	// 尝试从缓存获取推荐结果
	cacheKey := fmt.Sprintf("recommendations:%d", userID)
	var recommendations []Recommendation
	if s.cache != nil {
		err := s.cache.Get(cacheKey, &recommendations)
		if err == nil {
			return recommendations, nil
		}
	}

	// 获取用户的主要计划
	mainPlan, err := s.planRepo.GetMainPlanByUserID(userID)
	if err != nil {
		// 如果没有主要计划，创建默认计划
		mainPlan = &model.MainPlan{
			Type: model.PlanTypeHealth, // 默认健康计划
		}
	}

	// 获取用户的具体计划
	specificPlan, err := s.planRepo.GetSpecificPlanByUserID(userID)
	if err != nil {
		// 如果没有具体计划，使用nil
		specificPlan = nil
	}

	// 检查用户是否有训练模板
	allTemplates, err := s.workoutRepo.FindAllTemplates(userID)
	if err != nil {
		// 如果获取模板失败，继续执行
		allTemplates = []model.WorkoutTemplate{}
	}

	// 如果用户没有训练模板，自动创建初始模板
	if len(allTemplates) == 0 {
		if err := s.CreateInitialTemplates(userID, mainPlan.Type); err != nil {
			// 如果创建初始模板失败，继续执行，不返回错误
			// 这样用户仍然可以获得动作推荐
		}
	}

	// 根据主要计划类型推荐训练模板
	templateRecommendations := s.getTemplateRecommendations(mainPlan, userID)
	recommendations = append(recommendations, templateRecommendations...)

	// 根据具体计划的训练循环推荐动作
	exerciseRecommendations := s.getExerciseRecommendations(specificPlan, mainPlan, userID)
	recommendations = append(recommendations, exerciseRecommendations...)

	// 如果没有推荐，添加默认推荐
	if len(recommendations) == 0 {
		recommendations = append(recommendations, Recommendation{
			Type:        "template",
			Title:       "初始训练模板",
			Description: "为您创建的初始训练模板，帮助您开始健身之旅",
			Reason:      "作为新用户，建议您先创建训练计划，系统将根据您的计划提供更精准的推荐",
		})
	}

	// 缓存推荐结果
	if s.cache != nil {
		s.cache.Set(cacheKey, recommendations, 6*time.Hour)
	}

	return recommendations, nil
}

// getTemplateRecommendations 根据主要计划类型推荐训练模板
func (s *recommendationService) getTemplateRecommendations(mainPlan *model.MainPlan, userID uint) []Recommendation {
	var recommendations []Recommendation

	// 获取用户的所有训练模板
	allTemplates, err := s.workoutRepo.FindAllTemplates(userID)
	if err != nil {
		// 如果获取模板失败，返回空推荐列表
		return recommendations
	}

	// 创建模板名称到ID的映射
	templateMap := make(map[string]uint)
	for _, template := range allTemplates {
		templateMap[template.Name] = template.ID
	}

	// 根据计划类型推荐不同的模板
	switch mainPlan.Type {
	case model.PlanTypeMuscleGain:
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "胸肌与三头肌增肌训练",
			Description:  "基于您的增肌目标，推荐以下训练模板",
			TemplateName: "胸肌与三头肌增肌训练",
			TemplateID:   templateMap["胸肌与三头肌增肌训练"],
			Reason:       "增肌训练需要高容量、高强度的训练，以下模板专为增肌设计",
		})
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "背部与二头肌增肌训练",
			Description:  "基于您的增肌目标，推荐以下训练模板",
			TemplateName: "背部与二头肌增肌训练",
			TemplateID:   templateMap["背部与二头肌增肌训练"],
			Reason:       "背部和二头肌是增肌的关键部位，以下模板提供全面的训练",
		})
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "腿部增肌训练",
			Description:  "基于您的增肌目标，推荐以下训练模板",
			TemplateName: "腿部增肌训练",
			TemplateID:   templateMap["腿部增肌训练"],
			Reason:       "腿部是最大的肌肉群，增肌训练必不可少",
		})

	case model.PlanTypeFatLoss:
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "全身减脂训练",
			Description:  "基于您的减脂目标，推荐以下训练模板",
			TemplateName: "全身减脂训练",
			TemplateID:   templateMap["全身减脂训练"],
			Reason:       "减脂训练需要高频率、高强度的全身训练，以下模板专为减脂设计",
		})
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "HIIT减脂训练",
			Description:  "基于您的减脂目标，推荐以下训练模板",
			TemplateName: "HIIT减脂训练",
			TemplateID:   templateMap["HIIT减脂训练"],
			Reason:       "HIIT训练是减脂的高效方式，以下模板提供高强度的间歇训练",
		})

	case model.PlanTypeStrength:
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "力量提升训练",
			Description:  "基于您的力量提升目标，推荐以下训练模板",
			TemplateName: "力量提升训练",
			TemplateID:   templateMap["力量提升训练"],
			Reason:       "力量提升需要低容量、高强度的训练，以下模板专为提升力量设计",
		})
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "复合动作力量训练",
			Description:  "基于您的力量提升目标，推荐以下训练模板",
			TemplateName: "复合动作力量训练",
			TemplateID:   templateMap["复合动作力量训练"],
			Reason:       "复合动作是提升力量的关键，以下模板专注于复合动作",
		})

	case model.PlanTypeHealth:
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "全身健康训练",
			Description:  "基于您的健康保持目标，推荐以下训练模板",
			TemplateName: "全身健康训练",
			TemplateID:   templateMap["全身健康训练"],
			Reason:       "健康保持需要均衡的训练，以下模板提供全面的训练",
		})
		recommendations = append(recommendations, Recommendation{
			Type:         "template",
			Title:        "核心稳定性训练",
			Description:  "基于您的健康保持目标，推荐以下训练模板",
			TemplateName: "核心稳定性训练",
			TemplateID:   templateMap["核心稳定性训练"],
			Reason:       "核心稳定性是健康的基础，以下模板专注于核心训练",
		})
	}

	return recommendations
}

// getExerciseRecommendations 根据具体计划的训练循环推荐动作
func (s *recommendationService) getExerciseRecommendations(specificPlan *model.SpecificPlan, mainPlan *model.MainPlan, userID uint) []Recommendation {
	var recommendations []Recommendation

	if specificPlan == nil || specificPlan.CycleDayData == "" {
		return recommendations
	}

	// 解析训练循环数据
	var cycleDayData []map[string]interface{}
	if err := json.Unmarshal([]byte(specificPlan.CycleDayData), &cycleDayData); err != nil {
		return recommendations
	}

	// 获取今天的训练日
	today := time.Now()
	cycleDay := int(today.Sub(specificPlan.CycleStartDate).Hours()/24) % (specificPlan.WorkoutDays + specificPlan.RestDays)

	if cycleDay >= len(cycleDayData) {
		return recommendations
	}

	// 获取今天的训练部位
	todayData := cycleDayData[cycleDay]
	targetMuscleGroup, ok := todayData["muscle_group"].(string)
	if !ok || targetMuscleGroup == "" {
		return recommendations
	}

	// 尝试从缓存获取所有动作
	var allExercises []model.Exercise
	cacheKey := "exercises:all"
	if s.cache != nil {
		err := s.cache.Get(cacheKey, &allExercises)
		if err != nil {
			// 缓存未命中，从数据库获取
			allExercises, err = s.exerciseRepo.FindAll("", "", uint(0))
			if err != nil {
				return recommendations
			}
			// 缓存动作数据
			if len(allExercises) > 0 {
				s.cache.Set(cacheKey, allExercises, 24*time.Hour)
			}
		}
	} else {
		// 没有缓存，从数据库获取
		var err error
		allExercises, err = s.exerciseRepo.FindAll("", "", uint(0))
		if err != nil {
			return recommendations
		}
	}

	if len(allExercises) == 0 {
		return recommendations
	}

	// 根据目标肌肉群过滤动作
	var exercises []model.Exercise
	for _, exercise := range allExercises {
		if exercise.MuscleGroup == targetMuscleGroup {
			exercises = append(exercises, exercise)
		}
	}

	if len(exercises) == 0 {
		return recommendations
	}

	// 获取用户的历史训练数据，计算推荐重量
	var exerciseRecommendations []ExerciseRecommendation
	for _, exercise := range exercises {
		recommendedWeight := s.calculateRecommendedWeight(userID, exercise.ID, mainPlan)

		exerciseRecommendations = append(exerciseRecommendations, ExerciseRecommendation{
			ExerciseID:        exercise.ID,
			ExerciseName:      exercise.Name,
			Category:          exercise.Category,
			MuscleGroup:       exercise.MuscleGroup,
			Difficulty:        exercise.Difficulty,
			Sets:              3,
			Reps:              10,
			RecommendedWeight: recommendedWeight,
		})
	}

	recommendations = append(recommendations, Recommendation{
		Type:        "exercise",
		Title:       fmt.Sprintf("%s部位训练推荐", targetMuscleGroup),
		Description: fmt.Sprintf("基于您的训练计划，今天应该训练%s部位", targetMuscleGroup),
		Exercises:   exerciseRecommendations,
		Reason:      fmt.Sprintf("根据您的训练循环，今天是第%d天，应该训练%s部位", cycleDay+1, targetMuscleGroup),
	})

	return recommendations
}

// calculateRecommendedWeight 计算推荐重量
func (s *recommendationService) calculateRecommendedWeight(userID uint, exerciseID uint, mainPlan *model.MainPlan) float64 {
	// 获取用户的历史训练数据
	var workoutDetails []model.WorkoutDetail
	query := `
		SELECT wd.*
		FROM workout_details as wd
		JOIN workout_sessions as ws ON wd.session_id = ws.id
		WHERE ws.user_id = ? AND wd.exercise_id = ?
		ORDER BY ws.date DESC
		LIMIT 5
	`

	db := s.workoutRepo.GetDB()
	if db == nil {
		return 20.0 // 默认重量
	}
	if err := db.Raw(query, userID, exerciseID).Scan(&workoutDetails).Error; err != nil {
		return 20.0 // 默认重量
	}

	if len(workoutDetails) == 0 {
		return 20.0 // 默认重量
	}

	// 计算平均重量
	var totalWeight float64
	for _, detail := range workoutDetails {
		totalWeight += detail.Weight
	}
	avgWeight := totalWeight / float64(len(workoutDetails))

	// 根据主要计划类型调整推荐重量
	switch mainPlan.Type {
	case model.PlanTypeMuscleGain:
		// 增肌：增加5-10%
		return avgWeight * 1.05
	case model.PlanTypeStrength:
		// 力量：增加10-15%
		return avgWeight * 1.10
	case model.PlanTypeFatLoss:
		// 减脂：保持或略微减少
		return avgWeight * 0.95
	default:
		// 健康：保持
		return avgWeight
	}
}

// CreateInitialTemplates 创建初始训练模板
func (s *recommendationService) CreateInitialTemplates(userID uint, mainPlanType model.PlanType) error {
	// 获取所有系统动作
	allExercises, err := s.exerciseRepo.FindAll("", "", uint(0))
	if err != nil {
		return fmt.Errorf("获取动作列表失败: %w", err)
	}

	// 创建动作名称到ID的映射
	exerciseMap := make(map[string]uint)
	for _, exercise := range allExercises {
		exerciseMap[exercise.Name] = exercise.ID
	}

	// 定义所有可能的模板结构
	allTemplateDefs := []struct {
		name        string
		description string
		structure   []struct {
			exerciseName string
			setNumber    int
			reps         int
			restTime     int
		}
		planType model.PlanType
	}{
		{
			name:        "胸肌与三头肌增肌训练",
			description: "专为增肌设计的胸肌与三头肌训练，包含复合动作和孤立动作",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "卧推", setNumber: 4, reps: 8, restTime: 90},
				{exerciseName: "上斜卧推", setNumber: 3, reps: 10, restTime: 90},
				{exerciseName: "哑铃飞鸟", setNumber: 3, reps: 12, restTime: 60},
				{exerciseName: "三头肌下压", setNumber: 3, reps: 12, restTime: 60},
				{exerciseName: "三头肌伸展", setNumber: 3, reps: 15, restTime: 45},
			},
			planType: model.PlanTypeMuscleGain,
		},
		{
			name:        "背部与二头肌增肌训练",
			description: "专为增肌设计的背部与二头肌训练，专注于拉类动作",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "引体向上", setNumber: 4, reps: 8, restTime: 90},
				{exerciseName: "杠铃划船", setNumber: 3, reps: 10, restTime: 90},
				{exerciseName: "高位下拉", setNumber: 3, reps: 12, restTime: 60},
				{exerciseName: "二头肌弯举", setNumber: 3, reps: 12, restTime: 60},
				{exerciseName: "锤式弯举", setNumber: 3, reps: 15, restTime: 45},
			},
			planType: model.PlanTypeMuscleGain,
		},
		{
			name:        "腿部增肌训练",
			description: "专为增肌设计的腿部训练，包含深蹲和硬拉",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "深蹲", setNumber: 4, reps: 8, restTime: 120},
				{exerciseName: "腿举", setNumber: 3, reps: 10, restTime: 90},
				{exerciseName: "腿弯举", setNumber: 3, reps: 12, restTime: 60},
				{exerciseName: "小腿提踵", setNumber: 3, reps: 15, restTime: 45},
				{exerciseName: "腿伸展", setNumber: 3, reps: 15, restTime: 45},
			},
			planType: model.PlanTypeMuscleGain,
		},
		{
			name:        "全身减脂训练",
			description: "专为减脂设计的全身训练，高频率、高强度",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "波比跳", setNumber: 3, reps: 15, restTime: 60},
				{exerciseName: "俯卧撑", setNumber: 3, reps: 15, restTime: 60},
				{exerciseName: "深蹲跳", setNumber: 3, reps: 15, restTime: 60},
				{exerciseName: "登山者", setNumber: 3, reps: 20, restTime: 45},
				{exerciseName: "平板支撑", setNumber: 3, reps: 30, restTime: 30},
			},
			planType: model.PlanTypeFatLoss,
		},
		{
			name:        "HIIT减脂训练",
			description: "高强度间歇训练，专为减脂设计",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "波比跳", setNumber: 4, reps: 20, restTime: 30},
				{exerciseName: "深蹲跳", setNumber: 4, reps: 20, restTime: 30},
				{exerciseName: "俯卧撑", setNumber: 4, reps: 20, restTime: 30},
				{exerciseName: "开合跳", setNumber: 4, reps: 30, restTime: 20},
				{exerciseName: "高抬腿", setNumber: 4, reps: 30, restTime: 20},
			},
			planType: model.PlanTypeFatLoss,
		},
		{
			name:        "力量提升训练",
			description: "专为提升力量设计的训练，低容量、高强度",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "卧推", setNumber: 5, reps: 5, restTime: 180},
				{exerciseName: "深蹲", setNumber: 5, reps: 5, restTime: 180},
				{exerciseName: "硬拉", setNumber: 5, reps: 5, restTime: 180},
				{exerciseName: "过头推举", setNumber: 3, reps: 8, restTime: 120},
				{exerciseName: "杠铃划船", setNumber: 3, reps: 8, restTime: 120},
			},
			planType: model.PlanTypeStrength,
		},
		{
			name:        "复合动作力量训练",
			description: "专注于复合动作的力量训练，提升整体力量",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "卧推", setNumber: 5, reps: 5, restTime: 180},
				{exerciseName: "深蹲", setNumber: 5, reps: 5, restTime: 180},
				{exerciseName: "硬拉", setNumber: 5, reps: 5, restTime: 180},
				{exerciseName: "过头推举", setNumber: 3, reps: 8, restTime: 120},
				{exerciseName: "引体向上", setNumber: 3, reps: 8, restTime: 120},
			},
			planType: model.PlanTypeStrength,
		},
		{
			name:        "全身健康训练",
			description: "专为健康保持设计的全身训练，均衡全面",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "深蹲", setNumber: 3, reps: 12, restTime: 90},
				{exerciseName: "卧推", setNumber: 3, reps: 12, restTime: 90},
				{exerciseName: "引体向上", setNumber: 3, reps: 12, restTime: 90},
				{exerciseName: "硬拉", setNumber: 3, reps: 10, restTime: 120},
				{exerciseName: "平板支撑", setNumber: 3, reps: 45, restTime: 60},
			},
			planType: model.PlanTypeHealth,
		},
		{
			name:        "核心稳定性训练",
			description: "专注于核心稳定性的训练，提升健康水平",
			structure: []struct {
				exerciseName string
				setNumber    int
				reps         int
				restTime     int
			}{
				{exerciseName: "平板支撑", setNumber: 3, reps: 60, restTime: 60},
				{exerciseName: "侧平板支撑", setNumber: 3, reps: 30, restTime: 60},
				{exerciseName: "俄罗斯转体", setNumber: 3, reps: 20, restTime: 60},
				{exerciseName: "死虫式", setNumber: 3, reps: 15, restTime: 45},
				{exerciseName: "鸟狗式", setNumber: 3, reps: 15, restTime: 45},
			},
			planType: model.PlanTypeHealth,
		},
	}

	// 创建所有类型的模板
	for _, templateDef := range allTemplateDefs {
		// 构建模板详情
		var details []map[string]interface{}
		for _, exerciseDef := range templateDef.structure {
			// 检查动作是否存在
			exerciseID, exists := exerciseMap[exerciseDef.exerciseName]
			if !exists {
				continue // 如果动作不存在，跳过该动作
			}
			// 为每组创建一个详情项
			for i := 1; i <= exerciseDef.setNumber; i++ {
				details = append(details, map[string]interface{}{
					"exercise_id":   exerciseID,
					"exercise_name": exerciseDef.exerciseName,
					"weight":        0, // 默认重量为0，用户可以根据需要调整
					"sets":          i, // 组号
					"target_reps":   exerciseDef.reps,
					"rest_time":     exerciseDef.restTime,
				})
			}
		}

		// 将详情转换为JSON字符串
		detailsJSON, err := json.Marshal(details)
		if err != nil {
			return fmt.Errorf("转换模板详情失败: %w", err)
		}

		// 创建模板对象
		template := model.WorkoutTemplate{
			UserID:      userID,
			Name:        templateDef.name,
			Description: templateDef.description,
			Details:     string(detailsJSON),
		}

		// 保存模板
		if err := s.workoutRepo.CreateTemplate(&template); err != nil {
			return fmt.Errorf("创建模板失败: %w", err)
		}
	}

	// 清除推荐缓存，确保下次获取推荐时使用最新的模板ID
	if s.cache != nil {
		cacheKey := fmt.Sprintf("recommendations:%d", userID)
		s.cache.Delete(cacheKey)
	}

	return nil
}

// FindByMuscleGroup 根据肌肉群查找动作
func (s *recommendationService) FindByMuscleGroup(muscleGroup string) ([]model.Exercise, error) {
	// 获取所有系统动作
	allExercises, err := s.exerciseRepo.FindAll("", "", uint(0))
	if err != nil {
		return nil, err
	}

	// 根据目标肌肉群过滤动作
	exercises := []model.Exercise{}
	for _, exercise := range allExercises {
		if exercise.MuscleGroup == muscleGroup {
			exercises = append(exercises, exercise)
		}
	}

	return exercises, nil
}
