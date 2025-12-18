package employee

import (
	"prazzo-api/internal/modules/employee/auth"
	"prazzo-api/internal/modules/employee/profile"
	"prazzo-api/internal/modules/employee/tasks"
	"prazzo-api/pkg/config"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// RegisterRoutes registra todas as rotas do módulo Employee
func RegisterRoutes(r *gin.RouterGroup, db *mongo.Database, cfg *config.Config) {
	// Criar grupo employee para as rotas
	employee := r.Group("/employee")

	// Registrar sub-módulos
	auth.RegisterRoutes(r, db, cfg)      // Auth fica no root (login, register, etc)
	tasks.RegisterRoutes(employee, db)   // /employee/tasks, /employee/history
	profile.RegisterRoutes(employee, db) // /employee/profile
}
