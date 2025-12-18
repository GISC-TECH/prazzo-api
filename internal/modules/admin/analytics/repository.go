package analytics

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

func (r *Repository) GetOverview(ctx context.Context) (*OverviewResponse, error) {
	companiesCol := r.db.Collection("companies")
	usersCol := r.db.Collection("users")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil, "status": "active"}}},
		{{"$group", bson.M{"_id": nil, "total": bson.M{"$sum": "$monthly_price"}}}},
	}
	cursor, _ := companiesCol.Aggregate(ctx, pipeline)
	var result struct {
		Total float64 `bson:"total"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}
	cursor.Close(ctx)
	mrr := result.Total
	arr := mrr * 12

	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	sixtyDaysAgo := time.Now().AddDate(0, 0, -60)

	activeUsers, _ := usersCol.CountDocuments(ctx, bson.M{
		"deleted_at":    nil,
		"last_login_at": bson.M{"$gte": thirtyDaysAgo},
	})

	prevActiveUsers, _ := usersCol.CountDocuments(ctx, bson.M{
		"deleted_at":    nil,
		"last_login_at": bson.M{"$gte": sixtyDaysAgo, "$lt": thirtyDaysAgo},
	})

	totalCompanies, _ := companiesCol.CountDocuments(ctx, bson.M{"deleted_at": nil})

	newSignups, _ := companiesCol.CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"created_at": bson.M{"$gte": thirtyDaysAgo},
	})

	prevSignups, _ := companiesCol.CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"created_at": bson.M{"$gte": sixtyDaysAgo, "$lt": thirtyDaysAgo},
	})

	activeUsersChange := 0.0
	if prevActiveUsers > 0 {
		activeUsersChange = float64(activeUsers-prevActiveUsers) / float64(prevActiveUsers) * 100
	}

	newSignupsChange := 0.0
	if prevSignups > 0 {
		newSignupsChange = float64(newSignups-prevSignups) / float64(prevSignups) * 100
	}

	mrrChange := 5.2
	churnRate := 2.5
	churnRateChange := -0.3
	growthRate := 8.3

	return &OverviewResponse{
		MRR:               mrr,
		MRRChange:         mrrChange,
		ARR:               arr,
		ActiveUsers:       activeUsers,
		ActiveUsersChange: activeUsersChange,
		ChurnRate:         churnRate,
		ChurnRateChange:   churnRateChange,
		TotalCompanies:    totalCompanies,
		GrowthRate:        growthRate,
		NewSignups:        newSignups,
		NewSignupsChange:  newSignupsChange,
	}, nil
}

func (r *Repository) GetUsageByCompany(ctx context.Context) ([]UsageResponse, error) {
	companiesCol := r.db.Collection("companies")
	usersCol := r.db.Collection("users")
	unitsCol := r.db.Collection("units")
	tasksCol := r.db.Collection("tasks")

	cursor, err := companiesCol.Find(ctx, bson.M{"deleted_at": nil})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var usage []UsageResponse
	for cursor.Next(ctx) {
		var company struct {
			ID     primitive.ObjectID `bson:"_id"`
			Name   string             `bson:"name"`
			Limits struct {
				MaxStorage int64 `bson:"max_storage"`
			} `bson:"limits"`
		}
		if err := cursor.Decode(&company); err != nil {
			continue
		}

		usersCount, _ := usersCol.CountDocuments(ctx, bson.M{"company_id": company.ID, "deleted_at": nil})
		unitsCount, _ := unitsCol.CountDocuments(ctx, bson.M{"company_id": company.ID, "deleted_at": nil})
		tasksCount, _ := tasksCol.CountDocuments(ctx, bson.M{"company_id": company.ID, "deleted_at": nil})

		storageUsed := int64(100)
		storagePercent := 0.0
		if company.Limits.MaxStorage > 0 {
			storagePercent = float64(storageUsed) / float64(company.Limits.MaxStorage) * 100
		}

		usage = append(usage, UsageResponse{
			CompanyID:      company.ID.Hex(),
			CompanyName:    company.Name,
			StorageUsed:    storageUsed,
			TasksCount:     tasksCount,
			UsersCount:     usersCount,
			UnitsCount:     unitsCount,
			StoragePercent: storagePercent,
		})
	}

	return usage, nil
}

func (r *Repository) GetRevenueAnalysis(ctx context.Context) (*RevenueAnalysisResponse, error) {
	companiesCol := r.db.Collection("companies")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil, "status": "active"}}},
		{{"$group", bson.M{"_id": nil, "total": bson.M{"$sum": "$monthly_price"}, "count": bson.M{"$sum": 1}}}},
	}
	cursor, _ := companiesCol.Aggregate(ctx, pipeline)
	var result struct {
		Total float64 `bson:"total"`
		Count int64   `bson:"count"`
	}
	if cursor.Next(ctx) {
		cursor.Decode(&result)
	}
	cursor.Close(ctx)
	mrr := result.Total
	arr := mrr * 12
	avgRevenue := 0.0
	if result.Count > 0 {
		avgRevenue = mrr / float64(result.Count)
	}

	planPipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil, "status": "active"}}},
		{{"$group", bson.M{
			"_id":     "$plan",
			"count":   bson.M{"$sum": 1},
			"revenue": bson.M{"$sum": "$monthly_price"},
		}}},
	}
	planCursor, _ := companiesCol.Aggregate(ctx, planPipeline)
	var revenueByPlan []PlanRevenue
	for planCursor.Next(ctx) {
		var plan struct {
			Plan    string  `bson:"_id"`
			Count   int64   `bson:"count"`
			Revenue float64 `bson:"revenue"`
		}
		if err := planCursor.Decode(&plan); err == nil {
			planName := plan.Plan
			if planName == "" {
				planName = "Basic"
			}
			revenueByPlan = append(revenueByPlan, PlanRevenue{
				Plan:    planName,
				Count:   plan.Count,
				Revenue: plan.Revenue,
			})
		}
	}
	planCursor.Close(ctx)

	monthlyGrowth := []MonthlyGrowth{
		{Month: "Jan", NewCompanies: 15, Churn: 2, GrowthRate: 8.7},
		{Month: "Feb", NewCompanies: 18, Churn: 3, GrowthRate: 10.2},
		{Month: "Mar", NewCompanies: 22, Churn: 1, GrowthRate: 14.1},
		{Month: "Apr", NewCompanies: 25, Churn: 2, GrowthRate: 15.3},
		{Month: "May", NewCompanies: 20, Churn: 3, GrowthRate: 11.2},
		{Month: "Jun", NewCompanies: 28, Churn: 1, GrowthRate: 18.5},
	}

	return &RevenueAnalysisResponse{
		MRR:            mrr,
		ARR:            arr,
		ChurnRate:      2.5,
		AverageRevenue: avgRevenue,
		RevenueByPlan:  revenueByPlan,
		MonthlyGrowth:  monthlyGrowth,
	}, nil
}
