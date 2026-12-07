package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/internal/model"
	"github.com/gym-management-system/internal/service"
)

// RecommendationHandler 处理智能推荐相关的HTTP请求
type RecommendationHandler struct {
	recommendationService service.RecommendationService
	planService           service.PlanService
}

// NewRecommendationHandler 创建一个新的RecommendationHandler实例
func NewRecommendationHandler(recommendationService service.RecommendationService, planService service.PlanService) *RecommendationHandler {
	return &RecommendationHandler{
		recommendationService: recommendationService,
		planService:           planService,
	}
}

// GetRecommendations 处理获取智能推荐
// @Summary 获取智能推荐
// @Description 获取基于用户数据的智能训练推荐
// @Tags 推荐系统
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回推荐列表"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /recommendations [get]
func (h *RecommendationHandler) GetRecommendations(c *gin.Context) {
	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 调用服务获取推荐
	recommendations, err := h.recommendationService.GetRecommendations(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"recommendations": recommendations})
}

// CreateInitialTemplates 处理创建初始训练模板
// @Summary 创建初始训练模板
// @Description 为用户创建初始训练模板
// @Tags 推荐系统
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "创建成功"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /recommendations/initial-templates [post]
func (h *RecommendationHandler) CreateInitialTemplates(c *gin.Context) {
	// 从上下文获取用户ID（由JWT中间件设置）
	userID, _ := c.Get("userID")

	// 获取用户的主要计划类型
	mainPlan, err := h.planService.GetMainPlan(userID.(uint))
	var planType model.PlanType
	if err != nil {
		// 如果没有主要计划，使用默认健康计划类型
		planType = model.PlanTypeHealth
	} else {
		planType = mainPlan.Type
	}

	// 调用服务创建初始模板
	err = h.recommendationService.CreateInitialTemplates(userID.(uint), planType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, gin.H{"message": "初始训练模板创建成功"})
}
