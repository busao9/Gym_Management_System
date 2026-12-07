package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/internal/service"
)

// AnalyticsHandler 处理与分析相关的HTTP请求
type AnalyticsHandler struct {
	analyticsService *service.AnalyticsService
}

// NewAnalyticsHandler 创建一个新的AnalyticsHandler实例
func NewAnalyticsHandler(analyticsService *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
	}
}

// CreateBodyMetric 处理创建身体指标记录
// @Summary 创建身体指标记录
// @Description 创建新的身体指标记录
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.CreateBodyMetricInput true "身体指标信息"
// @Success 201 {object} map[string]interface{} "创建成功，返回指标信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /body-metrics [post]
func (h *AnalyticsHandler) CreateBodyMetric(c *gin.Context) {
	var input service.CreateBodyMetricInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务创建身体指标
	metric, err := h.analyticsService.CreateBodyMetric(&input, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusCreated, gin.H{"metric": metric})
}

// GetBodyMetricByID 处理获取单个身体指标记录
// @Summary 获取身体指标详情
// @Description 根据ID获取单个身体指标记录的详细信息
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "指标ID"
// @Success 200 {object} map[string]interface{} "获取成功，返回指标详情"
// @Failure 400 {object} map[string]interface{} "无效的指标ID"
// @Failure 404 {object} map[string]interface{} "指标不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /body-metrics/{id} [get]
func (h *AnalyticsHandler) GetBodyMetricByID(c *gin.Context) {
	// 从路径参数获取身体指标ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metric ID"})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务获取身体指标
	metric, err := h.analyticsService.GetBodyMetricByID(uint(id), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Body metric not found"})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"metric": metric})
}

// UpdateBodyMetric 处理更新身体指标记录
// @Summary 更新身体指标记录
// @Description 更新现有的身体指标记录信息
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "指标ID"
// @Param input body service.UpdateBodyMetricInput true "更新信息"
// @Success 200 {object} map[string]interface{} "更新成功，返回指标信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /body-metrics/{id} [put]
func (h *AnalyticsHandler) UpdateBodyMetric(c *gin.Context) {
	// 从路径参数获取身体指标ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metric ID"})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	var input service.UpdateBodyMetricInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 调用服务更新身体指标
	metric, err := h.analyticsService.UpdateBodyMetric(uint(id), &input, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"metric": metric})
}

// DeleteBodyMetric 处理删除身体指标记录
// @Summary 删除身体指标记录
// @Description 删除指定的身体指标记录
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "指标ID"
// @Success 200 {object} map[string]interface{} "删除成功"
// @Failure 400 {object} map[string]interface{} "无效的指标ID"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /body-metrics/{id} [delete]
func (h *AnalyticsHandler) DeleteBodyMetric(c *gin.Context) {
	// 从路径参数获取身体指标ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metric ID"})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务删除身体指标
	if err := h.analyticsService.DeleteBodyMetric(uint(id), userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"message": "Body metric deleted successfully"})
}

// GetBodyMetrics 处理检索用户在日期范围内的所有身体指标
// @Summary 获取身体指标列表
// @Description 获取用户在日期范围内的所有身体指标记录
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param start_date query string false "开始日期 (YYYY-MM-DD)"
// @Param end_date query string false "结束日期 (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "获取成功，返回指标列表"
// @Failure 400 {object} map[string]interface{} "日期格式错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /body-metrics [get]
func (h *AnalyticsHandler) GetBodyMetrics(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// 解析查询参数
	var startDate, endDate time.Time
	var err error

	if startDateStr := c.Query("start_date"); startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format, expected YYYY-MM-DD"})
			return
		}
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format, expected YYYY-MM-DD"})
			return
		}
		// Set end date to end of day
		endDate = endDate.Add(24*time.Hour - time.Second)
	}

	// Call service to get body metrics
	metrics, err := h.analyticsService.GetBodyMetrics(userID.(uint), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"metrics": metrics})
}

// GetStrengthProgress 处理检索特定锻炼的力量进度
// @Summary 获取力量进步数据
// @Description 获取特定锻炼的力量进步数据，支持按动作ID和日期范围过滤
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param exercise_id query int false "动作ID"
// @Param start_date query string false "开始日期 (YYYY-MM-DD)"
// @Param end_date query string false "结束日期 (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "获取成功，返回力量进步数据"
// @Failure 400 {object} map[string]interface{} "参数格式错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /progress/strength [get]
func (h *AnalyticsHandler) GetStrengthProgress(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// 从查询参数获取锻炼ID（可选）
	var exerciseID uint
	if exerciseIDStr := c.Query("exercise_id"); exerciseIDStr != "" {
		id, err := strconv.ParseUint(exerciseIDStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exercise_id"})
			return
		}
		exerciseID = uint(id)
	}

	// 解析日期范围的查询参数
	var startDate, endDate time.Time
	var err error

	if startDateStr := c.Query("start_date"); startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format, expected YYYY-MM-DD"})
			return
		}
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format, expected YYYY-MM-DD"})
			return
		}
		// Set end date to end of day
		endDate = endDate.Add(24*time.Hour - time.Second)
	}

	// Call service to get strength progress
	progress, err := h.analyticsService.GetStrengthProgress(userID.(uint), uint(exerciseID), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"progress": progress})
}

// GetTrainingFrequency 处理检索训练频率统计
// @Summary 获取训练频率统计
// @Description 获取用户的训练频率统计数据，支持按日期范围过滤
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param start_date query string false "开始日期 (YYYY-MM-DD)"
// @Param end_date query string false "结束日期 (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "获取成功，返回训练频率统计"
// @Failure 400 {object} map[string]interface{} "日期格式错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /progress/frequency [get]
func (h *AnalyticsHandler) GetTrainingFrequency(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Parse query parameters for date range
	var startDate, endDate time.Time
	var err error

	if startDateStr := c.Query("start_date"); startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format, expected YYYY-MM-DD"})
			return
		}
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format, expected YYYY-MM-DD"})
			return
		}
		// Set end date to end of day
		endDate = endDate.Add(24*time.Hour - time.Second)
	}

	// Call service to get training frequency
	frequency, err := h.analyticsService.GetTrainingFrequency(userID.(uint), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"frequency": frequency})
}

// GetAchievements 处理检索用户成就
// @Summary 获取用户成就
// @Description 获取用户的所有成就记录
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回成就列表"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /achievements [get]
func (h *AnalyticsHandler) GetAchievements(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to get achievements
	achievements, err := h.analyticsService.GetAchievements(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"achievements": achievements})
}

// GetPersonalBests 处理检索用户个人最佳成绩
// @Summary 获取个人最佳成绩
// @Description 获取用户的个人最佳训练成绩
// @Tags 数据分析
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回个人最佳成绩"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /personal-bests [get]
func (h *AnalyticsHandler) GetPersonalBests(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to get personal bests
	personalBests, err := h.analyticsService.GetPersonalBests(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"personal_bests": personalBests})
}
