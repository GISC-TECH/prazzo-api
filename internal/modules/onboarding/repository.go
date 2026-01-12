package onboarding

import (
	"context"
	"errors"
	"fmt"
	"time"

	"prazzo-api/internal/core/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Repository gerencia o acesso aos dados do modulo de onboarding
type Repository struct {
	db *mongo.Database
}

// NewRepository cria uma nova instancia do repositorio
func NewRepository(db *mongo.Database) *Repository {
	return &Repository{db: db}
}

// ===============================================
// TRANSACAO: CRIAR COMPANY + ADMIN + SUBSCRIPTION
// ===============================================

// CompanyRegistrationData contem os dados para criar uma nova empresa
type CompanyRegistrationData struct {
	Company      *domain.Company
	AdminUser    *domain.User
	Subscription *Subscription
	Onboarding   *OnboardingProgress
}

// CreateCompanyWithAdmin cria empresa, admin e subscription em uma transacao
func (r *Repository) CreateCompanyWithAdmin(data *CompanyRegistrationData) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Verificar se email ja existe
	existingUser, _ := r.FindUserByEmail(data.AdminUser.Email)
	if existingUser != nil {
		return errors.New("email already registered")
	}

	// Verificar se CNPJ ja existe (se fornecido)
	if data.Company.CNPJ != "" {
		existingCompany, _ := r.FindCompanyByCNPJ(data.Company.CNPJ)
		if existingCompany != nil {
			return errors.New("CNPJ already registered")
		}
	}

	// Iniciar sessao para transacao
	session, err := r.db.Client().StartSession()
	if err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}
	defer session.EndSession(ctx)

	// Executar transacao
	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
		// 1. Criar Company
		companyResult, err := r.db.Collection("companies").InsertOne(sessCtx, data.Company)
		if err != nil {
			return nil, fmt.Errorf("failed to create company: %w", err)
		}
		companyID := companyResult.InsertedID.(primitive.ObjectID)
		data.Company.ID = companyID

		// 2. Atualizar Admin User com CompanyID e inserir
		data.AdminUser.CompanyID = companyID
		userResult, err := r.db.Collection("users").InsertOne(sessCtx, data.AdminUser)
		if err != nil {
			return nil, fmt.Errorf("failed to create admin user: %w", err)
		}
		data.AdminUser.ID = userResult.InsertedID.(primitive.ObjectID)

		// 3. Criar Subscription
		data.Subscription.CompanyID = companyID
		subResult, err := r.db.Collection("subscriptions").InsertOne(sessCtx, data.Subscription)
		if err != nil {
			return nil, fmt.Errorf("failed to create subscription: %w", err)
		}
		data.Subscription.ID = subResult.InsertedID.(primitive.ObjectID)

		// 4. Criar Onboarding Progress
		data.Onboarding.CompanyID = companyID
		onbResult, err := r.db.Collection("onboarding_progress").InsertOne(sessCtx, data.Onboarding)
		if err != nil {
			return nil, fmt.Errorf("failed to create onboarding progress: %w", err)
		}
		data.Onboarding.ID = onbResult.InsertedID.(primitive.ObjectID)

		return nil, nil
	})

	if err != nil {
		return err
	}

	return nil
}

// ===============================================
// ONBOARDING PROGRESS
// ===============================================

// GetOnboardingProgress retorna o progresso de onboarding de uma empresa
func (r *Repository) GetOnboardingProgress(companyID primitive.ObjectID) (*OnboardingProgress, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("onboarding_progress")

	filter := bson.M{
		"company_id": companyID,
	}

	var progress OnboardingProgress
	err := collection.FindOne(ctx, filter).Decode(&progress)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("onboarding progress not found")
		}
		return nil, err
	}

	return &progress, nil
}

// UpdateOnboardingStep atualiza um step do onboarding
func (r *Repository) UpdateOnboardingStep(companyID primitive.ObjectID, stepID string, completed bool, metadata map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("onboarding_progress")

	// Primeiro, buscar o progresso atual
	progress, err := r.GetOnboardingProgress(companyID)
	if err != nil {
		return err
	}

	// Atualizar o step
	now := time.Now()
	stepFound := false
	for i := range progress.Steps {
		if progress.Steps[i].StepID == stepID {
			progress.Steps[i].Completed = completed
			if completed {
				progress.Steps[i].CompletedAt = &now
			} else {
				progress.Steps[i].CompletedAt = nil
			}
			if metadata != nil {
				progress.Steps[i].Metadata = metadata
			}
			stepFound = true
			break
		}
	}

	if !stepFound {
		return errors.New("step not found")
	}

	// Recalcular progresso
	progress.PercentComplete = CalculateProgress(progress.Steps)
	progress.UpdatedAt = now

	// Verificar se onboarding foi completado
	if IsOnboardingComplete(progress.Steps) && progress.CompletedAt == nil {
		progress.CompletedAt = &now
	}

	// Atualizar no banco
	filter := bson.M{"company_id": companyID}
	update := bson.M{
		"$set": bson.M{
			"steps":            progress.Steps,
			"percent_complete": progress.PercentComplete,
			"completed_at":     progress.CompletedAt,
			"updated_at":       now,
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("onboarding progress not found")
	}

	return nil
}

// CreateOnboardingProgress cria um novo registro de progresso
func (r *Repository) CreateOnboardingProgress(progress *OnboardingProgress) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("onboarding_progress")

	result, err := collection.InsertOne(ctx, progress)
	if err != nil {
		return err
	}

	progress.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// ===============================================
// SUBSCRIPTION
// ===============================================

// GetSubscription retorna a subscription de uma empresa
func (r *Repository) GetSubscription(companyID primitive.ObjectID) (*Subscription, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("subscriptions")

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	}

	var subscription Subscription
	err := collection.FindOne(ctx, filter).Decode(&subscription)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("subscription not found")
		}
		return nil, err
	}

	return &subscription, nil
}

// UpdateSubscription atualiza uma subscription
func (r *Repository) UpdateSubscription(subscription *Subscription) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("subscriptions")

	subscription.UpdatedAt = time.Now()

	filter := bson.M{"_id": subscription.ID}
	update := bson.M{"$set": subscription}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("subscription not found")
	}

	return nil
}

// ActivateSubscription ativa a subscription apos o trial
func (r *Repository) ActivateSubscription(companyID primitive.ObjectID, paymentMethod string, billingInfo *BillingInfo) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("subscriptions")

	now := time.Now()
	periodEnd := now.AddDate(0, 1, 0) // 1 mes

	filter := bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	}

	update := bson.M{
		"$set": bson.M{
			"status":               "active",
			"payment_method":       paymentMethod,
			"billing_info":         billingInfo,
			"current_period_start": now,
			"current_period_end":   periodEnd,
			"next_billing_date":    periodEnd,
			"updated_at":           now,
		},
	}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("subscription not found")
	}

	// Atualizar status da empresa tambem
	companyCollection := r.db.Collection("companies")
	companyFilter := bson.M{"_id": companyID}
	companyUpdate := bson.M{
		"$set": bson.M{
			"status":              "active",
			"subscription_status": "active",
			"next_billing_date":   periodEnd,
			"updated_at":          now,
		},
	}

	_, err = companyCollection.UpdateOne(ctx, companyFilter, companyUpdate)
	if err != nil {
		return fmt.Errorf("failed to update company status: %w", err)
	}

	return nil
}

// ===============================================
// TRIAL MANAGEMENT
// ===============================================

// GetTrialInfo retorna informacoes do trial de uma empresa
func (r *Repository) GetTrialInfo(companyID primitive.ObjectID) (*TrialInfoResponse, error) {
	subscription, err := r.GetSubscription(companyID)
	if err != nil {
		return nil, err
	}

	company, err := r.FindCompanyByID(companyID)
	if err != nil {
		return nil, err
	}

	plan := GetPlanByID(subscription.PlanID)
	planName := "Unknown"
	if plan != nil {
		planName = plan.Name
	}

	now := time.Now()
	var daysRemaining int
	var isExpired bool
	var isExpiringSoon bool

	if subscription.TrialEndsAt != nil {
		remaining := subscription.TrialEndsAt.Sub(now)
		daysRemaining = int(remaining.Hours() / 24)
		if daysRemaining < 0 {
			daysRemaining = 0
		}
		isExpired = now.After(*subscription.TrialEndsAt)
		isExpiringSoon = daysRemaining <= TrialExpiringDays && !isExpired
	}

	return &TrialInfoResponse{
		CompanyID:      companyID.Hex(),
		CompanyName:    company.Name,
		PlanName:       planName,
		PlanID:         subscription.PlanID,
		TrialEndsAt:    *subscription.TrialEndsAt,
		DaysRemaining:  daysRemaining,
		IsExpired:      isExpired,
		IsExpiringSoon: isExpiringSoon,
	}, nil
}

// GetPendingTrials retorna trials que estao expirando ou expirados
func (r *Repository) GetPendingTrials(includeExpired bool, limit int) ([]PendingTrialResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	collection := r.db.Collection("subscriptions")

	now := time.Now()
	warningDate := now.AddDate(0, 0, TrialExpiringDays) // Proximo 3 dias

	var filter bson.M
	if includeExpired {
		// Buscar trials que expiram em breve OU ja expiraram
		filter = bson.M{
			"status":      "trial",
			"deleted_at":  nil,
			"trial_ends_at": bson.M{
				"$lte": warningDate,
			},
		}
	} else {
		// Apenas trials que expiram em breve (ainda nao expiraram)
		filter = bson.M{
			"status":      "trial",
			"deleted_at":  nil,
			"trial_ends_at": bson.M{
				"$gte": now,
				"$lte": warningDate,
			},
		}
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "trial_ends_at", Value: 1}}).
		SetLimit(int64(limit))

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []PendingTrialResponse

	for cursor.Next(ctx) {
		var subscription Subscription
		if err := cursor.Decode(&subscription); err != nil {
			continue
		}

		// Buscar dados da empresa
		company, err := r.FindCompanyByID(subscription.CompanyID)
		if err != nil {
			continue
		}

		// Buscar admin da empresa
		admin, err := r.FindCompanyAdmin(subscription.CompanyID)
		if err != nil {
			continue
		}

		// Buscar contadores
		usersCount := r.CountUsers(subscription.CompanyID)
		tasksCount := r.CountTasks(subscription.CompanyID)
		unitsCount := r.CountUnits(subscription.CompanyID)

		plan := GetPlanByID(subscription.PlanID)
		planName := "Unknown"
		if plan != nil {
			planName = plan.Name
		}

		daysRemaining := 0
		if subscription.TrialEndsAt != nil {
			remaining := subscription.TrialEndsAt.Sub(now)
			daysRemaining = int(remaining.Hours() / 24)
			if daysRemaining < 0 {
				daysRemaining = 0
			}
		}

		results = append(results, PendingTrialResponse{
			CompanyID:     subscription.CompanyID.Hex(),
			CompanyName:   company.Name,
			AdminEmail:    admin.Email,
			AdminName:     admin.Name,
			PlanName:      planName,
			TrialEndsAt:   *subscription.TrialEndsAt,
			DaysRemaining: daysRemaining,
			UsersCount:    usersCount,
			TasksCount:    tasksCount,
			UnitsCount:    unitsCount,
			CreatedAt:     subscription.CreatedAt,
		})
	}

	if results == nil {
		results = []PendingTrialResponse{}
	}

	return results, nil
}

// ExtendTrial estende o trial de uma empresa
func (r *Repository) ExtendTrial(companyID, superAdminID primitive.ObjectID, days int, reason string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Buscar subscription atual
	subscription, err := r.GetSubscription(companyID)
	if err != nil {
		return err
	}

	if subscription.Status != "trial" {
		return errors.New("company is not in trial period")
	}

	now := time.Now()
	oldEndDate := *subscription.TrialEndsAt
	newEndDate := oldEndDate.AddDate(0, 0, days)

	// Se o trial ja expirou, estender a partir de agora
	if now.After(oldEndDate) {
		newEndDate = now.AddDate(0, 0, days)
	}

	// Atualizar subscription
	subscriptionCollection := r.db.Collection("subscriptions")
	filter := bson.M{"_id": subscription.ID}
	update := bson.M{
		"$set": bson.M{
			"trial_ends_at": newEndDate,
			"updated_at":    now,
		},
	}

	_, err = subscriptionCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	// Atualizar empresa
	companyCollection := r.db.Collection("companies")
	companyFilter := bson.M{"_id": companyID}
	companyUpdate := bson.M{
		"$set": bson.M{
			"trial_ends_at": newEndDate,
			"status":        "active", // Reativar se estava suspenso
			"updated_at":    now,
		},
	}

	_, err = companyCollection.UpdateOne(ctx, companyFilter, companyUpdate)
	if err != nil {
		return err
	}

	// Registrar extensao
	extension := &TrialExtension{
		ID:         primitive.NewObjectID(),
		CompanyID:  companyID,
		ExtendedBy: superAdminID,
		Days:       days,
		Reason:     reason,
		OldEndDate: oldEndDate,
		NewEndDate: newEndDate,
		CreatedAt:  now,
	}

	_, err = r.db.Collection("trial_extensions").InsertOne(ctx, extension)
	if err != nil {
		// Nao falhar a operacao, apenas logar
		fmt.Printf("Warning: failed to log trial extension: %v\n", err)
	}

	return nil
}

// DeactivateExpiredTrials desativa trials vencidos
func (r *Repository) DeactivateExpiredTrials() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	now := time.Now()

	// Buscar subscriptions com trial expirado
	subscriptionCollection := r.db.Collection("subscriptions")
	filter := bson.M{
		"status":      "trial",
		"deleted_at":  nil,
		"trial_ends_at": bson.M{
			"$lt": now,
		},
	}

	// Atualizar subscriptions
	subscriptionUpdate := bson.M{
		"$set": bson.M{
			"status":     "expired",
			"updated_at": now,
		},
	}

	result, err := subscriptionCollection.UpdateMany(ctx, filter, subscriptionUpdate)
	if err != nil {
		return 0, err
	}

	if result.ModifiedCount == 0 {
		return 0, nil
	}

	// Buscar IDs das empresas afetadas
	cursor, err := subscriptionCollection.Find(ctx, bson.M{
		"status":     "expired",
		"updated_at": now,
	})
	if err != nil {
		return int(result.ModifiedCount), err
	}
	defer cursor.Close(ctx)

	var companyIDs []primitive.ObjectID
	for cursor.Next(ctx) {
		var sub Subscription
		if err := cursor.Decode(&sub); err != nil {
			continue
		}
		companyIDs = append(companyIDs, sub.CompanyID)
	}

	// Atualizar status das empresas
	if len(companyIDs) > 0 {
		companyCollection := r.db.Collection("companies")
		companyFilter := bson.M{
			"_id": bson.M{"$in": companyIDs},
		}
		companyUpdate := bson.M{
			"$set": bson.M{
				"status":              "suspended",
				"subscription_status": "expired",
				"updated_at":          now,
			},
		}

		_, err = companyCollection.UpdateMany(ctx, companyFilter, companyUpdate)
		if err != nil {
			return int(result.ModifiedCount), err
		}
	}

	return int(result.ModifiedCount), nil
}

// ===============================================
// HELPER METHODS
// ===============================================

// FindUserByEmail busca um usuario pelo email
func (r *Repository) FindUserByEmail(email string) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("users")

	filter := bson.M{
		"email":      email,
		"deleted_at": nil,
	}

	var user domain.User
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// FindCompanyByCNPJ busca uma empresa pelo CNPJ
func (r *Repository) FindCompanyByCNPJ(cnpj string) (*domain.Company, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("companies")

	filter := bson.M{
		"cnpj":       cnpj,
		"deleted_at": nil,
	}

	var company domain.Company
	err := collection.FindOne(ctx, filter).Decode(&company)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("company not found")
		}
		return nil, err
	}

	return &company, nil
}

// FindCompanyByID busca uma empresa pelo ID
func (r *Repository) FindCompanyByID(companyID primitive.ObjectID) (*domain.Company, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("companies")

	filter := bson.M{
		"_id":        companyID,
		"deleted_at": nil,
	}

	var company domain.Company
	err := collection.FindOne(ctx, filter).Decode(&company)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("company not found")
		}
		return nil, err
	}

	return &company, nil
}

// FindCompanyAdmin busca o admin (gestor) de uma empresa
func (r *Repository) FindCompanyAdmin(companyID primitive.ObjectID) (*domain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("users")

	filter := bson.M{
		"company_id": companyID,
		"role":       "gestor",
		"deleted_at": nil,
	}

	var user domain.User
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("company admin not found")
		}
		return nil, err
	}

	return &user, nil
}

// CountUsers conta usuarios de uma empresa
func (r *Repository) CountUsers(companyID primitive.ObjectID) int {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("users")
	count, _ := collection.CountDocuments(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	})
	return int(count)
}

// CountTasks conta tarefas de uma empresa
func (r *Repository) CountTasks(companyID primitive.ObjectID) int {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("tasks")
	count, _ := collection.CountDocuments(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	})
	return int(count)
}

// CountUnits conta unidades de uma empresa
func (r *Repository) CountUnits(companyID primitive.ObjectID) int {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := r.db.Collection("units")
	count, _ := collection.CountDocuments(ctx, bson.M{
		"company_id": companyID,
		"deleted_at": nil,
	})
	return int(count)
}
