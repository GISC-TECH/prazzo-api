package notifications

import (
	"context"
	"time"

	"prazzo-api/pkg/logger"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Service handles business logic for notifications
type Service struct {
	repo         *Repository
	emailService *EmailService
	hub          *Hub
}

// NewService creates a new notification service
func NewService(repo *Repository, emailService *EmailService, hub *Hub) *Service {
	return &Service{
		repo:         repo,
		emailService: emailService,
		hub:          hub,
	}
}

// SendNotification sends a notification to a specific user
func (s *Service) SendNotification(ctx context.Context, userID primitive.ObjectID, notifType NotificationType, title, message string, data map[string]interface{}) (*NotificationResponse, error) {
	// Check user preferences
	prefs, err := s.repo.GetNotificationPreferences(ctx, userID)
	if err != nil {
		logger.Warnf("Failed to get notification preferences for user %s: %v", userID.Hex(), err)
		// Continue with default behavior
	}

	// Check if this notification type is enabled
	if prefs != nil && prefs.Types != nil {
		if enabled, exists := prefs.Types[string(notifType)]; exists && !enabled {
			logger.Infof("Notification type %s is disabled for user %s", notifType, userID.Hex())
			return nil, nil
		}
	}

	// Create notification
	notification := &Notification{
		UserID:    userID,
		Type:      notifType,
		Title:     title,
		Message:   message,
		Data:      data,
		Read:      false,
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateNotification(ctx, notification); err != nil {
		return nil, err
	}

	response := s.toNotificationResponse(notification)

	// Send real-time notification via WebSocket if in-app is enabled
	if prefs == nil || prefs.InAppEnabled {
		s.sendWebSocketNotification(userID, response)
	}

	// Send email notification asynchronously if enabled
	if prefs != nil && prefs.EmailEnabled {
		go s.sendEmailNotification(ctx, userID, title, message)
	}

	return response, nil
}

// SendBulkNotification sends the same notification to multiple users
func (s *Service) SendBulkNotification(ctx context.Context, userIDs []primitive.ObjectID, notifType NotificationType, title, message string, data map[string]interface{}) ([]string, error) {
	notification := Notification{
		Type:    notifType,
		Title:   title,
		Message: message,
		Data:    data,
	}

	notificationIDs, err := s.repo.BroadcastNotification(ctx, notification, userIDs)
	if err != nil {
		return nil, err
	}

	// Send WebSocket notifications
	for _, userID := range userIDs {
		wsNotif := &WebSocketNotification{
			ID:        primitive.NewObjectID().Hex(),
			Type:      notifType,
			Title:     title,
			Message:   message,
			Data:      data,
			CreatedAt: time.Now(),
		}
		s.hub.SendToUser(userID.Hex(), WebSocketMessage{
			Type:    "notification",
			Payload: wsNotif,
		})
	}

	var ids []string
	for _, id := range notificationIDs {
		ids = append(ids, id.Hex())
	}

	return ids, nil
}

// BroadcastToRole sends a notification to all users with specific roles
func (s *Service) BroadcastToRole(ctx context.Context, roles []string, notifType NotificationType, title, message string, data map[string]interface{}, sendEmail bool) (*BroadcastResponse, error) {
	users, err := s.repo.GetUsersByRole(ctx, roles)
	if err != nil {
		return nil, err
	}

	var userIDs []primitive.ObjectID
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	notificationIDs, err := s.SendBulkNotification(ctx, userIDs, notifType, title, message, data)
	if err != nil {
		return nil, err
	}

	// Send emails asynchronously if requested
	if sendEmail {
		go s.sendBulkEmailNotifications(ctx, users, title, message)
	}

	return &BroadcastResponse{
		TotalRecipients: len(userIDs),
		NotificationIDs: notificationIDs,
	}, nil
}

// BroadcastToCompany sends a notification to all users in a company
func (s *Service) BroadcastToCompany(ctx context.Context, companyID primitive.ObjectID, notifType NotificationType, title, message string, data map[string]interface{}, sendEmail bool) (*BroadcastResponse, error) {
	users, err := s.repo.GetUsersByCompany(ctx, companyID)
	if err != nil {
		return nil, err
	}

	var userIDs []primitive.ObjectID
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	notificationIDs, err := s.SendBulkNotification(ctx, userIDs, notifType, title, message, data)
	if err != nil {
		return nil, err
	}

	// Send emails asynchronously if requested
	if sendEmail {
		go s.sendBulkEmailNotifications(ctx, users, title, message)
	}

	return &BroadcastResponse{
		TotalRecipients: len(userIDs),
		NotificationIDs: notificationIDs,
	}, nil
}

// Broadcast sends a notification based on target roles and/or companies
func (s *Service) Broadcast(ctx context.Context, req BroadcastRequest) (*BroadcastResponse, error) {
	var companyIDs []primitive.ObjectID
	for _, companyIDStr := range req.TargetCompanies {
		companyID, err := primitive.ObjectIDFromHex(companyIDStr)
		if err != nil {
			continue
		}
		companyIDs = append(companyIDs, companyID)
	}

	users, err := s.repo.GetUsersByRoleAndCompanies(ctx, req.TargetRoles, companyIDs)
	if err != nil {
		return nil, err
	}

	var userIDs []primitive.ObjectID
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	notificationIDs, err := s.SendBulkNotification(ctx, userIDs, req.Type, req.Title, req.Message, nil)
	if err != nil {
		return nil, err
	}

	// Send emails asynchronously if requested
	if req.SendEmail {
		go s.sendBulkEmailNotifications(ctx, users, req.Title, req.Message)
	}

	return &BroadcastResponse{
		TotalRecipients: len(userIDs),
		NotificationIDs: notificationIDs,
	}, nil
}

// GetUserNotifications retrieves notifications for a user
func (s *Service) GetUserNotifications(ctx context.Context, userID primitive.ObjectID, query NotificationListQuery) ([]NotificationResponse, int64, error) {
	notifications, total, err := s.repo.GetUserNotifications(ctx, userID, query)
	if err != nil {
		return nil, 0, err
	}

	var response []NotificationResponse
	for _, n := range notifications {
		response = append(response, *s.toNotificationResponse(&n))
	}

	return response, total, nil
}

// MarkAsRead marks a notification as read
func (s *Service) MarkAsRead(ctx context.Context, notificationID primitive.ObjectID, userID primitive.ObjectID) error {
	return s.repo.MarkAsRead(ctx, notificationID, userID)
}

// MarkAllAsRead marks all notifications for a user as read
func (s *Service) MarkAllAsRead(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	return s.repo.MarkAllAsRead(ctx, userID)
}

// DeleteNotification deletes a notification
func (s *Service) DeleteNotification(ctx context.Context, notificationID primitive.ObjectID, userID primitive.ObjectID) error {
	return s.repo.DeleteNotification(ctx, notificationID, userID)
}

// GetUnreadCount returns the count of unread notifications
func (s *Service) GetUnreadCount(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	return s.repo.GetUnreadCount(ctx, userID)
}

// GetPreferences retrieves notification preferences for a user
func (s *Service) GetPreferences(ctx context.Context, userID primitive.ObjectID) (*NotificationPreferences, error) {
	return s.repo.GetNotificationPreferences(ctx, userID)
}

// UpdatePreferences updates notification preferences for a user
func (s *Service) UpdatePreferences(ctx context.Context, userID primitive.ObjectID, req UpdatePreferencesRequest) (*NotificationPreferences, error) {
	prefs, err := s.repo.GetNotificationPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Update only provided fields
	if req.EmailEnabled != nil {
		prefs.EmailEnabled = *req.EmailEnabled
	}
	if req.PushEnabled != nil {
		prefs.PushEnabled = *req.PushEnabled
	}
	if req.InAppEnabled != nil {
		prefs.InAppEnabled = *req.InAppEnabled
	}
	if req.Types != nil {
		if prefs.Types == nil {
			prefs.Types = make(map[string]bool)
		}
		for k, v := range req.Types {
			prefs.Types[k] = v
		}
	}
	if req.QuietHoursStart != nil {
		prefs.QuietHoursStart = req.QuietHoursStart
	}
	if req.QuietHoursEnd != nil {
		prefs.QuietHoursEnd = req.QuietHoursEnd
	}

	if err := s.repo.UpdateNotificationPreferences(ctx, userID, prefs); err != nil {
		return nil, err
	}

	return prefs, nil
}

// Helper methods

func (s *Service) toNotificationResponse(n *Notification) *NotificationResponse {
	return &NotificationResponse{
		ID:        n.ID.Hex(),
		UserID:    n.UserID.Hex(),
		Type:      n.Type,
		Title:     n.Title,
		Message:   n.Message,
		Data:      n.Data,
		Read:      n.Read,
		ReadAt:    n.ReadAt,
		CreatedAt: n.CreatedAt,
	}
}

func (s *Service) sendWebSocketNotification(userID primitive.ObjectID, notification *NotificationResponse) {
	if s.hub == nil {
		return
	}

	wsNotif := &WebSocketNotification{
		ID:        notification.ID,
		Type:      notification.Type,
		Title:     notification.Title,
		Message:   notification.Message,
		Data:      notification.Data,
		CreatedAt: notification.CreatedAt,
	}

	s.hub.SendToUser(userID.Hex(), WebSocketMessage{
		Type:    "notification",
		Payload: wsNotif,
	})
}

func (s *Service) sendEmailNotification(ctx context.Context, userID primitive.ObjectID, subject, body string) {
	if s.emailService == nil {
		return
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		logger.Warnf("Failed to get user %s for email notification: %v", userID.Hex(), err)
		return
	}

	if err := s.emailService.SendEmail(user.Email, subject, body); err != nil {
		logger.Warnf("Failed to send email notification to %s: %v", user.Email, err)
	}
}

func (s *Service) sendBulkEmailNotifications(ctx context.Context, users []User, subject, body string) {
	if s.emailService == nil {
		return
	}

	for _, user := range users {
		if err := s.emailService.SendEmail(user.Email, subject, body); err != nil {
			logger.Warnf("Failed to send email notification to %s: %v", user.Email, err)
		}
	}
}

// NotifyTaskAssigned sends a notification when a task is assigned
func (s *Service) NotifyTaskAssigned(ctx context.Context, userID primitive.ObjectID, taskTitle string, taskID string) error {
	data := map[string]interface{}{
		"task_id":    taskID,
		"task_title": taskTitle,
	}
	_, err := s.SendNotification(ctx, userID, NotificationTypeTaskAssigned, "Nova tarefa atribuida", "Voce recebeu uma nova tarefa: "+taskTitle, data)
	return err
}

// NotifyTaskCompleted sends a notification when a task is completed
func (s *Service) NotifyTaskCompleted(ctx context.Context, userID primitive.ObjectID, taskTitle string, taskID string, completedBy string) error {
	data := map[string]interface{}{
		"task_id":      taskID,
		"task_title":   taskTitle,
		"completed_by": completedBy,
	}
	_, err := s.SendNotification(ctx, userID, NotificationTypeTaskCompleted, "Tarefa concluida", "A tarefa '"+taskTitle+"' foi concluida", data)
	return err
}

// NotifyTaskOverdue sends a notification when a task is overdue
func (s *Service) NotifyTaskOverdue(ctx context.Context, userID primitive.ObjectID, taskTitle string, taskID string) error {
	data := map[string]interface{}{
		"task_id":    taskID,
		"task_title": taskTitle,
	}
	_, err := s.SendNotification(ctx, userID, NotificationTypeTaskOverdue, "Tarefa atrasada", "A tarefa '"+taskTitle+"' esta atrasada", data)
	return err
}

// NotifyTicketReply sends a notification when a ticket receives a reply
func (s *Service) NotifyTicketReply(ctx context.Context, userID primitive.ObjectID, ticketSubject string, ticketID string, repliedBy string) error {
	data := map[string]interface{}{
		"ticket_id":      ticketID,
		"ticket_subject": ticketSubject,
		"replied_by":     repliedBy,
	}
	_, err := s.SendNotification(ctx, userID, NotificationTypeTicketReply, "Nova resposta no ticket", "O ticket '"+ticketSubject+"' recebeu uma nova resposta", data)
	return err
}
