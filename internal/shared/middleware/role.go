package middleware

import (
	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

// RoleMiddleware verifica se o usuário tem uma das roles permitidas
func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := GetUserRole(c)
		if userRole == "" {
			utils.SendUnauthorized(c, "User role not found")
			c.Abort()
			return
		}

		// Verificar se a role do usuário está na lista de roles permitidas
		allowed := false
		for _, role := range allowedRoles {
			if userRole == role {
				allowed = true
				break
			}
		}

		if !allowed {
			utils.SendForbidden(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// EmployeeOnly permite apenas employees
func EmployeeOnly() gin.HandlerFunc {
	return RoleMiddleware("employee", "manager", "admin")
}

// ManagerOnly permite apenas managers e admins
func ManagerOnly() gin.HandlerFunc {
	return RoleMiddleware("manager", "admin")
}

// AdminOnly permite apenas admins
func AdminOnly() gin.HandlerFunc {
	return RoleMiddleware("admin")
}
