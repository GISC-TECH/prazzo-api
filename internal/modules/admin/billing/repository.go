package billing

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

type Invoice struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	CompanyID     primitive.ObjectID `bson:"company_id"`
	InvoiceNumber string             `bson:"invoice_number"`
	Amount        float64            `bson:"amount"`
	Tax           float64            `bson:"tax"`
	Total         float64            `bson:"total"`
	Status        string             `bson:"status"`
	Items         []InvoiceItem      `bson:"items"`
	DueDate       time.Time          `bson:"due_date"`
	PaidAt        *time.Time         `bson:"paid_at,omitempty"`
	PaymentMethod string             `bson:"payment_method"`
	Notes         string             `bson:"notes"`
	CreatedAt     time.Time          `bson:"created_at"`
}

func (r *Repository) GetInvoices(ctx context.Context, query InvoiceListQuery) ([]Invoice, int64, error) {
	invoicesCol := r.db.Collection("invoices")
	filter := bson.M{}

	if query.CompanyID != "" {
		companyID, err := primitive.ObjectIDFromHex(query.CompanyID)
		if err == nil {
			filter["company_id"] = companyID
		}
	}
	if query.Status != "" {
		filter["status"] = query.Status
	}
	if query.Month > 0 && query.Year > 0 {
		start := time.Date(query.Year, time.Month(query.Month), 1, 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 1, 0)
		filter["created_at"] = bson.M{"$gte": start, "$lt": end}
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

func (r *Repository) GetInvoiceByID(ctx context.Context, id primitive.ObjectID) (*Invoice, error) {
	invoicesCol := r.db.Collection("invoices")
	var invoice Invoice
	err := invoicesCol.FindOne(ctx, bson.M{"_id": id}).Decode(&invoice)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}
	return &invoice, nil
}

func (r *Repository) GetBillingStats(ctx context.Context) (*BillingStatsResponse, error) {
	invoicesCol := r.db.Collection("invoices")

	// Total invoices
	total, _ := invoicesCol.CountDocuments(ctx, bson.M{})
	paid, _ := invoicesCol.CountDocuments(ctx, bson.M{"status": "paid"})
	pending, _ := invoicesCol.CountDocuments(ctx, bson.M{"status": "pending"})

	// Overdue invoices
	now := time.Now()
	overdue, _ := invoicesCol.CountDocuments(ctx, bson.M{
		"status":   "pending",
		"due_date": bson.M{"$lt": now},
	})

	// Calculate revenues
	paidPipeline := mongo.Pipeline{
		{{"$match", bson.M{"status": "paid"}}},
		{{"$group", bson.M{"_id": nil, "total": bson.M{"$sum": "$total"}}}},
	}
	paidCursor, _ := invoicesCol.Aggregate(ctx, paidPipeline)
	var paidResult struct{ Total float64 `bson:"total"` }
	if paidCursor.Next(ctx) {
		paidCursor.Decode(&paidResult)
	}
	paidCursor.Close(ctx)

	pendingPipeline := mongo.Pipeline{
		{{"$match", bson.M{"status": "pending"}}},
		{{"$group", bson.M{"_id": nil, "total": bson.M{"$sum": "$total"}}}},
	}
	pendingCursor, _ := invoicesCol.Aggregate(ctx, pendingPipeline)
	var pendingResult struct{ Total float64 `bson:"total"` }
	if pendingCursor.Next(ctx) {
		pendingCursor.Decode(&pendingResult)
	}
	pendingCursor.Close(ctx)

	// Monthly revenue (last 6 months)
	sixMonthsAgo := now.AddDate(0, -6, 0)
	monthlyPipeline := mongo.Pipeline{
		{{"$match", bson.M{"created_at": bson.M{"$gte": sixMonthsAgo}, "status": "paid"}}},
		{{"$group", bson.M{
			"_id": bson.M{
				"year":  bson.M{"$year": "$created_at"},
				"month": bson.M{"$month": "$created_at"},
			},
			"revenue": bson.M{"$sum": "$total"},
			"count":   bson.M{"$sum": 1},
		}}},
		{{"$sort", bson.M{"_id.year": 1, "_id.month": 1}}},
	}
	monthlyCursor, _ := invoicesCol.Aggregate(ctx, monthlyPipeline)
	var monthlyRevenue []MonthlyRevenue
	for monthlyCursor.Next(ctx) {
		var result struct {
			ID struct {
				Year  int `bson:"year"`
				Month int `bson:"month"`
			} `bson:"_id"`
			Revenue float64 `bson:"revenue"`
			Count   int64   `bson:"count"`
		}
		if err := monthlyCursor.Decode(&result); err == nil {
			monthStr := time.Month(result.ID.Month).String()[:3]
			monthlyRevenue = append(monthlyRevenue, MonthlyRevenue{
				Month:   monthStr,
				Revenue: result.Revenue,
				Count:   result.Count,
			})
		}
	}
	monthlyCursor.Close(ctx)

	return &BillingStatsResponse{
		TotalInvoices:   total,
		PaidInvoices:    paid,
		PendingInvoices: pending,
		OverdueInvoices: overdue,
		TotalRevenue:    paidResult.Total,
		PendingRevenue:  pendingResult.Total,
		MonthlyRevenue:  monthlyRevenue,
	}, nil
}

func (r *Repository) GetCompanyByID(ctx context.Context, companyID primitive.ObjectID) (*Company, error) {
	companiesCol := r.db.Collection("companies")
	var company Company
	err := companiesCol.FindOne(ctx, bson.M{"_id": companyID, "deleted_at": nil}).Decode(&company)
	if err != nil {
		return nil, err
	}
	return &company, nil
}

type Company struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}
