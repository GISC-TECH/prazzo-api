package auth

import "go.mongodb.org/mongo-driver/bson/primitive"

// PINLoginRequest representa o request de login com PIN
type PINLoginRequest struct {
	UnitID primitive.ObjectID `json:"unit_id" binding:"required"`
	Email  string             `json:"email" binding:"required,email"`
	PIN    string             `json:"pin" binding:"required,len=6"`
}

// GuestLoginRequest representa o request de login modo visitante
type GuestLoginRequest struct {
	UnitID primitive.ObjectID `json:"unit_id" binding:"required"`
	Name   string             `json:"name" binding:"required,min=3"`
}

// RegisterRequest representa o request de auto-cadastro
type RegisterRequest struct {
	UnitID primitive.ObjectID `json:"unit_id" binding:"required"`
	Name   string             `json:"name" binding:"required,min=3"`
	Email  string             `json:"email" binding:"required,email"`
	Phone  string             `json:"phone" binding:"required"`
	PIN    string             `json:"pin" binding:"required,len=6"`
}

// ForgotPINRequest representa o request para solicitar reset de PIN
type ForgotPINRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// VerifyPINTokenRequest representa o request para verificar token de reset
type VerifyPINTokenRequest struct {
	Token string `json:"token" binding:"required"`
}

// ResetPINRequest representa o request para redefinir PIN
type ResetPINRequest struct {
	Token  string `json:"token" binding:"required"`
	NewPIN string `json:"new_pin" binding:"required,len=6"`
}

// LoginResponse representa a resposta de login
type LoginResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// UnitResponse representa a resposta de uma unidade
type UnitResponse struct {
	ID     primitive.ObjectID `json:"id"`
	Name   string             `json:"name"`
	Code   string             `json:"code"`
	Status string             `json:"status"`
}

// UserResponse representa a resposta de um usuário
type UserResponse struct {
	ID     primitive.ObjectID `json:"id"`
	Name   string             `json:"name"`
	Email  string             `json:"email"`
	Role   string             `json:"role"`
	Status string             `json:"status"`
	Avatar string             `json:"avatar,omitempty"`
}
