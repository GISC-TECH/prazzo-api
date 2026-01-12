package middleware

import (
	"prazzo-api/internal/shared/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware verifica se o usuário está autenticado via JWT
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Obter token do header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.SendUnauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		// Verificar formato "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.SendUnauthorized(c, "Invalid authorization header format")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validar token
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			utils.SendUnauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		// Armazenar informações do usuário no contexto
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Set("company_id", claims.CompanyID)

		c.Next()
	}
}

// GetUserID retorna o ID do usuário autenticado do contexto
func GetUserID(c *gin.Context) string {
	userID, exists := c.Get("user_id")
	if !exists {
		return ""
	}
	return userID.(string)
}

// GetUserRole retorna a role do usuário autenticado
func GetUserRole(c *gin.Context) string {
	role, exists := c.Get("role")
	if !exists {
		return ""
	}
	return role.(string)
}

// GetCompanyID retorna o ID da empresa do usuário autenticado
func GetCompanyID(c *gin.Context) string {
	companyID, exists := c.Get("company_id")
	if !exists {
		return ""
	}
	return companyID.(string)
}

// GetUserEmail retorna o email do usuário autenticado
func GetUserEmail(c *gin.Context) string {
	email, exists := c.Get("email")
	if !exists {
		return ""
	}
	return email.(string)
}

// GetUserName retorna o nome do usuário autenticado
// Nota: Se o nome nao estiver disponivel no token, retorna o email
func GetUserName(c *gin.Context) string {
	name, exists := c.Get("user_name")
	if exists && name.(string) != "" {
		return name.(string)
	}
	// Fallback para email se nome nao estiver disponivel
	return GetUserEmail(c)
}
