package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UnitAddress representa o endereço de uma unidade
type UnitAddress struct {
	Street       string  `bson:"street,omitempty" json:"street,omitempty"`
	Number       string  `bson:"number,omitempty" json:"number,omitempty"`
	Complement   string  `bson:"complement,omitempty" json:"complement,omitempty"`
	Neighborhood string  `bson:"neighborhood,omitempty" json:"neighborhood,omitempty"`
	District     string  `bson:"district,omitempty" json:"district,omitempty"`
	City         string  `bson:"city,omitempty" json:"city,omitempty"`
	State        string  `bson:"state,omitempty" json:"state,omitempty"`
	ZipCode      string  `bson:"zip_code,omitempty" json:"zip_code,omitempty"`
	Latitude     float64 `bson:"latitude,omitempty" json:"latitude,omitempty"`
	Longitude    float64 `bson:"longitude,omitempty" json:"longitude,omitempty"`
}

// UnitContact representa o contato de uma unidade
type UnitContact struct {
	Name  string `bson:"name,omitempty" json:"name,omitempty"`
	Email string `bson:"email,omitempty" json:"email,omitempty"`
	Phone string `bson:"phone,omitempty" json:"phone,omitempty"`
}

// Unit representa uma unidade/filial de uma empresa
type Unit struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Dados da unidade
	Name  string `bson:"name" json:"name"`
	Code  string `bson:"code,omitempty" json:"code"`
	Email string `bson:"email,omitempty" json:"email"`
	Phone string `bson:"phone,omitempty" json:"phone"`

	// Endereço (embedded document)
	Address *UnitAddress `bson:"address,omitempty" json:"address,omitempty"`

	// Contato (embedded document)
	Contact *UnitContact `bson:"contact,omitempty" json:"contact,omitempty"`

	// Status
	Status string `bson:"status" json:"status"` // active, inactive

	// Relacionamentos
	CompanyID primitive.ObjectID `bson:"company_id" json:"company_id"`
	Company   *Company           `bson:"company,omitempty" json:"company,omitempty"`

	Users []User `bson:"users,omitempty" json:"users,omitempty"`
	Tasks []Task `bson:"tasks,omitempty" json:"tasks,omitempty"`
}

// CollectionName especifica o nome da coleção
func (Unit) CollectionName() string {
	return "units"
}

// IsDeleted verifica se a unidade foi deletada
func (u *Unit) IsDeleted() bool {
	return u.DeletedAt != nil
}

// IsActive verifica se a unidade está ativa
func (u *Unit) IsActive() bool {
	return u.Status == "active"
}
