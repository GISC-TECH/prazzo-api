package billing

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// CalculateMRR calculates total Monthly Recurring Revenue
func (r *Repository) CalculateMRR(ctx context.Context) (float64, error) {
	companiesCol := r.db.Collection("companies")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{
			"deleted_at": nil,
			"status":     "active",
		}}},
		{{"$group", bson.M{
			"_id":   nil,
			"total": bson.M{"$sum": "$monthly_price"},
		}}},
	}

	cursor, err := companiesCol.Aggregate(ctx, pipeline)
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

// CountActiveSubscriptions counts active company subscriptions
func (r *Repository) CountActiveSubscriptions(ctx context.Context) (int64, error) {
	companiesCol := r.db.Collection("companies")
	return companiesCol.CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"status":     "active",
	})
}

// GetRevenueByPlan returns revenue grouped by plan
func (r *Repository) GetRevenueByPlan(ctx context.Context) ([]PlanRevenue, error) {
	companiesCol := r.db.Collection("companies")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil, "status": "active"}}},
		{{"$group", bson.M{
			"_id":       "$plan",
			"revenue":   bson.M{"$sum": "$monthly_price"},
			"companies": bson.M{"$sum": 1},
		}}},
		{{"$sort", bson.M{"revenue": -1}}},
	}

	cursor, err := companiesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []PlanRevenue
	for cursor.Next(ctx) {
		var result struct {
			Plan      string  `bson:"_id"`
			Revenue   float64 `bson:"revenue"`
			Companies int64   `bson:"companies"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		plan := result.Plan
		if plan == "" {
			plan = "free"
		}
		results = append(results, PlanRevenue{
			Plan:      plan,
			Revenue:   result.Revenue,
			Companies: result.Companies,
		})
	}

	return results, nil
}

// GetRevenueByMonth returns revenue for last 6 months
func (r *Repository) GetRevenueByMonth(ctx context.Context) ([]MonthlyRevenue, error) {
	companiesCol := r.db.Collection("companies")

	now := time.Now()
	sixMonthsAgo := now.AddDate(0, -6, 0)

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{
			"deleted_at": nil,
			"created_at": bson.M{"$gte": sixMonthsAgo},
		}}},
		{{"$group", bson.M{
			"_id": bson.M{
				"year":  bson.M{"$year": "$created_at"},
				"month": bson.M{"$month": "$created_at"},
			},
			"revenue": bson.M{"$sum": "$monthly_price"},
		}}},
		{{"$sort", bson.M{"_id.year": 1, "_id.month": 1}}},
	}

	cursor, err := companiesCol.Aggregate(ctx, pipeline)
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
	companiesCol := r.db.Collection("companies")

	cursor, err := companiesCol.Find(ctx, bson.M{
		"deleted_at": nil,
		"status":     "active",
	}, nil)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []TopPayingCompany
	for cursor.Next(ctx) {
		var company struct {
			ID                primitive.ObjectID `bson:"_id"`
			Name              string             `bson:"name"`
			Plan              string             `bson:"plan"`
			MonthlyPrice      float64            `bson:"monthly_price"`
			SubscriptionStart time.Time          `bson:"subscription_start"`
		}
		if err := cursor.Decode(&company); err != nil {
			continue
		}

		plan := company.Plan
		if plan == "" {
			plan = "free"
		}

		results = append(results, TopPayingCompany{
			CompanyID:    company.ID.Hex(),
			CompanyName:  company.Name,
			Plan:         plan,
			MonthlyPrice: company.MonthlyPrice,
			SubscribedAt: company.SubscriptionStart,
		})
	}

	// Sort by monthly price and take top 10
	// Simple bubble sort for small dataset
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].MonthlyPrice > results[i].MonthlyPrice {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if len(results) > 10 {
		results = results[:10]
	}

	return results, nil
}
