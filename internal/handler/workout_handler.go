package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/internal/service"
)

// WorkoutHandler 处理训练相关的HTTP请求
type WorkoutHandler struct {
	workoutService *service.WorkoutService
}

// NewWorkoutHandler 创建一个新的WorkoutHandler实例
func NewWorkoutHandler(workoutService *service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{
		workoutService: workoutService,
	}
}

// CreateSession 处理创建训练会话
// @Summary 创建训练会话
// @Description 创建新的训练会话
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.CreateSessionInput true "训练会话信息"
// @Success 201 {object} map[string]interface{} "创建成功，返回训练会话信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workouts [post]
func (h *WorkoutHandler) CreateSession(c *gin.Context) {
	var input service.CreateSessionInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务创建会话
	session, err := h.workoutService.CreateSession(&input, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusCreated, gin.H{"session": session})
}

// GetSession 处理通过ID检索单个训练会话
// @Summary 获取训练会话详情
// @Description 根据ID获取训练会话的详细信息
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "训练会话ID"
// @Success 200 {object} map[string]interface{} "获取成功，返回训练会话详情"
// @Failure 400 {object} map[string]interface{} "无效的会话ID"
// @Failure 404 {object} map[string]interface{} "训练会话不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workouts/{id} [get]
func (h *WorkoutHandler) GetSession(c *gin.Context) {
	// 从URL获取会话ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to get session
	session, err := h.workoutService.GetSession(uint(id), userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrWorkoutSessionNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"session": session})
}

// GetAllSessions 处理检索用户的所有训练会话
// @Summary 获取训练会话列表
// @Description 获取用户的所有训练会话，支持日期范围过滤
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param start_date query string false "开始日期 (YYYY-MM-DD)"
// @Param end_date query string false "结束日期 (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{} "获取成功，返回训练会话列表"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workouts [get]
func (h *WorkoutHandler) GetAllSessions(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// 解析日期过滤条件
	var startDate, endDate time.Time
	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if parsedDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = parsedDate
		}
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if parsedDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
			// Set end date to end of day
			endDate = parsedDate.Add(24*time.Hour - time.Second)
		}
	}

	// Call service to get all sessions
	sessions, err := h.workoutService.GetAllSessions(userID.(uint), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

// UpdateSession 处理更新训练会话
// @Summary 更新训练会话
// @Description 更新现有的训练会话信息
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "训练会话ID"
// @Param input body service.UpdateSessionInput true "更新信息"
// @Success 200 {object} map[string]interface{} "更新成功，返回训练会话信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "训练会话不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workouts/{id} [put]
func (h *WorkoutHandler) UpdateSession(c *gin.Context) {
	// Get session ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	var input service.UpdateSessionInput

	// Bind request body to input struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to update session
	session, err := h.workoutService.UpdateSession(uint(id), &input, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrWorkoutSessionNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"session": session})
}

// DeleteSession 处理删除训练会话
// @Summary 删除训练会话
// @Description 删除指定的训练会话
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "训练会话ID"
// @Success 200 {object} map[string]interface{} "删除成功"
// @Failure 400 {object} map[string]interface{} "无效的会话ID"
// @Failure 404 {object} map[string]interface{} "训练会话不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workouts/{id} [delete]
func (h *WorkoutHandler) DeleteSession(c *gin.Context) {
	// Get session ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to delete session
	err = h.workoutService.DeleteSession(uint(id), userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrWorkoutSessionNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"message": "Workout session deleted successfully"})
}

// CreateTemplate 处理创建训练模板
// @Summary 创建训练模板
// @Description 创建新的训练模板
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.CreateTemplateInput true "模板信息"
// @Success 201 {object} map[string]interface{} "创建成功，返回模板信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workout-templates [post]
func (h *WorkoutHandler) CreateTemplate(c *gin.Context) {
	var input service.CreateTemplateInput

	// Bind request body to input struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// 调用服务创建模板
	template, err := h.workoutService.CreateTemplate(&input, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusCreated, gin.H{"template": template})
}

// GetTemplate 处理通过ID检索单个训练模板
// @Summary 获取训练模板详情
// @Description 根据ID获取训练模板的详细信息
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "模板ID"
// @Success 200 {object} map[string]interface{} "获取成功，返回模板详情"
// @Failure 400 {object} map[string]interface{} "无效的模板ID"
// @Failure 404 {object} map[string]interface{} "模板不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workout-templates/{id} [get]
func (h *WorkoutHandler) GetTemplate(c *gin.Context) {
	// 从URL获取模板ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid template ID"})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// 调用服务获取模板
	template, err := h.workoutService.GetTemplate(uint(id), userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrWorkoutTemplateNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"template": template})
}

// GetAllTemplates 处理检索用户的所有训练模板
// @Summary 获取训练模板列表
// @Description 获取用户的所有训练模板
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回模板列表"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workout-templates [get]
func (h *WorkoutHandler) GetAllTemplates(c *gin.Context) {
	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to get all templates
	templates, err := h.workoutService.GetAllTemplates(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"templates": templates})
}

// UpdateTemplate 处理更新训练模板
// @Summary 更新训练模板
// @Description 更新现有的训练模板信息
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "模板ID"
// @Param input body service.UpdateTemplateInput true "更新信息"
// @Success 200 {object} map[string]interface{} "更新成功，返回模板信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "模板不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workout-templates/{id} [put]
func (h *WorkoutHandler) UpdateTemplate(c *gin.Context) {
	// Get template ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid template ID"})
		return
	}

	var input service.UpdateTemplateInput

	// Bind request body to input struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// 调用服务更新模板
	template, err := h.workoutService.UpdateTemplate(uint(id), &input, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrWorkoutTemplateNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"template": template})
}

// DeleteTemplate 处理删除训练模板
// @Summary 删除训练模板
// @Description 删除指定的训练模板
// @Tags 训练管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path int true "模板ID"
// @Success 200 {object} map[string]interface{} "删除成功"
// @Failure 400 {object} map[string]interface{} "无效的模板ID"
// @Failure 404 {object} map[string]interface{} "模板不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /workout-templates/{id} [delete]
func (h *WorkoutHandler) DeleteTemplate(c *gin.Context) {
	// Get template ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid template ID"})
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, _ := c.Get("userID")

	// Call service to delete template
	err = h.workoutService.DeleteTemplate(uint(id), userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrWorkoutTemplateNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"message": "Workout template deleted successfully"})
}
