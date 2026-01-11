package support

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

type SupportTicket struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"`
	CompanyID   primitive.ObjectID `bson:"company_id"`
	UserID      primitive.ObjectID `bson:"user_id"`
	Subject     string             `bson:"subject"`
	Description string             `bson:"description"`
	Status      string             `bson:"status"`
	Priority    string             `bson:"priority"`
	Replies     []TicketReply      `bson:"replies"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

type Company struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}

func (r *Repository) GetTickets(ctx context.Context, query TicketListQuery) ([]SupportTicket, int64, error) {
	ticketsCol := r.db.Collection("support_tickets")
	filter := bson.M{}

	// Filter by company if specified
	if query.CompanyID != "" {
		companyID, err := primitive.ObjectIDFromHex(query.CompanyID)
		if err == nil {
			filter["company_id"] = companyID
		}
	}

	if query.Status != "" {
		filter["status"] = query.Status
	}
	if query.Priority != "" {
		filter["priority"] = query.Priority
	}

	total, err := ticketsCol.CountDocuments(ctx, filter)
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

	cursor, err := ticketsCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var tickets []SupportTicket
	if err := cursor.All(ctx, &tickets); err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}

func (r *Repository) GetTicketByID(ctx context.Context, id primitive.ObjectID) (*SupportTicket, error) {
	ticketsCol := r.db.Collection("support_tickets")
	var ticket SupportTicket
	err := ticketsCol.FindOne(ctx, bson.M{"_id": id}).Decode(&ticket)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("ticket not found")
		}
		return nil, err
	}
	return &ticket, nil
}

func (r *Repository) UpdateTicket(ctx context.Context, id primitive.ObjectID, req UpdateTicketRequest) error {
	ticketsCol := r.db.Collection("support_tickets")
	update := bson.M{}

	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.Priority != nil {
		update["priority"] = *req.Priority
	}
	update["updated_at"] = time.Now()

	result, err := ticketsCol.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("ticket not found")
	}
	return nil
}

func (r *Repository) AddReply(ctx context.Context, id primitive.ObjectID, reply TicketReply) error {
	ticketsCol := r.db.Collection("support_tickets")

	result, err := ticketsCol.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$push": bson.M{"replies": reply},
			"$set":  bson.M{"updated_at": time.Now()},
		},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("ticket not found")
	}
	return nil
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

func (r *Repository) GetTicketStats(ctx context.Context) (*TicketStatsResponse, error) {
	ticketsCol := r.db.Collection("support_tickets")

	// Count by status
	totalTickets, _ := ticketsCol.CountDocuments(ctx, bson.M{})
	openTickets, _ := ticketsCol.CountDocuments(ctx, bson.M{"status": "open"})
	inProgressTickets, _ := ticketsCol.CountDocuments(ctx, bson.M{"status": "in_progress"})
	resolvedTickets, _ := ticketsCol.CountDocuments(ctx, bson.M{"status": "resolved"})
	closedTickets, _ := ticketsCol.CountDocuments(ctx, bson.M{"status": "closed"})

	// Count by priority
	lowPriority, _ := ticketsCol.CountDocuments(ctx, bson.M{"priority": "low"})
	mediumPriority, _ := ticketsCol.CountDocuments(ctx, bson.M{"priority": "medium"})
	highPriority, _ := ticketsCol.CountDocuments(ctx, bson.M{"priority": "high"})
	urgentPriority, _ := ticketsCol.CountDocuments(ctx, bson.M{"priority": "urgent"})

	byPriority := []PriorityStat{
		{Priority: "low", Count: lowPriority},
		{Priority: "medium", Count: mediumPriority},
		{Priority: "high", Count: highPriority},
		{Priority: "urgent", Count: urgentPriority},
	}

	// Get tickets by company (top 10)
	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.M{
			"_id":         "$company_id",
			"total_count": bson.M{"$sum": 1},
			"open_count": bson.M{"$sum": bson.M{
				"$cond": bson.A{bson.M{"$eq": bson.A{"$status", "open"}}, 1, 0},
			}},
		}}},
		{{Key: "$sort", Value: bson.M{"open_count": -1}}},
		{{Key: "$limit", Value: 10}},
	}

	cursor, err := ticketsCol.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var companyStats []struct {
		CompanyID  primitive.ObjectID `bson:"_id"`
		TotalCount int64              `bson:"total_count"`
		OpenCount  int64              `bson:"open_count"`
	}
	if err := cursor.All(ctx, &companyStats); err != nil {
		return nil, err
	}

	var byCompany []CompanyTickets
	for _, cs := range companyStats {
		companyName := ""
		company, err := r.GetCompanyByID(ctx, cs.CompanyID)
		if err == nil {
			companyName = company.Name
		}
		byCompany = append(byCompany, CompanyTickets{
			CompanyID:   cs.CompanyID.Hex(),
			CompanyName: companyName,
			OpenCount:   cs.OpenCount,
			TotalCount:  cs.TotalCount,
		})
	}

	return &TicketStatsResponse{
		TotalTickets:      totalTickets,
		OpenTickets:       openTickets,
		InProgressTickets: inProgressTickets,
		ResolvedTickets:   resolvedTickets,
		ClosedTickets:     closedTickets,
		ByPriority:        byPriority,
		ByCompany:         byCompany,
		AvgResponseTime:   "2h 30m", // Mock for now
	}, nil
}

func (r *Repository) GetUserByID(ctx context.Context, userID primitive.ObjectID) (*User, error) {
	usersCol := r.db.Collection("users")
	var user User
	err := usersCol.FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

type User struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}
