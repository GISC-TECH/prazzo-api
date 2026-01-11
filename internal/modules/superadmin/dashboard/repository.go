package dashboard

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

// GetTotalCompanies returns total, active, and inactive companies
func (r *Repository) GetTotalCompanies(ctx context.Context) (total, active, inactive int64, err error) {
	companiesCol := r.db.Collection("companies")

	total, err = companiesCol.CountDocuments(ctx, bson.M{"deleted_at": nil})
	if err != nil {
		return 0, 0, 0, err
	}

	active, err = companiesCol.CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"status":     "active",
	})
	if err != nil {
		return 0, 0, 0, err
	}

	inactive = total - active
	return total, active, inactive, nil
}

// GetTotalUsers returns total and active users across all companies
func (r *Repository) GetTotalUsers(ctx context.Context) (total, active int64, err error) {
	usersCol := r.db.Collection("users")

	total, err = usersCol.CountDocuments(ctx, bson.M{"deleted_at": nil})
	if err != nil {
		return 0, 0, err
	}

	// Active users are those who logged in within last 30 days
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	active, err = usersCol.CountDocuments(ctx, bson.M{
		"deleted_at":    nil,
		"last_login_at": bson.M{"$gte": thirtyDaysAgo},
	})
	if err != nil {
		return 0, 0, err
	}

	return total, active, nil
}

// GetTotalTasks returns total tasks across all companies
func (r *Repository) GetTotalTasks(ctx context.Context) (int64, error) {
	tasksCol := r.db.Collection("tasks")
	return tasksCol.CountDocuments(ctx, bson.M{"deleted_at": nil})
}

// GetCompaniesByPlan returns company count grouped by plan
func (r *Repository) GetCompaniesByPlan(ctx context.Context) ([]CompanyPlanStats, error) {
	companiesCol := r.db.Collection("companies")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil}}},
		{{"$group", bson.M{
			"_id":   "$plan",
			"count": bson.M{"$sum": 1},
		}}},
		{{"$sort", bson.M{"count": -1}}},
	}

	cursor, err := companiesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []CompanyPlanStats
	for cursor.Next(ctx) {
		var result struct {
			Plan  string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		plan := result.Plan
		if plan == "" {
			plan = "free"
		}
		results = append(results, CompanyPlanStats{
			Plan:  plan,
			Count: result.Count,
		})
	}

	return results, nil
}

// GetCompaniesByStatus returns company count grouped by status
func (r *Repository) GetCompaniesByStatus(ctx context.Context) ([]CompanyStatusStats, error) {
	companiesCol := r.db.Collection("companies")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil}}},
		{{"$group", bson.M{
			"_id":   "$status",
			"count": bson.M{"$sum": 1},
		}}},
		{{"$sort", bson.M{"count": -1}}},
	}

	cursor, err := companiesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []CompanyStatusStats
	for cursor.Next(ctx) {
		var result struct {
			Status string `bson:"_id"`
			Count  int64  `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		status := result.Status
		if status == "" {
			status = "active"
		}
		results = append(results, CompanyStatusStats{
			Status: status,
			Count:  result.Count,
		})
	}

	return results, nil
}

// CalculateMRR calculates Monthly Recurring Revenue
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

// GetNewCompaniesThisMonth returns count of companies created this month
func (r *Repository) GetNewCompaniesThisMonth(ctx context.Context) (int64, error) {
	companiesCol := r.db.Collection("companies")

	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	count, err := companiesCol.CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"created_at": bson.M{"$gte": startOfMonth},
	})
	if err != nil {
		return 0, err
	}

	return count, nil
}

// GetNewUsersThisMonth returns count of users created this month
func (r *Repository) GetNewUsersThisMonth(ctx context.Context) (int64, error) {
	usersCol := r.db.Collection("users")

	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	count, err := usersCol.CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"created_at": bson.M{"$gte": startOfMonth},
	})
	if err != nil {
		return 0, err
	}

	return count, nil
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
			"count":   bson.M{"$sum": 1},
		}}},
		{{"$sort", bson.M{"_id.year": 1, "_id.month": 1}}},
	}

	cursor, err := companiesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	months := []string{"", "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	var results []MonthlyRevenue
	for cursor.Next(ctx) {
		var result struct {
			ID struct {
				Year  int `bson:"year"`
				Month int `bson:"month"`
			} `bson:"_id"`
			Revenue float64 `bson:"revenue"`
			Count   int64   `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			continue
		}
		monthStr := months[result.ID.Month]
		results = append(results, MonthlyRevenue{
			Month:   monthStr,
			Revenue: result.Revenue,
			Count:   result.Count,
		})
	}

	return results, nil
}

// GetTopCompanies returns top 10 companies by revenue
func (r *Repository) GetTopCompanies(ctx context.Context) ([]TopCompany, error) {
	companiesCol := r.db.Collection("companies")
	usersCol := r.db.Collection("users")

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{"deleted_at": nil, "status": "active"}}},
		{{"$sort", bson.M{"monthly_price": -1}}},
		{{"$limit", 10}},
	}

	cursor, err := companiesCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []TopCompany
	for cursor.Next(ctx) {
		var company struct {
			ID           primitive.ObjectID `bson:"_id"`
			Name         string             `bson:"name"`
			Plan         string             `bson:"plan"`
			MonthlyPrice float64            `bson:"monthly_price"`
		}
		if err := cursor.Decode(&company); err != nil {
			continue
		}

		// Count users for this company
		userCount, _ := usersCol.CountDocuments(ctx, bson.M{
			"company_id": company.ID,
			"deleted_at": nil,
		})

		plan := company.Plan
		if plan == "" {
			plan = "free"
		}

		results = append(results, TopCompany{
			CompanyID:   company.ID.Hex(),
			CompanyName: company.Name,
			Plan:        plan,
			Revenue:     company.MonthlyPrice,
			Users:       userCount,
		})
	}

	return results, nil
}

// GetActiveUsersLastWeek returns users active in last 7 days
func (r *Repository) GetActiveUsersLastWeek(ctx context.Context) (int64, error) {
	usersCol := r.db.Collection("users")

	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	return usersCol.CountDocuments(ctx, bson.M{
		"deleted_at":    nil,
		"last_login_at": bson.M{"$gte": sevenDaysAgo},
	})
}

// GetNewSignupsThisWeek returns new companies this week
func (r *Repository) GetNewSignupsThisWeek(ctx context.Context) (int64, error) {
	companiesCol := r.db.Collection("companies")

	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	return companiesCol.CountDocuments(ctx, bson.M{
		"deleted_at": nil,
		"created_at": bson.M{"$gte": sevenDaysAgo},
	})
}
