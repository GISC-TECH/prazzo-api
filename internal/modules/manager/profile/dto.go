package profile

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ProfileResponse representa o perfil do gestor
type ProfileResponse struct {
	ID          primitive.ObjectID `json:"id"`
	Name        string             `json:"name"`
	Email       string             `json:"email"`
	Phone       string             `json:"phone,omitempty"`
	Avatar      string             `json:"avatar,omitempty"`
	Role        string             `json:"role"`
	Status      string             `json:"status"`
	CompanyID   primitive.ObjectID `json:"company_id"`
	CompanyName string             `json:"company_name,omitempty"`
	UnitID      primitive.ObjectID `json:"unit_id,omitempty"`
	UnitName    string             `json:"unit_name,omitempty"`
	LastLoginAt *time.Time         `json:"last_login_at,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
}

// UpdateProfileRequest representa o request para atualizar perfil
type UpdateProfileRequest struct {
	Name   string `json:"name" binding:"omitempty,min=3"`
	Phone  string `json:"phone"`
	Avatar string `json:"avatar"`
}

// ChangePasswordRequest representa o request para trocar senha
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,min=6"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
	ConfirmPassword string `json:"confirm_password" binding:"required,min=6"`
}

// SettingsResponse representa configurações do gestor
type SettingsResponse struct {
	Notifications struct {
		Email bool `json:"email"`
		Push  bool `json:"push"`
		SMS   bool `json:"sms"`
	} `json:"notifications"`
	Language string `json:"language"`
	Timezone string `json:"timezone"`
	Theme    string `json:"theme"`
}

// UpdateSettingsRequest representa o request para atualizar configurações
type UpdateSettingsRequest struct {
	NotificationsEmail bool   `json:"notifications_email"`
	NotificationsPush  bool   `json:"notifications_push"`
	NotificationsSMS   bool   `json:"notifications_sms"`
	Language           string `json:"language"`
	Timezone           string `json:"timezone"`
	Theme              string `json:"theme"`
}
