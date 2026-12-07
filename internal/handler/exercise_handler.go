package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/internal/model"
	"github.com/gym-management-system/internal/service"
)

// ExerciseHandler 处理与锻炼相关的HTTP请求
type ExerciseHandler struct {
	exerciseService *service.ExerciseService
}

// NewExerciseHandler 创建一个新的ExerciseHandler实例
func NewExerciseHandler(exerciseService *service.ExerciseService) *ExerciseHandler {
	return &ExerciseHandler{
		exerciseService: exerciseService,
	}
}

// GetExercises 处理检索所有锻炼，带可选过滤条件，包含系统动作和当前用户的自定义动作（如果已登录）
// @Summary 获取动作列表
// @Description 获取所有动作，支持按类别和难度过滤，包含系统动作和用户自定义动作
// @Tags 动作管理
// @Accept json
// @Produce json
// @Param category query string false "动作类别过滤"
// @Param difficulty query string false "难度级别过滤"
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回动作列表"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /exercises [get]
func (h *ExerciseHandler) GetExercises(c *gin.Context) {
	// 获取查询参数
	category := c.Query("category")
	difficulty := c.Query("difficulty")

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, exists := c.Get("userID")

	var exercises []model.Exercise
	var err error

	if exists {
		// 用户已登录，返回系统动作和当前用户的自定义动作
		exercises, err = h.exerciseService.GetExercises(category, difficulty, userID.(uint))
	} else {
		// 用户未登录，只返回系统动作
		exercises, err = h.exerciseService.GetExercises(category, difficulty, 0)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"exercises": exercises})
}

// GetCustomExercises 处理检索用户的自定义锻炼
// @Summary 获取用户自定义动作
// @Description 获取当前用户创建的所有自定义动作
// @Tags 动作管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回自定义动作列表"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /exercises/custom [get]
func (h *ExerciseHandler) GetCustomExercises(c *gin.Context) {
	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// Call service to get custom exercises
	exercises, err := h.exerciseService.GetCustomExercises(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"exercises": exercises})
}

// GetExerciseByID 处理通过ID检索单个锻炼
// @Summary 获取动作详情
// @Description 根据动作ID获取详细信息
// @Tags 动作管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "动作ID"
// @Success 200 {object} map[string]interface{} "获取成功，返回动作详情"
// @Failure 400 {object} map[string]interface{} "无效的动作ID"
// @Failure 403 {object} map[string]interface{} "无权访问此动作"
// @Failure 404 {object} map[string]interface{} "动作不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /exercises/{id} [get]
func (h *ExerciseHandler) GetExerciseByID(c *gin.Context) {
	// 从URL获取锻炼ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exercise ID"})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to get exercise
	exercise, err := h.exerciseService.GetExerciseByID(uint(id), userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrExerciseNotFound {
			statusCode = http.StatusNotFound
		} else if err == service.ErrUnauthorizedExerciseAccess {
			statusCode = http.StatusForbidden
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"exercise": exercise})
}

// CreateExercise 处理创建新的自定义锻炼
// @Summary 创建自定义动作
// @Description 创建新的自定义动作
// @Tags 动作管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.CreateExerciseInput true "动作信息"
// @Success 201 {object} map[string]interface{} "创建成功，返回动作信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /exercises [post]
func (h *ExerciseHandler) CreateExercise(c *gin.Context) {
	var input service.CreateExerciseInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to create exercise
	exercise, err := h.exerciseService.CreateExercise(&input, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusCreated, gin.H{"exercise": exercise})
}

// UpdateExercise 处理更新现有的自定义锻炼
// @Summary 更新自定义动作
// @Description 更新现有的自定义动作信息
// @Tags 动作管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "动作ID"
// @Param input body service.UpdateExerciseInput true "更新信息"
// @Success 200 {object} map[string]interface{} "更新成功，返回动作信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 403 {object} map[string]interface{} "无权更新此动作"
// @Failure 404 {object} map[string]interface{} "动作不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /exercises/{id} [put]
func (h *ExerciseHandler) UpdateExercise(c *gin.Context) {
	// Get exercise ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exercise ID"})
		return
	}

	var input service.UpdateExerciseInput

	// Bind request body to input struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to update exercise
	exercise, err := h.exerciseService.UpdateExercise(uint(id), &input, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrExerciseNotFound {
			statusCode = http.StatusNotFound
		} else if err == service.ErrUnauthorizedExerciseAccess {
			statusCode = http.StatusForbidden
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"exercise": exercise})
}

// DeleteExercise 处理删除自定义锻炼
// @Summary 删除自定义动作
// @Description 删除指定的自定义动作
// @Tags 动作管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "动作ID"
// @Success 200 {object} map[string]interface{} "删除成功"
// @Failure 400 {object} map[string]interface{} "无效的动作ID"
// @Failure 403 {object} map[string]interface{} "无权删除此动作"
// @Failure 404 {object} map[string]interface{} "动作不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /exercises/{id} [delete]
func (h *ExerciseHandler) DeleteExercise(c *gin.Context) {
	// Get exercise ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exercise ID"})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to delete exercise
	err = h.exerciseService.DeleteExercise(uint(id), userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrExerciseNotFound {
			statusCode = http.StatusNotFound
		} else if err == service.ErrUnauthorizedExerciseAccess {
			statusCode = http.StatusForbidden
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"message": "Exercise deleted successfully"})
}
