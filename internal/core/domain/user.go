package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User representa um usuário do sistema
type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Dados básicos
	Name     string `bson:"name" json:"name"`
	Email    string `bson:"email" json:"email"`
	Password string `bson:"password" json:"-"`
	Phone    string `bson:"phone,omitempty" json:"phone,omitempty"`
	Avatar   string `bson:"avatar,omitempty" json:"avatar,omitempty"`

	// PIN para acesso mobile (apenas employees)
	PIN string `bson:"pin,omitempty" json:"-"`

	// Role e status
	Role   string `bson:"role" json:"role"`     // employee, manager, gestor, superadmin
	Status string `bson:"status" json:"status"` // active, inactive, suspended

	// Relacionamentos (usando ObjectID)
	CompanyID primitive.ObjectID `bson:"company_id" json:"company_id"`
	UnitID    primitive.ObjectID `bson:"unit_id,omitempty" json:"unit_id,omitempty"`

	// Metadata
	LastLoginAt *time.Time `bson:"last_login_at,omitempty" json:"last_login_at,omitempty"`
	IsGuest     bool       `bson:"is_guest" json:"is_guest"`
}

// CollectionName retorna o nome da collection
func (User) CollectionName() string {
	return "users"
}

// IsEmployee verifica se o usuário é um colaborador
func (u *User) IsEmployee() bool {
	return u.Role == "employee"
}

// IsManager verifica se o usuário é um gestor
func (u *User) IsManager() bool {
	return u.Role == "manager"
}

// IsGestor verifica se o usuário é um gestor (admin da empresa)
func (u *User) IsGestor() bool {
	return u.Role == "gestor"
}

// IsAdmin é um alias para IsGestor (retrocompatibilidade)
// Deprecated: use IsGestor instead
func (u *User) IsAdmin() bool {
	return u.IsGestor()
}

// IsActive verifica se o usuário está ativo
func (u *User) IsActive() bool {
	return u.Status == "active"
}

// IsDeleted verifica se o usuário foi deletado (soft delete)
func (u *User) IsDeleted() bool {
	return u.DeletedAt != nil
}

// IsSuperAdmin verifica se o usuário é um super administrador (admin SaaS)
func (u *User) IsSuperAdmin() bool {
	return u.Role == "superadmin"
}
