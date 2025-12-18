package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PasswordResetToken representa um token de redefinição de senha
type PasswordResetToken struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	User      *User              `bson:"user,omitempty" json:"user,omitempty"`
	Token     string             `bson:"token" json:"-"`
	ExpiresAt time.Time          `bson:"expires_at" json:"expires_at"`
	UsedAt    *time.Time         `bson:"used_at,omitempty" json:"used_at,omitempty"`
}

// CollectionName especifica o nome da coleção
func (PasswordResetToken) CollectionName() string {
	return "password_reset_tokens"
}

// IsDeleted verifica se o token foi deletado
func (prt *PasswordResetToken) IsDeleted() bool {
	return prt.DeletedAt != nil
}

// IsExpired verifica se o token expirou
func (p *PasswordResetToken) IsExpired() bool {
	return time.Now().After(p.ExpiresAt)
}

// IsUsed verifica se o token já foi usado
func (p *PasswordResetToken) IsUsed() bool {
	return p.UsedAt != nil
}

// IsValid verifica se o token é válido (não expirado e não usado)
func (p *PasswordResetToken) IsValid() bool {
	return !p.IsExpired() && !p.IsUsed()
}
