// service 包包含用户服务相关的业务逻辑
// 负责处理用户注册、登录、个人资料管理等功能
package service

import (
	"errors"

	"github.com/gym-management-system/configs"
	"github.com/gym-management-system/internal/model"
	"github.com/gym-management-system/pkg/jwt"
)

// 错误定义
var (
	ErrUserAlreadyExists  = errors.New("用户已存在")
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrUserNotFound       = errors.New("用户不存在")
)

// UserRepository 定义用户仓库接口
type UserRepository interface {
	Create(user *model.User) error
	FindByID(id uint) (*model.User, error)
	FindByUsername(username string) (*model.User, error)
	FindByEmail(email string) (*model.User, error)
	Update(user *model.User) error
}

// UserService 处理用户相关的业务逻辑
type UserService struct {
	userRepo              UserRepository        // 用户数据仓库
	recommendationService RecommendationService // 推荐服务，用于创建初始训练模板
	config                *configs.Config       // 系统配置
}

// NewUserService 创建一个新的UserService实例
func NewUserService(userRepo UserRepository, recommendationService RecommendationService, config *configs.Config) *UserService {
	return &UserService{
		userRepo:              userRepo,
		recommendationService: recommendationService,
		config:                config,
	}
}

// RegisterInput 表示用户注册的输入
type RegisterInput struct {
	Username string            `json:"username" binding:"required,min=3,max=50"` // 用户名
	Email    string            `json:"email" binding:"required,email"`           // 邮箱地址
	Password string            `json:"password" binding:"required,min=6"`        // 密码
	Profile  model.UserProfile `json:"profile"`                                  // 用户个人资料
}

// LoginInput 表示用户登录的输入
type LoginInput struct {
	Username string `json:"username" binding:"required"` // 用户名
	Password string `json:"password" binding:"required"` // 密码
}

// UpdateProfileInput 表示更新用户资料的输入
type UpdateProfileInput struct {
	Profile model.UserProfile `json:"profile" binding:"required"` // 用户个人资料
}

// Register 注册一个新用户
// 参数：
// - input: 注册信息，包含用户名、邮箱、密码和个人资料
// 返回值：
// - *model.User: 创建的用户对象
// - string: 生成的JWT令牌
// - error: 错误信息
func (s *UserService) Register(input *RegisterInput) (*model.User, string, error) {
	// 检查是否已存在具有相同用户名或邮箱的用户
	if _, err := s.userRepo.FindByUsername(input.Username); err == nil {
		return nil, "", ErrUserAlreadyExists
	}

	if _, err := s.userRepo.FindByEmail(input.Email); err == nil {
		return nil, "", ErrUserAlreadyExists
	}

	// 创建新用户
	user := &model.User{
		Username: input.Username,
		Email:    input.Email,
		Profile:  input.Profile,
	}

	// 设置密码（会自动进行哈希处理）
	if err := user.SetPassword(input.Password); err != nil {
		return nil, "", err
	}

	// 将用户保存到数据库
	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}

	// 为新用户自动创建初始训练模板
	if s.recommendationService != nil {
		// 异步创建模板，不阻塞注册流程
		go func() {
			_ = s.recommendationService.CreateInitialTemplates(user.ID, model.PlanTypeHealth)
		}()
	}

	// 生成JWT令牌，用于后续认证
	token, err := jwt.GenerateToken(user.ID, s.config)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// Login 验证用户身份并返回JWT令牌
// 参数：
// - input: 登录信息，包含用户名和密码
// 返回值：
// - *model.User: 登录的用户对象
// - string: 生成的JWT令牌
// - error: 错误信息
func (s *UserService) Login(input *LoginInput) (*model.User, string, error) {
	// 通过用户名查找用户
	user, err := s.userRepo.FindByUsername(input.Username)
	if err != nil {
		return nil, "", ErrInvalidCredentials
	}

	// 检查密码是否正确
	if !user.CheckPassword(input.Password) {
		return nil, "", ErrInvalidCredentials
	}

	// 生成JWT令牌，用于后续认证
	token, err := jwt.GenerateToken(user.ID, s.config)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// GetUserProfile 通过ID检索用户资料
// 参数：
// - userID: 用户ID
// 返回值：
// - *model.User: 用户对象
// - error: 错误信息
func (s *UserService) GetUserProfile(userID uint) (*model.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// UpdateUserProfile 更新用户资料
// 参数：
// - userID: 用户ID
// - input: 更新信息，包含新的个人资料
// 返回值：
// - *model.User: 更新后的用户对象
// - error: 错误信息
func (s *UserService) UpdateUserProfile(userID uint, input *UpdateProfileInput) (*model.User, error) {
	// 通过ID查找用户
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 验证年龄不能为负值
	if input.Profile.Age < 0 {
		return nil, errors.New("年龄不能为负值")
	}

	// 更新资料
	user.Profile = input.Profile

	// 保存到数据库
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}
