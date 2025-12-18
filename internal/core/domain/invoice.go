package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Invoice representa uma fatura/cobrança de uma empresa
type Invoice struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`

	// Dados da fatura
	InvoiceNumber string     `bson:"invoice_number" json:"invoice_number"`
	IssueDate     time.Time  `bson:"issue_date" json:"issue_date"`
	DueDate       time.Time  `bson:"due_date" json:"due_date"`
	PaidAt        *time.Time `bson:"paid_at,omitempty" json:"paid_at,omitempty"`

	// Valores
	Amount      float64 `bson:"amount" json:"amount"`
	Discount    float64 `bson:"discount" json:"discount"`
	Tax         float64 `bson:"tax" json:"tax"`
	TotalAmount float64 `bson:"total_amount" json:"total_amount"`

	// Status
	Status string `bson:"status" json:"status"` // pending, paid, overdue, cancelled

	// Descrição
	Description string `bson:"description,omitempty" json:"description"`
	Notes       string `bson:"notes,omitempty" json:"notes"`

	// PDF da fatura
	PDFURL string `bson:"pdf_url,omitempty" json:"pdf_url"`

	// Método de pagamento
	PaymentMethod string `bson:"payment_method,omitempty" json:"payment_method"` // credit_card, boleto, pix, etc

	// Relacionamentos
	CompanyID primitive.ObjectID `bson:"company_id" json:"company_id"`
	Company   *Company           `bson:"company,omitempty" json:"company,omitempty"`
}

// CollectionName especifica o nome da coleção
func (Invoice) CollectionName() string {
	return "invoices"
}

// IsDeleted verifica se a fatura foi deletada
func (i *Invoice) IsDeleted() bool {
	return i.DeletedAt != nil
}

// IsPaid verifica se a fatura foi paga
func (i *Invoice) IsPaid() bool {
	return i.Status == "paid"
}

// IsOverdue verifica se a fatura está vencida
func (i *Invoice) IsOverdue() bool {
	return time.Now().After(i.DueDate) && i.Status != "paid"
}

// MarkAsPaid marca a fatura como paga
func (i *Invoice) MarkAsPaid() {
	i.Status = "paid"
	now := time.Now()
	i.PaidAt = &now
}
