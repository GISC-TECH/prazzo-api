package profile

import "go.mongodb.org/mongo-driver/bson/primitive"

// ProfileResponse representa os dados do perfil do colaborador
type ProfileResponse struct {
	ID          primitive.ObjectID `json:"id"`
	Name        string             `json:"name"`
	Email       string             `json:"email"`
	Phone       string             `json:"phone"`
	Avatar      string             `json:"avatar,omitempty"`
	Role        string             `json:"role"`
	Status      string             `json:"status"`
	CompanyID   primitive.ObjectID `json:"company_id"`
	UnitID      primitive.ObjectID `json:"unit_id"`
	UnitName    string             `json:"unit_name,omitempty"`
	IsGuest     bool               `json:"is_guest"`
	LastLoginAt interface{}        `json:"last_login_at,omitempty"`
	CreatedAt   interface{}        `json:"created_at"`
}

// UpdateProfileRequest representa o request de atualização de perfil
type UpdateProfileRequest struct {
	Name   string `json:"name" binding:"omitempty,min=3"`
	Phone  string `json:"phone" binding:"omitempty"`
	Avatar string `json:"avatar" binding:"omitempty"`
}

// ChangePINRequest representa o request de troca de PIN
type ChangePINRequest struct {
	CurrentPIN string `json:"current_pin" binding:"required,len=6"`
	NewPIN     string `json:"new_pin" binding:"required,len=6"`
}
