package webhooks

import (
	"strings"

	"prazzo-api/internal/shared/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// APIKeyAuthMiddleware authenticates requests using API keys
// It can be used as an alternative to JWT authentication for programmatic access
func APIKeyAuthMiddleware(db *mongo.Database) gin.HandlerFunc {
	repo := NewRepository(db)
	service := NewService(repo)

	return func(c *gin.Context) {
		// Check for API key in header
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			// Also check Authorization header with ApiKey scheme
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "ApiKey ") {
				apiKey = strings.TrimPrefix(authHeader, "ApiKey ")
			}
		}

		if apiKey == "" {
			utils.SendUnauthorized(c, "API key required")
			c.Abort()
			return
		}

		// Validate API key
		key, err := service.ValidateAPIKey(c.Request.Context(), apiKey)
		if err != nil {
			utils.SendUnauthorized(c, "Invalid or expired API key")
			c.Abort()
			return
		}

		// Set context values for downstream handlers
		c.Set("api_key_id", key.ID.Hex())
		c.Set("company_id", key.CompanyID.Hex())
		c.Set("api_key_permissions", key.Permissions)
		c.Set("auth_type", "api_key")

		c.Next()
	}
}

// RequirePermission middleware checks if the API key has a specific permission
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip if not API key auth
		authType, exists := c.Get("auth_type")
		if !exists || authType != "api_key" {
			c.Next()
			return
		}

		permissions, exists := c.Get("api_key_permissions")
		if !exists {
			utils.SendForbidden(c, "No permissions found")
			c.Abort()
			return
		}

		perms, ok := permissions.([]string)
		if !ok {
			utils.SendForbidden(c, "Invalid permissions")
			c.Abort()
			return
		}

		// Check if permission exists
		hasPermission := false
		for _, p := range perms {
			if p == permission {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			utils.SendForbidden(c, "Insufficient permissions: "+permission+" required")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission middleware checks if the API key has any of the specified permissions
func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip if not API key auth
		authType, exists := c.Get("auth_type")
		if !exists || authType != "api_key" {
			c.Next()
			return
		}

		keyPerms, exists := c.Get("api_key_permissions")
		if !exists {
			utils.SendForbidden(c, "No permissions found")
			c.Abort()
			return
		}

		perms, ok := keyPerms.([]string)
		if !ok {
			utils.SendForbidden(c, "Invalid permissions")
			c.Abort()
			return
		}

		// Check if any permission matches
		hasPermission := false
		for _, required := range permissions {
			for _, p := range perms {
				if p == required {
					hasPermission = true
					break
				}
			}
			if hasPermission {
				break
			}
		}

		if !hasPermission {
			utils.SendForbidden(c, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetAPIKeyPermissions returns the permissions from context
func GetAPIKeyPermissions(c *gin.Context) []string {
	perms, exists := c.Get("api_key_permissions")
	if !exists {
		return nil
	}
	if p, ok := perms.([]string); ok {
		return p
	}
	return nil
}

// IsAPIKeyAuth checks if the request is authenticated via API key
func IsAPIKeyAuth(c *gin.Context) bool {
	authType, exists := c.Get("auth_type")
	return exists && authType == "api_key"
}

// HasPermission checks if the current API key has a specific permission
func HasPermission(c *gin.Context, permission string) bool {
	perms := GetAPIKeyPermissions(c)
	if perms == nil {
		return false
	}
	for _, p := range perms {
		if p == permission {
			return true
		}
	}
	return false
}
