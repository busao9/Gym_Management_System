// service 包包含用户服务的测试代码
// 负责测试用户注册、登录、个人资料管理等功能
package service

import (
	"testing"

	"github.com/gym-management-system/configs"
	"github.com/gym-management-system/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockUserRepository 模拟UserRepository

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *model.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(id uint) (*model.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) FindByUsername(username string) (*model.User, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(email string) (*model.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *model.User) error {
	args := m.Called(user)
	return args.Error(0)
}

// MockJWT 模拟JWT生成

type MockJWT struct{}

func (m *MockJWT) GenerateToken(userID uint, config *configs.Config) (string, error) {
	return "mock-token", nil
}

func TestUserService_Register_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	mockRepo.On("FindByUsername", "testuser").Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("FindByEmail", "test@example.com").Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("Create", mock.Anything).Return(nil)

	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "24h",
		},
	}

	userService := NewUserService(mockRepo, nil, config)

	input := &RegisterInput{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		Profile: model.UserProfile{
			Age:    25,
			Gender: "男",
		},
	}

	// 执行测试
	user, token, err := userService.Register(input)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.NotEmpty(t, token)
	assert.Equal(t, "testuser", user.Username)
	assert.Equal(t, "test@example.com", user.Email)
	mockRepo.AssertExpectations(t)
}

func TestUserService_Register_UserAlreadyExists(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	existingUser := &model.User{ID: 1, Username: "testuser", Email: "test@example.com"}
	mockRepo.On("FindByUsername", "testuser").Return(existingUser, nil)

	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "24h",
		},
	}

	userService := NewUserService(mockRepo, nil, config)

	input := &RegisterInput{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	// 执行测试
	user, token, err := userService.Register(input)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrUserAlreadyExists, err)
	assert.Nil(t, user)
	assert.Empty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestUserService_Login_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	user := &model.User{ID: 1, Username: "testuser", Email: "test@example.com"}
	user.SetPassword("password123")
	mockRepo.On("FindByUsername", "testuser").Return(user, nil)

	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "24h",
		},
	}

	userService := NewUserService(mockRepo, nil, config)

	input := &LoginInput{
		Username: "testuser",
		Password: "password123",
	}

	// 执行测试
	resultUser, token, err := userService.Login(input)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resultUser)
	assert.NotEmpty(t, token)
	assert.Equal(t, user.ID, resultUser.ID)
	mockRepo.AssertExpectations(t)
}

func TestUserService_Login_InvalidCredentials(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	user := &model.User{ID: 1, Username: "testuser", Email: "test@example.com"}
	user.SetPassword("password123")
	mockRepo.On("FindByUsername", "testuser").Return(user, nil)

	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "24h",
		},
	}

	userService := NewUserService(mockRepo, nil, config)

	input := &LoginInput{
		Username: "testuser",
		Password: "wrongpassword",
	}

	// 执行测试
	resultUser, token, err := userService.Login(input)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredentials, err)
	assert.Nil(t, resultUser)
	assert.Empty(t, token)
	mockRepo.AssertExpectations(t)
}

func TestUserService_GetUserProfile_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	user := &model.User{ID: 1, Username: "testuser", Email: "test@example.com"}
	mockRepo.On("FindByID", uint(1)).Return(user, nil)

	config := &configs.Config{}

	userService := NewUserService(mockRepo, nil, config)

	// 执行测试
	resultUser, err := userService.GetUserProfile(1)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resultUser)
	assert.Equal(t, user.ID, resultUser.ID)
	mockRepo.AssertExpectations(t)
}

func TestUserService_GetUserProfile_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	mockRepo.On("FindByID", uint(1)).Return(nil, gorm.ErrRecordNotFound)

	config := &configs.Config{}

	userService := NewUserService(mockRepo, nil, config)

	// 执行测试
	resultUser, err := userService.GetUserProfile(1)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrUserNotFound, err)
	assert.Nil(t, resultUser)
	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateUserProfile_Success(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	user := &model.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
		Profile: model.UserProfile{
			Age:    25,
			Gender: "男",
		},
	}
	mockRepo.On("FindByID", uint(1)).Return(user, nil)
	mockRepo.On("Update", mock.Anything).Return(nil)

	config := &configs.Config{}

	userService := NewUserService(mockRepo, nil, config)

	input := &UpdateProfileInput{
		Profile: model.UserProfile{
			Age:    26,
			Gender: "男",
		},
	}

	// 执行测试
	resultUser, err := userService.UpdateUserProfile(1, input)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, resultUser)
	assert.Equal(t, 26, resultUser.Profile.Age)
	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateUserProfile_InvalidAge(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	user := &model.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}
	mockRepo.On("FindByID", uint(1)).Return(user, nil)

	config := &configs.Config{}

	userService := NewUserService(mockRepo, nil, config)

	input := &UpdateProfileInput{
		Profile: model.UserProfile{
			Age: -1, // 无效的年龄
		},
	}

	// 执行测试
	resultUser, err := userService.UpdateUserProfile(1, input)

	// 验证结果
	assert.Error(t, err)
	assert.Nil(t, resultUser)
	mockRepo.AssertExpectations(t)
}

func TestUserService_UpdateUserProfile_NotFound(t *testing.T) {
	// 准备测试数据
	mockRepo := &MockUserRepository{}
	mockRepo.On("FindByID", uint(1)).Return(nil, gorm.ErrRecordNotFound)

	config := &configs.Config{}

	userService := NewUserService(mockRepo, nil, config)

	input := &UpdateProfileInput{
		Profile: model.UserProfile{
			Age: 26,
		},
	}

	// 执行测试
	resultUser, err := userService.UpdateUserProfile(1, input)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrUserNotFound, err)
	assert.Nil(t, resultUser)
	mockRepo.AssertExpectations(t)
}
