package units

import "time"

// UnitListQuery represents query parameters for listing units
type UnitListQuery struct {
	CompanyID string `form:"company_id"`
	Status    string `form:"status"`
	Search    string `form:"search"`
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
}

// UnitResponse represents a unit in list view
type UnitResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	CompanyID   string    `json:"company_id"`
	CompanyName string    `json:"company_name"`
	Type        string    `json:"type"`
	Status      string    `json:"status"`
	Address     Address   `json:"address"`
	TasksCount  int64     `json:"tasks_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// UnitDetailResponse represents detailed unit information
type UnitDetailResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	CompanyID   string    `json:"company_id"`
	CompanyName string    `json:"company_name"`
	Type        string    `json:"type"`
	Status      string    `json:"status"`
	Address     Address   `json:"address"`
	Contact     Contact   `json:"contact"`
	TasksCount  int64     `json:"tasks_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateUnitRequest represents request to create a unit
type CreateUnitRequest struct {
	Name      string  `json:"name" binding:"required"`
	Code      string  `json:"code" binding:"required"`
	CompanyID string  `json:"company_id" binding:"required"`
	Type      string  `json:"type" binding:"required"`
	Status    string  `json:"status"`
	Address   Address `json:"address" binding:"required"`
	Contact   Contact `json:"contact"`
}

// UpdateUnitRequest represents request to update a unit
type UpdateUnitRequest struct {
	Name    *string  `json:"name"`
	Code    *string  `json:"code"`
	Type    *string  `json:"type"`
	Status  *string  `json:"status"`
	Address *Address `json:"address"`
	Contact *Contact `json:"contact"`
}

// Address represents unit address
type Address struct {
	Street     string  `json:"street" bson:"street"`
	Number     string  `json:"number" bson:"number"`
	Complement string  `json:"complement" bson:"complement"`
	District   string  `json:"district" bson:"district"`
	City       string  `json:"city" bson:"city"`
	State      string  `json:"state" bson:"state"`
	ZipCode    string  `json:"zip_code" bson:"zip_code"`
	Latitude   float64 `json:"latitude" bson:"latitude"`
	Longitude  float64 `json:"longitude" bson:"longitude"`
}

// Contact represents unit contact information
type Contact struct {
	Name  string `json:"name" bson:"name"`
	Phone string `json:"phone" bson:"phone"`
	Email string `json:"email" bson:"email"`
}
