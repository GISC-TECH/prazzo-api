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

// EmployeeOnly permite employees, managers e gestores
func EmployeeOnly() gin.HandlerFunc {
	return RoleMiddleware("employee", "manager", "gestor")
}

// ManagerOnly permite apenas managers e gestores
func ManagerOnly() gin.HandlerFunc {
	return RoleMiddleware("manager", "gestor")
}

// GestorOnly permite apenas gestores (admin da empresa)
func GestorOnly() gin.HandlerFunc {
	return RoleMiddleware("gestor")
}

// AdminOnly é um alias para GestorOnly (retrocompatibilidade)
// Deprecated: use GestorOnly instead
func AdminOnly() gin.HandlerFunc {
	return GestorOnly()
}

// SuperAdminOnly permite apenas superadmins (admin SaaS)
func SuperAdminOnly() gin.HandlerFunc {
	return RoleMiddleware("superadmin")
}
