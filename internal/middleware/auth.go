package middleware

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// RequireAuth checks if user is authenticated
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		user := session.Get("user")

		if user == nil {
			isWebSocket := strings.EqualFold(c.GetHeader("Upgrade"), "websocket") || strings.Contains(strings.ToLower(c.GetHeader("Connection")), "upgrade")

			// If it's an API request, return JSON error
			if isWebSocket || c.Request.Header.Get("Accept") == "application/json" || c.GetHeader("Content-Type") == "application/json" {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"message": "未登录，请先登录",
				})
				c.Abort()
				return
			}

			// Otherwise redirect to login page
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole checks if user has the required role level
// Role hierarchy: admin > operator > viewer
func RequireRole(requiredRole string) gin.HandlerFunc {
	roleLevel := map[string]int{
		"admin":    3,
		"operator": 2,
		"viewer":   1,
	}

	return func(c *gin.Context) {
		session := sessions.Default(c)
		userRole := session.Get("user_role")
		userName := session.Get("user")

		log.Printf("[RequireRole] 检查权限: 用户=%v, 角色=%v, 需要角色=%s", userName, userRole, requiredRole)

		if userRole == nil {
			log.Printf("[RequireRole] 角色为空，拒绝访问")
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "权限不足，未获取到角色信息",
			})
			c.Abort()
			return
		}

		userRoleStr, ok := userRole.(string)
		if !ok {
			log.Printf("[RequireRole] 角色类型转换失败: %T", userRole)
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "权限信息无效",
			})
			c.Abort()
			return
		}

		userLevel, ok1 := roleLevel[userRoleStr]
		requiredLevel, ok2 := roleLevel[requiredRole]

		log.Printf("[RequireRole] 用户角色=%s(level=%d), 需要角色=%s(level=%d)", userRoleStr, userLevel, requiredRole, requiredLevel)

		if !ok1 || !ok2 || userLevel < requiredLevel {
			log.Printf("[RequireRole] 权限不足，拒绝访问")
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "权限不足，需要" + getRoleName(requiredRole) + "及以上权限",
			})
			c.Abort()
			return
		}

		log.Printf("[RequireRole] 权限检查通过")

		c.Next()
	}
}

// RequireAdmin checks if user is admin
func RequireAdmin() gin.HandlerFunc {
	return RequireRole("admin")
}

// RequireOperator checks if user is at least operator
func RequireOperator() gin.HandlerFunc {
	return RequireRole("operator")
}

// getRoleName returns the Chinese name for a role
func getRoleName(role string) string {
	names := map[string]string{
		"admin":    "管理员",
		"operator": "操作员",
		"viewer":   "观察者",
	}
	if name, ok := names[role]; ok {
		return name
	}
	return role
}
