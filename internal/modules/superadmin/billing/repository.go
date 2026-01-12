package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ============================================
// REPOSITORY
// ============================================

type Repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// ============================================
// ENTITY MODELS
// ============================================

// Plan represents a billing plan in the database
type Plan struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	Name        string             `bson:"name"`
	Description string             `bson:"description"`
	Price       float64            `bson:"price"`
	Currency    string             `bson:"currency"`
	Interval    string             `bson:"interval"`
	Features    []PlanFeature      `bson:"features"`
	Limits      PlanLimits         `bson:"limits"`
	Status      string             `bson:"status"`
	IsPopular   bool               `bson:"is_popular"`
	TrialDays   int                `bson:"trial_days"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
	DeletedAt   *time.Time         `bson:"deleted_at,omitempty"`
}

// Subscription represents a subscription in the database
type Subscription struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty"`
	CompanyID          primitive.ObjectID `bson:"company_id"`
	PlanID             primitive.ObjectID `bson:"plan_id"`
	Status             string             `bson:"status"`
	StartDate          time.Time          `bson:"start_date"`
	EndDate            *time.Time         `bson:"end_date,omitempty"`
	TrialEndDate       *time.Time         `bson:"trial_end_date,omitempty"`
	CurrentPeriodStart time.Time          `bson:"current_period_start"`
	CurrentPeriodEnd   time.Time          `bson:"current_period_end"`
	CanceledAt         *time.Time         `bson:"canceled_at,omitempty"`
	CancelReason       string             `bson:"cancel_reason,omitempty"`
	PaymentMethod      string             `bson:"payment_method"`
	AutoRenew          bool               `bson:"auto_renew"`
	CreatedAt          time.Time          `bson:"created_at"`
	UpdatedAt          time.Time          `bson:"updated_at"`
	DeletedAt          *time.Time         `bson:"deleted_at,omitempty"`
}

// Invoice represents an invoice in the database
type Invoice struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	InvoiceNumber  string             `bson:"invoice_number"`
	CompanyID      primitive.ObjectID `bson:"company_id"`
	SubscriptionID primitive.ObjectID `bson:"subscription_id,omitempty"`
	Amount         float64            `bson:"amount"`
	Tax            float64            `bson:"tax"`
	Total          float64            `bson:"total"`
	Currency       string             `bson:"currency"`
	Status         string             `bson:"status"`
	DueDate        time.Time          `bson:"due_date"`
	PaidAt         *time.Time         `bson:"paid_at,omitempty"`
	Items          []InvoiceItem      `bson:"items"`
	Notes          string             `bson:"notes,omitempty"`
	CreatedAt      time.Time          `bson:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at"`
	DeletedAt      *time.Time         `bson:"deleted_at,omitempty"`
}

// Payment represents a payment in the database
type Payment struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	InvoiceID     primitive.ObjectID `bson:"invoice_id"`
	CompanyID     primitive.ObjectID `bson:"company_id"`
	Amount        float64            `bson:"amount"`
	Currency      string             `bson:"currency"`
	Method        string             `bson:"method"`
	Status        string             `bson:"status"`
	TransactionID string             `bson:"transaction_id,omitempty"`
	FailureReason string             `bson:"failure_reason,omitempty"`
	RefundedAt    *time.Time         `bson:"refunded_at,omitempty"`
	ProcessedAt   *time.Time         `bson:"processed_at,omitempty"`
	CreatedAt     time.Time          `bson:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at"`
	DeletedAt     *time.Time         `bson:"deleted_at,omitempty"`
}

// Company represents a company (for lookups)
type Company struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Name         string             `bson:"name"`
	Plan         string             `bson:"plan"`
	MonthlyPrice float64            `bson:"monthly_price"`
}

// ============================================
// PLANS CRUD
// ============================================

// CreatePlan creates a new billing plan
func (r *Repository) CreatePlan(ctx context.Context, plan *Plan) error {
	plansCol := r.db.Collection("plans")
	plan.CreatedAt = time.Now()
	plan.UpdatedAt = time.Now()
	plan.Status = "active"

	result, err := plansCol.InsertOne(ctx, plan)
	if err != nil {
		return err
	}

	plan.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetPlans retrieves all plans with filtering
func (r *Repository) GetPlans(ctx context.Context, query PlanListQuery) ([]Plan, int64, error) {
	plansCol := r.db.Collection("plans")
	filter := bson.M{"deleted_at": nil}

	if query.Status != "" {
		filter["status"] = query.Status
	}

	total, err := plansCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"price": 1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := plansCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var plans []Plan
	if err := cursor.All(ctx, &plans); err != nil {
		return nil, 0, err
	}

	return plans, total, nil
}

// GetPlanByID retrieves a plan by ID
func (r *Repository) GetPlanByID(ctx context.Context, id primitive.ObjectID) (*Plan, error) {
	plansCol := r.db.Collection("plans")
	var plan Plan
	err := plansCol.FindOne(ctx, bson.M{"_id": id, "deleted_at": nil}).Decode(&plan)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("plan not found")
		}
		return nil, err
	}
	return &plan, nil
}

// UpdatePlan updates an existing plan
func (r *Repository) UpdatePlan(ctx context.Context, id primitive.ObjectID, req UpdatePlanRequest) error {
	plansCol := r.db.Collection("plans")
	update := bson.M{"updated_at": time.Now()}

	if req.Name != nil {
		update["name"] = *req.Name
	}
	if req.Description != nil {
		update["description"] = *req.Description
	}
	if req.Price != nil {
		update["price"] = *req.Price
	}
	if req.Currency != nil {
		update["currency"] = *req.Currency
	}
	if req.Interval != nil {
		update["interval"] = *req.Interval
	}
	if req.Features != nil {
		update["features"] = *req.Features
	}
	if req.Limits != nil {
		update["limits"] = *req.Limits
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.IsPopular != nil {
		update["is_popular"] = *req.IsPopular
	}
	if req.TrialDays != nil {
		update["trial_days"] = *req.TrialDays
	}

	result, err := plansCol.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": nil}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("plan not found")
	}
	return nil
}

// DeletePlan soft deletes a plan
func (r *Repository) DeletePlan(ctx context.Context, id primitive.ObjectID) error {
	plansCol := r.db.Collection("plans")
	now := time.Now()
	result, err := plansCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": bson.M{"deleted_at": now, "updated_at": now}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("plan not found")
	}
	return nil
}

// ============================================
// SUBSCRIPTIONS CRUD
// ============================================

// CreateSubscription creates a new subscription
func (r *Repository) CreateSubscription(ctx context.Context, sub *Subscription) error {
	subsCol := r.db.Collection("subscriptions")
	sub.CreatedAt = time.Now()
	sub.UpdatedAt = time.Now()

	result, err := subsCol.InsertOne(ctx, sub)
	if err != nil {
		return err
	}

	sub.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetSubscriptions retrieves subscriptions with filtering
func (r *Repository) GetSubscriptions(ctx context.Context, query SubscriptionListQuery) ([]Subscription, int64, error) {
	subsCol := r.db.Collection("subscriptions")
	filter := bson.M{"deleted_at": nil}

	if query.CompanyID != "" {
		companyID, err := primitive.ObjectIDFromHex(query.CompanyID)
		if err == nil {
			filter["company_id"] = companyID
		}
	}
	if query.PlanID != "" {
		planID, err := primitive.ObjectIDFromHex(query.PlanID)
		if err == nil {
			filter["plan_id"] = planID
		}
	}
	if query.Status != "" {
		filter["status"] = query.Status
	}

	total, err := subsCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := subsCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var subs []Subscription
	if err := cursor.All(ctx, &subs); err != nil {
		return nil, 0, err
	}

	return subs, total, nil
}

// GetSubscriptionByID retrieves a subscription by ID
func (r *Repository) GetSubscriptionByID(ctx context.Context, id primitive.ObjectID) (*Subscription, error) {
	subsCol := r.db.Collection("subscriptions")
	var sub Subscription
	err := subsCol.FindOne(ctx, bson.M{"_id": id, "deleted_at": nil}).Decode(&sub)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("subscription not found")
		}
		return nil, err
	}
	return &sub, nil
}

// GetSubscriptionByCompanyID retrieves active subscription for a company
func (r *Repository) GetSubscriptionByCompanyID(ctx context.Context, companyID primitive.ObjectID) (*Subscription, error) {
	subsCol := r.db.Collection("subscriptions")
	var sub Subscription
	err := subsCol.FindOne(ctx, bson.M{
		"company_id": companyID,
		"status":     bson.M{"$in": []string{"active", "trialing"}},
		"deleted_at": nil,
	}).Decode(&sub)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("subscription not found")
		}
		return nil, err
	}
	return &sub, nil
}

// UpdateSubscription updates an existing subscription
func (r *Repository) UpdateSubscription(ctx context.Context, id primitive.ObjectID, req UpdateSubscriptionRequest) error {
	subsCol := r.db.Collection("subscriptions")
	update := bson.M{"updated_at": time.Now()}

	if req.PlanID != nil {
		planID, err := primitive.ObjectIDFromHex(*req.PlanID)
		if err == nil {
			update["plan_id"] = planID
		}
	}
	if req.PaymentMethod != nil {
		update["payment_method"] = *req.PaymentMethod
	}
	if req.AutoRenew != nil {
		update["auto_renew"] = *req.AutoRenew
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}

	result, err := subsCol.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": nil}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("subscription not found")
	}
	return nil
}

// CancelSubscription cancels a subscription
func (r *Repository) CancelSubscription(ctx context.Context, id primitive.ObjectID, reason string, immediate bool) error {
	subsCol := r.db.Collection("subscriptions")
	now := time.Now()

	update := bson.M{
		"updated_at":    now,
		"canceled_at":   now,
		"cancel_reason": reason,
	}

	if immediate {
		update["status"] = "canceled"
		update["end_date"] = now
	} else {
		update["status"] = "canceled"
		// End date stays as current_period_end
	}

	result, err := subsCol.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": nil}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("subscription not found")
	}
	return nil
}

// CountActiveSubscriptions counts active subscriptions
func (r *Repository) CountActiveSubscriptions(ctx context.Context) (int64, error) {
	subsCol := r.db.Collection("subscriptions")
	return subsCol.CountDocuments(ctx, bson.M{
		"status":     bson.M{"$in": []string{"active", "trialing"}},
		"deleted_at": nil,
	})
}

// CountCanceledSubscriptionsLastMonth counts subscriptions canceled in the last month
func (r *Repository) CountCanceledSubscriptionsLastMonth(ctx context.Context) (int64, error) {
	subsCol := r.db.Collection("subscriptions")
	lastMonth := time.Now().AddDate(0, -1, 0)
	return subsCol.CountDocuments(ctx, bson.M{
		"status":      "canceled",
		"canceled_at": bson.M{"$gte": lastMonth},
		"deleted_at":  nil,
	})
}

// ============================================
// INVOICES CRUD
// ============================================

// CreateInvoice creates a new invoice
func (r *Repository) CreateInvoice(ctx context.Context, invoice *Invoice) error {
	invoicesCol := r.db.Collection("invoices")
	invoice.CreatedAt = time.Now()
	invoice.UpdatedAt = time.Now()

	// Generate invoice number
	count, _ := invoicesCol.CountDocuments(ctx, bson.M{})
	invoice.InvoiceNumber = fmt.Sprintf("INV-%d-%06d", time.Now().Year(), count+1)

	result, err := invoicesCol.InsertOne(ctx, invoice)
	if err != nil {
		return err
	}

	invoice.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetInvoices retrieves invoices with filtering
func (r *Repository) GetInvoices(ctx context.Context, query InvoiceListQuery) ([]Invoice, int64, error) {
	invoicesCol := r.db.Collection("invoices")
	filter := bson.M{"deleted_at": nil}

	if query.CompanyID != "" {
		companyID, err := primitive.ObjectIDFromHex(query.CompanyID)
		if err == nil {
			filter["company_id"] = companyID
		}
	}
	if query.SubscriptionID != "" {
		subID, err := primitive.ObjectIDFromHex(query.SubscriptionID)
		if err == nil {
			filter["subscription_id"] = subID
		}
	}
	if query.Status != "" {
		filter["status"] = query.Status
	}
	if query.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", query.StartDate)
		if err == nil {
			if filter["created_at"] == nil {
				filter["created_at"] = bson.M{}
			}
			filter["created_at"].(bson.M)["$gte"] = startDate
		}
	}
	if query.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", query.EndDate)
		if err == nil {
			if filter["created_at"] == nil {
				filter["created_at"] = bson.M{}
			}
			filter["created_at"].(bson.M)["$lte"] = endDate.Add(24 * time.Hour)
		}
	}

	total, err := invoicesCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := invoicesCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var invoices []Invoice
	if err := cursor.All(ctx, &invoices); err != nil {
		return nil, 0, err
	}

	return invoices, total, nil
}

// GetInvoiceByID retrieves an invoice by ID
func (r *Repository) GetInvoiceByID(ctx context.Context, id primitive.ObjectID) (*Invoice, error) {
	invoicesCol := r.db.Collection("invoices")
	var invoice Invoice
	err := invoicesCol.FindOne(ctx, bson.M{"_id": id, "deleted_at": nil}).Decode(&invoice)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}
	return &invoice, nil
}

// UpdateInvoiceStatus updates an invoice status
func (r *Repository) UpdateInvoiceStatus(ctx context.Context, id primitive.ObjectID, status string, paidAt *time.Time) error {
	invoicesCol := r.db.Collection("invoices")
	update := bson.M{
		"status":     status,
		"updated_at": time.Now(),
	}
	if paidAt != nil {
		update["paid_at"] = paidAt
	}

	result, err := invoicesCol.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": nil}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("invoice not found")
	}
	return nil
}

// CountPendingInvoices counts pending invoices
func (r *Repository) CountPendingInvoices(ctx context.Context) (int64, error) {
	invoicesCol := r.db.Collection("invoices")
	return invoicesCol.CountDocuments(ctx, bson.M{
		"status":     "pending",
		"deleted_at": nil,
	})
}

// CountOverdueInvoices counts overdue invoices
func (r *Repository) CountOverdueInvoices(ctx context.Context) (int64, error) {
	invoicesCol := r.db.Collection("invoices")
	return invoicesCol.CountDocuments(ctx, bson.M{
		"status":     "overdue",
		"deleted_at": nil,
	})
}

// GetTotalPaidAmount returns total amount of paid invoices
func (r *Repository) GetTotalPaidAmount(ctx context.Context) (float64, error) {
	invoicesCol := r.db.Collection("invoices")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status": "paid", "deleted_at": nil}}},
		{{Key: "$group", Value: bson.M{
			"_id":   nil,
			"total": bson.M{"$sum": "$total"},
		}}},
	}

	cursor, err := invoicesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	if cursor.Next(ctx) {
		var result struct {
			Total float64 `bson:"total"`
		}
		if err := cursor.Decode(&result); err != nil {
			return 0, err
		}
		return result.Total, nil
	}

	return 0, nil
}

// ============================================
// PAYMENTS CRUD
// ============================================

// CreatePayment creates a new payment
func (r *Repository) CreatePayment(ctx context.Context, payment *Payment) error {
	paymentsCol := r.db.Collection("payments")
	payment.CreatedAt = time.Now()
	payment.UpdatedAt = time.Now()

	result, err := paymentsCol.InsertOne(ctx, payment)
	if err != nil {
		return err
	}

	payment.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetPayments retrieves payments with filtering
func (r *Repository) GetPayments(ctx context.Context, query PaymentListQuery) ([]Payment, int64, error) {
	paymentsCol := r.db.Collection("payments")
	filter := bson.M{"deleted_at": nil}

	if query.CompanyID != "" {
		companyID, err := primitive.ObjectIDFromHex(query.CompanyID)
		if err == nil {
			filter["company_id"] = companyID
		}
	}
	if query.InvoiceID != "" {
		invoiceID, err := primitive.ObjectIDFromHex(query.InvoiceID)
		if err == nil {
			filter["invoice_id"] = invoiceID
		}
	}
	if query.Status != "" {
		filter["status"] = query.Status
	}
	if query.Method != "" {
		filter["method"] = query.Method
	}
	if query.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", query.StartDate)
		if err == nil {
			if filter["created_at"] == nil {
				filter["created_at"] = bson.M{}
			}
			filter["created_at"].(bson.M)["$gte"] = startDate
		}
	}
	if query.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", query.EndDate)
		if err == nil {
			if filter["created_at"] == nil {
				filter["created_at"] = bson.M{}
			}
			filter["created_at"].(bson.M)["$lte"] = endDate.Add(24 * time.Hour)
		}
	}

	total, err := paymentsCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	skip := (query.Page - 1) * query.Limit

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64(skip)).
		SetLimit(int64(query.Limit))

	cursor, err := paymentsCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var payments []Payment
	if err := cursor.All(ctx, &payments); err != nil {
		return nil, 0, err
	}

	return payments, total, nil
}

// GetPaymentByID retrieves a payment by ID
func (r *Repository) GetPaymentByID(ctx context.Context, id primitive.ObjectID) (*Payment, error) {
	paymentsCol := r.db.Collection("payments")
	var payment Payment
	err := paymentsCol.FindOne(ctx, bson.M{"_id": id, "deleted_at": nil}).Decode(&payment)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}
	return &payment, nil
}

// UpdatePaymentStatus updates a payment status
func (r *Repository) UpdatePaymentStatus(ctx context.Context, id primitive.ObjectID, status string, processedAt *time.Time) error {
	paymentsCol := r.db.Collection("payments")
	update := bson.M{
		"status":     status,
		"updated_at": time.Now(),
	}
	if processedAt != nil {
		update["processed_at"] = processedAt
	}

	result, err := paymentsCol.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": nil}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("payment not found")
	}
	return nil
}

// ============================================
// BILLING STATS & ANALYTICS
// ============================================

// CalculateMRR calculates total Monthly Recurring Revenue from subscriptions
func (r *Repository) CalculateMRR(ctx context.Context) (float64, error) {
	subsCol := r.db.Collection("subscriptions")
	plansCol := r.db.Collection("plans")

	// Get all active subscriptions
	cursor, err := subsCol.Find(ctx, bson.M{
		"status":     bson.M{"$in": []string{"active", "trialing"}},
		"deleted_at": nil,
	})
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var totalMRR float64
	for cursor.Next(ctx) {
		var sub Subscription
		if err := cursor.Decode(&sub); err != nil {
			continue
		}

		// Get plan price
		var plan Plan
		if err := plansCol.FindOne(ctx, bson.M{"_id": sub.PlanID}).Decode(&plan); err != nil {
			continue
		}

		// Convert yearly to monthly
		if plan.Interval == "yearly" {
			totalMRR += plan.Price / 12
		} else {
			totalMRR += plan.Price
		}
	}

	return totalMRR, nil
}

// GetRevenueByPlan returns revenue grouped by plan
func (r *Repository) GetRevenueByPlan(ctx context.Context) ([]PlanRevenue, error) {
	invoicesCol := r.db.Collection("invoices")
	subsCol := r.db.Collection("subscriptions")
	plansCol := r.db.Collection("plans")

	// Get paid invoices grouped by subscription
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status": "paid", "deleted_at": nil}}},
		{{Key: "$group", Value: bson.M{
			"_id":     "$subscription_id",
			"revenue": bson.M{"$sum": "$total"},
			"count":   bson.M{"$sum": 1},
		}}},
	}

	cursor, err := invoicesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	planRevenues := make(map[string]*PlanRevenue)

	for cursor.Next(ctx) {
		var result struct {
			SubID   primitive.ObjectID `bson:"_id"`
			Revenue float64            `bson:"revenue"`
			Count   int64              `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}

		// Get subscription to find plan
		var sub Subscription
		if err := subsCol.FindOne(ctx, bson.M{"_id": result.SubID}).Decode(&sub); err != nil {
			continue
		}

		// Get plan name
		var plan Plan
		if err := plansCol.FindOne(ctx, bson.M{"_id": sub.PlanID}).Decode(&plan); err != nil {
			continue
		}

		if planRevenues[plan.Name] == nil {
			planRevenues[plan.Name] = &PlanRevenue{
				Plan:      plan.Name,
				Revenue:   0,
				Companies: 0,
			}
		}
		planRevenues[plan.Name].Revenue += result.Revenue
		planRevenues[plan.Name].Companies++
	}

	var results []PlanRevenue
	for _, pr := range planRevenues {
		results = append(results, *pr)
	}

	return results, nil
}

// GetRevenueByMonth returns revenue for last 6 months
func (r *Repository) GetRevenueByMonth(ctx context.Context) ([]MonthlyRevenue, error) {
	invoicesCol := r.db.Collection("invoices")

	sixMonthsAgo := time.Now().AddDate(0, -6, 0)

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"status":     "paid",
			"paid_at":    bson.M{"$gte": sixMonthsAgo},
			"deleted_at": nil,
		}}},
		{{Key: "$group", Value: bson.M{
			"_id": bson.M{
				"year":  bson.M{"$year": "$paid_at"},
				"month": bson.M{"$month": "$paid_at"},
			},
			"revenue": bson.M{"$sum": "$total"},
		}}},
		{{Key: "$sort", Value: bson.M{"_id.year": 1, "_id.month": 1}}},
	}

	cursor, err := invoicesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	months := []string{"", "Jan", "Fev", "Mar", "Abr", "Mai", "Jun", "Jul", "Ago", "Set", "Out", "Nov", "Dez"}

	var results []MonthlyRevenue
	for cursor.Next(ctx) {
		var result struct {
			ID struct {
				Year  int `bson:"year"`
				Month int `bson:"month"`
			} `bson:"_id"`
			Revenue float64 `bson:"revenue"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		results = append(results, MonthlyRevenue{
			Month:   months[result.ID.Month],
			Revenue: result.Revenue,
		})
	}

	return results, nil
}

// GetTopPayingCompanies returns top 10 paying companies
func (r *Repository) GetTopPayingCompanies(ctx context.Context) ([]TopPayingCompany, error) {
	invoicesCol := r.db.Collection("invoices")
	companiesCol := r.db.Collection("companies")
	plansCol := r.db.Collection("plans")
	subsCol := r.db.Collection("subscriptions")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status": "paid", "deleted_at": nil}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$company_id",
			"total": bson.M{"$sum": "$total"},
		}}},
		{{Key: "$sort", Value: bson.M{"total": -1}}},
		{{Key: "$limit", Value: 10}},
	}

	cursor, err := invoicesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []TopPayingCompany
	for cursor.Next(ctx) {
		var result struct {
			CompanyID primitive.ObjectID `bson:"_id"`
			Total     float64            `bson:"total"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}

		// Get company details
		var company Company
		if err := companiesCol.FindOne(ctx, bson.M{"_id": result.CompanyID}).Decode(&company); err != nil {
			continue
		}

		// Get subscription and plan
		var sub Subscription
		planName := "N/A"
		var subscribedAt time.Time
		if err := subsCol.FindOne(ctx, bson.M{"company_id": result.CompanyID}).Decode(&sub); err == nil {
			subscribedAt = sub.StartDate
			var plan Plan
			if err := plansCol.FindOne(ctx, bson.M{"_id": sub.PlanID}).Decode(&plan); err == nil {
				planName = plan.Name
			}
		}

		results = append(results, TopPayingCompany{
			CompanyID:    result.CompanyID.Hex(),
			CompanyName:  company.Name,
			Plan:         planName,
			MonthlyPrice: result.Total,
			SubscribedAt: subscribedAt,
		})
	}

	return results, nil
}

// GetRevenueByPaymentMethod returns revenue grouped by payment method
func (r *Repository) GetRevenueByPaymentMethod(ctx context.Context) ([]PaymentMethodStat, error) {
	paymentsCol := r.db.Collection("payments")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status": "completed", "deleted_at": nil}}},
		{{Key: "$group", Value: bson.M{
			"_id":    "$method",
			"amount": bson.M{"$sum": "$amount"},
			"count":  bson.M{"$sum": 1},
		}}},
	}

	cursor, err := paymentsCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []PaymentMethodStat
	var totalAmount float64

	for cursor.Next(ctx) {
		var result struct {
			Method string  `bson:"_id"`
			Amount float64 `bson:"amount"`
			Count  int64   `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		totalAmount += result.Amount
		results = append(results, PaymentMethodStat{
			Method: result.Method,
			Amount: result.Amount,
			Count:  result.Count,
		})
	}

	// Calculate percentages
	for i := range results {
		if totalAmount > 0 {
			results[i].Percent = (results[i].Amount / totalAmount) * 100
		}
	}

	return results, nil
}

// ============================================
// HELPER METHODS
// ============================================

// GetCompanyByID retrieves a company by ID
func (r *Repository) GetCompanyByID(ctx context.Context, companyID primitive.ObjectID) (*Company, error) {
	companiesCol := r.db.Collection("companies")
	var company Company
	err := companiesCol.FindOne(ctx, bson.M{"_id": companyID, "deleted_at": nil}).Decode(&company)
	if err != nil {
		return nil, err
	}
	return &company, nil
}

// GetAverageInvoiceAmount returns average invoice amount
func (r *Repository) GetAverageInvoiceAmount(ctx context.Context) (float64, error) {
	invoicesCol := r.db.Collection("invoices")

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status": "paid", "deleted_at": nil}}},
		{{Key: "$group", Value: bson.M{
			"_id": nil,
			"avg": bson.M{"$avg": "$total"},
		}}},
	}

	cursor, err := invoicesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	if cursor.Next(ctx) {
		var result struct {
			Avg float64 `bson:"avg"`
		}
		if err := cursor.Decode(&result); err != nil {
			return 0, err
		}
		return result.Avg, nil
	}

	return 0, nil
}

// CountCompletedPayments counts completed payments
func (r *Repository) CountCompletedPayments(ctx context.Context) (int64, error) {
	paymentsCol := r.db.Collection("payments")
	return paymentsCol.CountDocuments(ctx, bson.M{
		"status":     "completed",
		"deleted_at": nil,
	})
}

// CountPaidInvoices counts paid invoices
func (r *Repository) CountPaidInvoices(ctx context.Context) (int64, error) {
	invoicesCol := r.db.Collection("invoices")
	return invoicesCol.CountDocuments(ctx, bson.M{
		"status":     "paid",
		"deleted_at": nil,
	})
}
