package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/internal/service"
)

// PlanHandler 处理训练计划相关的HTTP请求
type PlanHandler struct {
	planService service.PlanService
}

// NewPlanHandler 创建一个新的PlanHandler实例
func NewPlanHandler(planService service.PlanService) *PlanHandler {
	return &PlanHandler{
		planService: planService,
	}
}

// --- 主要计划相关API ---

// CreateMainPlan 处理创建主要计划
// @Summary 创建主要计划
// @Description 创建新的主要训练计划
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.MainPlanInput true "主要计划信息"
// @Success 201 {object} map[string]interface{} "创建成功，返回计划信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 409 {object} map[string]interface{} "主要计划已存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/main [post]
func (h *PlanHandler) CreateMainPlan(c *gin.Context) {
	var input service.MainPlanInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务创建主要计划
	plan, err := h.planService.CreateMainPlan(&input, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		switch err {
		case service.ErrMainPlanExists:
			statusCode = http.StatusConflict
		case service.ErrInvalidPlanType, service.ErrInvalidDateRange:
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusCreated, gin.H{"plan": plan})
}

// GetMainPlan 处理获取主要计划
// @Summary 获取主要计划
// @Description 获取用户的主要训练计划
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回计划信息"
// @Failure 404 {object} map[string]interface{} "计划不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/main [get]
func (h *PlanHandler) GetMainPlan(c *gin.Context) {
	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务获取主要计划
	plan, err := h.planService.GetMainPlan(userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrPlanNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

// UpdateMainPlan 处理更新主要计划
// @Summary 更新主要计划
// @Description 更新现有的主要训练计划信息
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.MainPlanInput true "更新信息"
// @Success 200 {object} map[string]interface{} "更新成功，返回计划信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "计划不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/main [put]
func (h *PlanHandler) UpdateMainPlan(c *gin.Context) {
	var input service.MainPlanInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务更新主要计划
	plan, err := h.planService.UpdateMainPlan(&input, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		switch err {
		case service.ErrPlanNotFound:
			statusCode = http.StatusNotFound
		case service.ErrInvalidPlanType, service.ErrInvalidDateRange:
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

// DeleteMainPlan 处理删除主要计划
// @Summary 删除主要计划
// @Description 删除现有的主要训练计划
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "删除成功"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/main [delete]
func (h *PlanHandler) DeleteMainPlan(c *gin.Context) {
	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务删除主要计划
	err := h.planService.DeleteMainPlan(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"message": "主要计划删除成功"})
}

// --- 具体计划相关API ---

// CreateSpecificPlan 处理创建具体计划
// @Summary 创建具体计划
// @Description 创建新的具体训练计划
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.SpecificPlanInput true "具体计划信息"
// @Success 201 {object} map[string]interface{} "创建成功，返回计划信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 409 {object} map[string]interface{} "具体计划已存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/specific [post]
func (h *PlanHandler) CreateSpecificPlan(c *gin.Context) {
	var input service.SpecificPlanInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务创建具体计划
	plan, err := h.planService.CreateSpecificPlan(&input, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrSpecificPlanExists {
			statusCode = http.StatusConflict
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusCreated, gin.H{"plan": plan})
}

// GetSpecificPlan 处理获取具体计划
// @Summary 获取具体计划
// @Description 获取用户的具体训练计划
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回计划信息"
// @Failure 404 {object} map[string]interface{} "计划不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/specific [get]
func (h *PlanHandler) GetSpecificPlan(c *gin.Context) {
	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务获取具体计划
	plan, err := h.planService.GetSpecificPlan(userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrPlanNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

// UpdateSpecificPlan 处理更新具体计划
// @Summary 更新具体计划
// @Description 更新现有的具体训练计划信息
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.SpecificPlanInput true "更新信息"
// @Success 200 {object} map[string]interface{} "更新成功，返回计划信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "计划不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/specific [put]
func (h *PlanHandler) UpdateSpecificPlan(c *gin.Context) {
	var input service.SpecificPlanInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务更新具体计划
	plan, err := h.planService.UpdateSpecificPlan(&input, userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrPlanNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"plan": plan})
}

// DeleteSpecificPlan 处理删除具体计划
// @Summary 删除具体计划
// @Description 删除现有的具体训练计划
// @Tags 计划管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "删除成功"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /plans/specific [delete]
func (h *PlanHandler) DeleteSpecificPlan(c *gin.Context) {
	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务删除具体计划
	err := h.planService.DeleteSpecificPlan(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"message": "具体计划删除成功"})
}
