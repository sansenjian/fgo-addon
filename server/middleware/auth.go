package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"fgo-addon/config"
)

// new-api 风格：支持 "Authorization: Bearer <token>" 或直接 "<token>"
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		tokenStr := strings.TrimSpace(auth)
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "msg": "未登录或令牌无效"})
			return
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			return []byte(config.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "msg": "未登录或令牌无效"})
			return
		}

		uid, ok := claims["user_id"].(float64)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "msg": "令牌内容无效"})
			return
		}
		c.Set("user_id", int(uid))
		c.Next()
	}
}

// Admin 在 Auth 之后使用：仅 role >= 10（管理员）可访问
func Admin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user model.User
		if err := model.DB.First(&user, c.GetInt("user_id")).Error; err != nil || user.Role < 10 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "msg": "需要管理员权限"})
			return
		}
		c.Next()
	}
}
