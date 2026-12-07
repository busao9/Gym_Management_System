package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/internal/service"
)

// UserHandler 处理用户相关的HTTP请求
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建一个新的UserHandler实例
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// Register 处理用户注册
// @Summary 用户注册
// @Description 创建新用户账号
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param input body service.RegisterInput true "注册信息"
// @Success 201 {object} map[string]interface{} "注册成功，返回用户信息和token"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 409 {object} map[string]interface{} "用户已存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var input service.RegisterInput

	// 将请求体绑定到输入结构体
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 调用服务注册用户
	user, token, err := h.userService.Register(&input)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrUserAlreadyExists {
			statusCode = http.StatusConflict
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// 返回响应
	c.JSON(http.StatusCreated, gin.H{
		"user":  user,
		"token": token,
	})
}

// Login 处理用户登录
// @Summary 用户登录
// @Description 用户登录获取访问token
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param input body service.LoginInput true "登录信息"
// @Success 200 {object} map[string]interface{} "登录成功，返回用户信息和token"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 401 {object} map[string]interface{} "用户名或密码错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var input service.LoginInput

	// Bind request body to input struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call service to login user
	user, token, err := h.userService.Login(&input)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrInvalidCredentials {
			statusCode = http.StatusUnauthorized
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"token": token,
	})
}

// GetProfile 处理检索用户资料
// @Summary 获取用户个人资料
// @Description 根据用户ID获取个人资料信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]interface{} "获取成功，返回用户信息"
// @Failure 401 {object} map[string]interface{} "未授权"
// @Failure 404 {object} map[string]interface{} "用户不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	// 从上下文获取用户ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 调用服务获取用户资料
	user, err := h.userService.GetUserProfile(userID.(uint))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrUserNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"user": user})
}

// UpdateProfile 处理更新用户资料
// @Summary 更新用户个人资料
// @Description 更新用户的个人资料信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param input body service.UpdateProfileInput true "更新信息"
// @Success 200 {object} map[string]interface{} "更新成功，返回用户信息"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 401 {object} map[string]interface{} "未授权"
// @Failure 404 {object} map[string]interface{} "用户不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	// Get user ID from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input service.UpdateProfileInput

	// Bind request body to input struct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 调用服务更新用户资料
	user, err := h.userService.UpdateUserProfile(userID.(uint), &input)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == service.ErrUserNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return response
	c.JSON(http.StatusOK, gin.H{"user": user})
}
