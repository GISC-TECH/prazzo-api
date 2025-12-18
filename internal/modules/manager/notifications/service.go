package notifications

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetNotifications lista notificações
func (s *Service) GetNotifications(ctx context.Context, userID primitive.ObjectID, query NotificationListQuery) ([]NotificationResponse, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 {
		query.Limit = 20
	}

	filters := bson.M{}

	if query.Type != "" {
		filters["type"] = query.Type
	}

	if query.IsRead == "true" {
		filters["is_read"] = true
	} else if query.IsRead == "false" {
		filters["is_read"] = false
	}

	notifications, total, err := s.repo.GetNotifications(ctx, userID, filters, query.Page, query.Limit)
	if err != nil {
		return nil, 0, err
	}

	var responses []NotificationResponse
	for _, notif := range notifications {
		responses = append(responses, NotificationResponse{
			ID:            notif.ID,
			Title:         notif.Title,
			Message:       notif.Message,
			Type:          notif.Type,
			IsRead:        notif.IsRead,
			ReadAt:        notif.ReadAt,
			Link:          notif.Link,
			ReferenceType: notif.ReferenceType,
			ReferenceID:   notif.ReferenceID,
			CreatedAt:     notif.CreatedAt,
		})
	}

	return responses, total, nil
}

// MarkAsRead marca notificação como lida
func (s *Service) MarkAsRead(ctx context.Context, userID, notificationID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar notificação
	notification, err := s.repo.GetNotificationByID(ctx, notificationID)
	if err != nil {
		return err
	}
	if notification == nil {
		return errors.New("notification not found")
	}

	// Verificar se pertence ao usuário
	if notification.UserID != userID {
		return errors.New("access denied")
	}

	return s.repo.MarkAsRead(ctx, notificationID)
}

// MarkAllAsRead marca todas as notificações como lidas
func (s *Service) MarkAllAsRead(ctx context.Context, userID primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return s.repo.MarkAllAsRead(ctx, userID)
}

// GetUnreadCount retorna o número de notificações não lidas
func (s *Service) GetUnreadCount(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return s.repo.GetUnreadCount(ctx, userID)
}
