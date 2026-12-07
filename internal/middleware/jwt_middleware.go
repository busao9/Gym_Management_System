// middleware 包包含HTTP中间件
// 负责处理认证、日志记录、错误处理等横切关注点
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/configs"
	"github.com/gym-management-system/pkg/jwt"
)

// JWTAuthMiddleware 创建一个用于JWT认证的中间件
func JWTAuthMiddleware(config *configs.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// 检查头是否有Bearer前缀
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		// 验证token
		claims, err := jwt.ValidateToken(parts[1], config)
		if err != nil {
			var statusCode int
			switch err {
			case jwt.ErrInvalidToken:
				statusCode = http.StatusUnauthorized
			case jwt.ErrExpiredToken:
				statusCode = http.StatusUnauthorized
			default:
				statusCode = http.StatusInternalServerError
			}
			c.JSON(statusCode, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// 在上下文中设置用户ID
		c.Set("userID", claims.UserID)
		c.Next()
	}
}
