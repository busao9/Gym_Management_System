package jwt

import (
	"testing"
	"time"

	"github.com/gym-management-system/configs"
	"github.com/stretchr/testify/assert"
)

func TestGenerateToken_Success(t *testing.T) {
	// 准备测试数据
	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "24h",
		},
	}

	// 执行测试
	tokenString, err := GenerateToken(1, config)

	// 验证结果
	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)
}

func TestGenerateToken_InvalidExpiresIn(t *testing.T) {
	// 准备测试数据
	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "invalid-duration", // 无效的过期时间
		},
	}

	// 执行测试
	tokenString, err := GenerateToken(1, config)

	// 验证结果
	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)
}

func TestValidateToken_Success(t *testing.T) {
	// 准备测试数据
	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "1h",
		},
	}

	// 生成令牌
	tokenString, err := GenerateToken(1, config)
	assert.NoError(t, err)

	// 执行测试
	claims, err := ValidateToken(tokenString, config)

	// 验证结果
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, uint(1), claims.UserID)
}

func TestValidateToken_ExpiredToken(t *testing.T) {
	// 准备测试数据
	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "1ns", // 极短的过期时间
		},
	}

	// 生成令牌
	tokenString, err := GenerateToken(1, config)
	assert.NoError(t, err)

	// 等待令牌过期
	time.Sleep(10 * time.Millisecond)

	// 执行测试
	claims, err := ValidateToken(tokenString, config)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrExpiredToken, err)
	assert.Nil(t, claims)
}

func TestValidateToken_InvalidToken(t *testing.T) {
	// 准备测试数据
	config := &configs.Config{
		JWT: configs.JWTConfig{
			Secret: "test-secret",
		},
	}

	// 使用无效的令牌
	invalidToken := "invalid-token"

	// 执行测试
	claims, err := ValidateToken(invalidToken, config)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	assert.Nil(t, claims)
}

func TestValidateToken_WrongSecret(t *testing.T) {
	// 准备测试数据
	config1 := &configs.Config{
		JWT: configs.JWTConfig{
			Secret:    "test-secret",
			ExpiresIn: "1h",
		},
	}

	config2 := &configs.Config{
		JWT: configs.JWTConfig{
			Secret: "wrong-secret", // 不同的密钥
		},
	}

	// 生成令牌
	tokenString, err := GenerateToken(1, config1)
	assert.NoError(t, err)

	// 执行测试
	claims, err := ValidateToken(tokenString, config2)

	// 验证结果
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	assert.Nil(t, claims)
}
