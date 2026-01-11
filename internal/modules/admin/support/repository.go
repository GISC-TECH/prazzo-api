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
	Subject     string             `bson:"subject"`
	Description string             `bson:"description"`
	Status      string             `bson:"status"`
	Priority    string             `bson:"priority"`
	Replies     []TicketReply      `bson:"replies"`
	CreatedAt   time.Time          `bson:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"`
}

func (r *Repository) GetTickets(ctx context.Context, companyID primitive.ObjectID, query TicketListQuery) ([]SupportTicket, int64, error) {
	ticketsCol := r.db.Collection("support_tickets")
	filter := bson.M{"company_id": companyID}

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

func (r *Repository) GetTicketByID(ctx context.Context, id primitive.ObjectID, companyID primitive.ObjectID) (*SupportTicket, error) {
	ticketsCol := r.db.Collection("support_tickets")
	var ticket SupportTicket
	err := ticketsCol.FindOne(ctx, bson.M{"_id": id, "company_id": companyID}).Decode(&ticket)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("ticket not found")
		}
		return nil, err
	}
	return &ticket, nil
}

func (r *Repository) CreateTicket(ctx context.Context, ticket *SupportTicket) error {
	ticketsCol := r.db.Collection("support_tickets")
	result, err := ticketsCol.InsertOne(ctx, ticket)
	if err != nil {
		return err
	}
	ticket.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *Repository) UpdateTicket(ctx context.Context, id primitive.ObjectID, companyID primitive.ObjectID, req UpdateTicketRequest) error {
	ticketsCol := r.db.Collection("support_tickets")
	update := bson.M{}

	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.Priority != nil {
		update["priority"] = *req.Priority
	}
	update["updated_at"] = time.Now()

	result, err := ticketsCol.UpdateOne(ctx, bson.M{"_id": id, "company_id": companyID}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("ticket not found")
	}
	return nil
}

func (r *Repository) AddReply(ctx context.Context, id primitive.ObjectID, companyID primitive.ObjectID, reply TicketReply) error {
	ticketsCol := r.db.Collection("support_tickets")

	result, err := ticketsCol.UpdateOne(
		ctx,
		bson.M{"_id": id, "company_id": companyID},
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

type Company struct {
	ID   primitive.ObjectID `bson:"_id,omitempty"`
	Name string             `bson:"name"`
}
