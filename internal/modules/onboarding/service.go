package onboarding

import (
	"errors"
	"fmt"
	"time"

	"prazzo-api/internal/core/domain"
	"prazzo-api/internal/shared/services"
	"prazzo-api/internal/shared/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Service contem a logica de negocios do modulo de onboarding
type Service struct {
	repo         *Repository
	emailService *services.EmailService
}

// NewService cria uma nova instancia do service
func NewService(repo *Repository, emailService *services.EmailService) *Service {
	return &Service{
		repo:         repo,
		emailService: emailService,
	}
}

// ===============================================
// REGISTRO DE EMPRESA
// ===============================================

// RegisterCompany registra uma nova empresa com admin e subscription
func (s *Service) RegisterCompany(req *CompanyRegistrationRequest) (*CompanyRegistrationResponse, error) {
	// Validar plano
	plan := GetPlanByID(req.PlanID)
	if plan == nil {
		return nil, errors.New("invalid plan selected")
	}

	// Validar forca da senha
	if _, err := utils.ValidatePasswordStrength(req.AdminPassword); err != nil {
		return nil, err
	}

	// Hash da senha
	hashedPassword, err := utils.HashPassword(req.AdminPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now()
	trialEndsAt := now.AddDate(0, 0, DefaultTrialDays)

	// Preparar dados da empresa
	company := &domain.Company{
		ID:                 primitive.NewObjectID(),
		CreatedAt:          now,
		UpdatedAt:          now,
		Name:               req.CompanyName,
		Email:              req.AdminEmail,
		Phone:              req.Phone,
		Country:            "BR",
		Plan:               req.PlanID,
		MaxUsers:           plan.MaxUsers,
		MaxUnits:           plan.MaxUnits,
		MaxTasks:           plan.MaxTasks,
		MaxStorageMB:       plan.MaxStorageMB,
		Status:             "active",
		SubscriptionStatus: "trial",
		TrialEndsAt:        &trialEndsAt,
		MonthlyPrice:       plan.MonthlyPrice,
	}

	// Preparar dados do admin
	adminUser := &domain.User{
		ID:        primitive.NewObjectID(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      req.AdminName,
		Email:     req.AdminEmail,
		Password:  hashedPassword,
		Phone:     req.Phone,
		Role:      "gestor",
		Status:    "active",
	}

	// Preparar subscription
	subscription := &Subscription{
		ID:           primitive.NewObjectID(),
		PlanID:       req.PlanID,
		PlanName:     plan.Name,
		Status:       "trial",
		MonthlyPrice: plan.MonthlyPrice,
		TrialEndsAt:  &trialEndsAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	// Preparar onboarding progress
	onboarding := &OnboardingProgress{
		ID:              primitive.NewObjectID(),
		Steps:           CreateOnboardingSteps(),
		PercentComplete: 0,
		StartedAt:       now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	// Criar tudo em transacao
	registrationData := &CompanyRegistrationData{
		Company:      company,
		AdminUser:    adminUser,
		Subscription: subscription,
		Onboarding:   onboarding,
	}

	err = s.repo.CreateCompanyWithAdmin(registrationData)
	if err != nil {
		return nil, err
	}

	// Gerar tokens de autenticacao
	accessToken, err := utils.GenerateToken(
		adminUser.ID,
		adminUser.Email,
		adminUser.Role,
		company.ID,
		24, // 24 horas
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := utils.GenerateToken(
		adminUser.ID,
		adminUser.Email,
		adminUser.Role,
		company.ID,
		24*7, // 7 dias
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Enviar email de boas-vindas (async - nao bloquear o registro)
	go func() {
		if err := s.SendWelcomeEmail(adminUser.Email, adminUser.Name, company.Name); err != nil {
			fmt.Printf("Warning: failed to send welcome email to %s: %v\n", adminUser.Email, err)
		}
	}()

	return &CompanyRegistrationResponse{
		CompanyID:      company.ID.Hex(),
		AdminID:        adminUser.ID.Hex(),
		SubscriptionID: subscription.ID.Hex(),
		TrialEndsAt:    trialEndsAt,
		Token:          accessToken,
		RefreshToken:   refreshToken,
	}, nil
}

// ===============================================
// ONBOARDING PROGRESS
// ===============================================

// InitializeOnboarding cria os steps iniciais para uma empresa (caso nao existam)
func (s *Service) InitializeOnboarding(companyID primitive.ObjectID) (*OnboardingProgress, error) {
	// Verificar se ja existe
	existing, err := s.repo.GetOnboardingProgress(companyID)
	if err == nil {
		return existing, nil
	}

	// Criar novo
	now := time.Now()
	progress := &OnboardingProgress{
		ID:              primitive.NewObjectID(),
		CompanyID:       companyID,
		Steps:           CreateOnboardingSteps(),
		PercentComplete: 0,
		StartedAt:       now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	err = s.repo.CreateOnboardingProgress(progress)
	if err != nil {
		return nil, err
	}

	return progress, nil
}

// CompleteOnboardingStep marca um step como concluido
func (s *Service) CompleteOnboardingStep(companyID primitive.ObjectID, stepID string, metadata map[string]interface{}) error {
	// Validar step ID
	if !ValidateStepID(stepID) {
		return errors.New("invalid step ID")
	}

	return s.repo.UpdateOnboardingStep(companyID, stepID, true, metadata)
}

// GetOnboardingProgress retorna o progresso do onboarding
func (s *Service) GetOnboardingProgress(companyID primitive.ObjectID) (*OnboardingProgressResponse, error) {
	progress, err := s.repo.GetOnboardingProgress(companyID)
	if err != nil {
		return nil, err
	}

	return &OnboardingProgressResponse{
		CompanyID:       companyID.Hex(),
		Steps:           progress.Steps,
		PercentComplete: progress.PercentComplete,
		StartedAt:       progress.StartedAt,
		CompletedAt:     progress.CompletedAt,
	}, nil
}

// ===============================================
// TRIAL MANAGEMENT
// ===============================================

// CheckTrialStatus verifica o status do trial de uma empresa
func (s *Service) CheckTrialStatus(companyID primitive.ObjectID) (*TrialInfoResponse, error) {
	return s.repo.GetTrialInfo(companyID)
}

// ActivateAfterTrial ativa a subscription apos o trial
func (s *Service) ActivateAfterTrial(companyID primitive.ObjectID, paymentMethod string, billingInfo *BillingInfo) (*ActivationResponse, error) {
	// Validar empresa
	company, err := s.repo.FindCompanyByID(companyID)
	if err != nil {
		return nil, err
	}

	// Buscar subscription
	subscription, err := s.repo.GetSubscription(companyID)
	if err != nil {
		return nil, err
	}

	// Validar que esta em trial
	if subscription.Status != "trial" && subscription.Status != "expired" {
		return nil, errors.New("subscription is not in trial or expired status")
	}

	// Ativar subscription
	err = s.repo.ActivateSubscription(companyID, paymentMethod, billingInfo)
	if err != nil {
		return nil, err
	}

	// Buscar subscription atualizada
	subscription, err = s.repo.GetSubscription(companyID)
	if err != nil {
		return nil, err
	}

	// Enviar email de confirmacao
	admin, _ := s.repo.FindCompanyAdmin(companyID)
	if admin != nil {
		go func() {
			if err := s.SendActivationConfirmationEmail(admin.Email, admin.Name, company.Name); err != nil {
				fmt.Printf("Warning: failed to send activation email to %s: %v\n", admin.Email, err)
			}
		}()
	}

	return &ActivationResponse{
		CompanyID:       companyID.Hex(),
		SubscriptionID:  subscription.ID.Hex(),
		Status:          subscription.Status,
		NextBillingDate: *subscription.NextBillingDate,
		MonthlyPrice:    subscription.MonthlyPrice,
	}, nil
}

// GetPendingTrials retorna trials pendentes (para superadmin)
func (s *Service) GetPendingTrials(includeExpired bool) ([]PendingTrialResponse, error) {
	return s.repo.GetPendingTrials(includeExpired, 100)
}

// ExtendTrial estende o trial de uma empresa (superadmin)
func (s *Service) ExtendTrial(companyID, superAdminID primitive.ObjectID, days int, reason string) error {
	return s.repo.ExtendTrial(companyID, superAdminID, days, reason)
}

// DeactivateExpiredTrials desativa todos os trials expirados (job)
func (s *Service) DeactivateExpiredTrials() (int, error) {
	return s.repo.DeactivateExpiredTrials()
}

// SendTrialExpiringEmails envia emails para empresas com trial expirando
func (s *Service) SendTrialExpiringEmails() (int, error) {
	pendingTrials, err := s.repo.GetPendingTrials(false, 100)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, trial := range pendingTrials {
		if trial.DaysRemaining <= TrialExpiringDays && trial.DaysRemaining > 0 {
			err := s.SendTrialExpiringEmail(trial.AdminEmail, trial.AdminName, trial.CompanyName, trial.DaysRemaining)
			if err != nil {
				fmt.Printf("Warning: failed to send trial expiring email to %s: %v\n", trial.AdminEmail, err)
				continue
			}
			sent++
		}
	}

	return sent, nil
}

// ===============================================
// EMAIL METHODS
// ===============================================

// SendWelcomeEmail envia email de boas-vindas para nova empresa
func (s *Service) SendWelcomeEmail(to, userName, companyName string) error {
	subject := "Bem-vindo ao Prazzo!"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #00A79D; color: white; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .content { background-color: #f9f9f9; padding: 30px; border-radius: 0 0 8px 8px; }
        .button { display: inline-block; background-color: #00A79D; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; font-size: 12px; color: #666; }
        .highlight { background-color: #e8f5e9; padding: 15px; border-radius: 5px; margin: 15px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Bem-vindo ao Prazzo!</h1>
        </div>
        <div class="content">
            <h2>Ola, %s!</h2>
            <p>Sua empresa <strong>%s</strong> foi cadastrada com sucesso no Prazzo!</p>

            <div class="highlight">
                <strong>Seu trial gratuito de %d dias comecou!</strong>
                <p>Durante este periodo, voce tera acesso completo a todas as funcionalidades.</p>
            </div>

            <h3>Proximos passos:</h3>
            <ol>
                <li>Crie sua primeira unidade de negocio</li>
                <li>Convide seus colaboradores</li>
                <li>Configure suas primeiras tarefas</li>
            </ol>

            <center>
                <a href="%s/dashboard" class="button">Acessar o Prazzo</a>
            </center>

            <p>Qualquer duvida, estamos aqui para ajudar!</p>
        </div>
        <div class="footer">
            <p>Este email foi enviado automaticamente pelo sistema Prazzo.</p>
            <p>Se tiver duvidas, entre em contato com nosso suporte.</p>
        </div>
    </div>
</body>
</html>
`, userName, companyName, DefaultTrialDays, s.emailService.GetFrontendURL())

	return s.emailService.SendHTML(to, subject, body)
}

// SendTrialExpiringEmail envia email de trial expirando
func (s *Service) SendTrialExpiringEmail(to, userName, companyName string, daysRemaining int) error {
	subject := fmt.Sprintf("Seu trial do Prazzo expira em %d dias", daysRemaining)
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #FF9800; color: white; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .content { background-color: #f9f9f9; padding: 30px; border-radius: 0 0 8px 8px; }
        .button { display: inline-block; background-color: #00A79D; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; font-size: 12px; color: #666; }
        .warning { background-color: #fff3e0; padding: 15px; border-radius: 5px; margin: 15px 0; border-left: 4px solid #FF9800; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Seu trial esta acabando!</h1>
        </div>
        <div class="content">
            <h2>Ola, %s!</h2>

            <div class="warning">
                <strong>Atencao:</strong> O trial da empresa <strong>%s</strong> expira em <strong>%d dias</strong>.
            </div>

            <p>Para continuar usando o Prazzo e manter todos os seus dados, ative sua assinatura agora.</p>

            <h3>O que voce perde se nao ativar:</h3>
            <ul>
                <li>Acesso ao painel de gestao</li>
                <li>Acompanhamento de tarefas</li>
                <li>Notificacoes e relatorios</li>
            </ul>

            <center>
                <a href="%s/settings/subscription" class="button">Ativar Assinatura</a>
            </center>

            <p>Se tiver alguma duvida ou precisar de mais tempo, entre em contato conosco!</p>
        </div>
        <div class="footer">
            <p>Este email foi enviado automaticamente pelo sistema Prazzo.</p>
        </div>
    </div>
</body>
</html>
`, userName, companyName, daysRemaining, s.emailService.GetFrontendURL())

	return s.emailService.SendHTML(to, subject, body)
}

// SendActivationConfirmationEmail envia email de confirmacao de ativacao
func (s *Service) SendActivationConfirmationEmail(to, userName, companyName string) error {
	subject := "Assinatura Ativada - Prazzo"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .content { background-color: #f9f9f9; padding: 30px; border-radius: 0 0 8px 8px; }
        .button { display: inline-block; background-color: #00A79D; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 20px; font-size: 12px; color: #666; }
        .success { background-color: #e8f5e9; padding: 15px; border-radius: 5px; margin: 15px 0; border-left: 4px solid #4CAF50; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Assinatura Ativada!</h1>
        </div>
        <div class="content">
            <h2>Ola, %s!</h2>

            <div class="success">
                <strong>Parabens!</strong> A assinatura da empresa <strong>%s</strong> foi ativada com sucesso.
            </div>

            <p>Agora voce tem acesso completo a todas as funcionalidades do Prazzo.</p>

            <p>Voce recebera um email de cobranca todo mes antes da renovacao automatica.</p>

            <center>
                <a href="%s/dashboard" class="button">Acessar o Prazzo</a>
            </center>

            <p>Obrigado por escolher o Prazzo!</p>
        </div>
        <div class="footer">
            <p>Este email foi enviado automaticamente pelo sistema Prazzo.</p>
        </div>
    </div>
</body>
</html>
`, userName, companyName, s.emailService.GetFrontendURL())

	return s.emailService.SendHTML(to, subject, body)
}

// ===============================================
// TRIGGER METHODS (chamados por outros modulos)
// ===============================================

// TriggerUnitCreated marca o step de criar unidade como concluido
func (s *Service) TriggerUnitCreated(companyID primitive.ObjectID) {
	go func() {
		metadata := map[string]interface{}{
			"triggered_by": "unit_created",
			"triggered_at": time.Now(),
		}
		if err := s.CompleteOnboardingStep(companyID, StepCreateFirstUnit, metadata); err != nil {
			fmt.Printf("Warning: failed to complete onboarding step %s: %v\n", StepCreateFirstUnit, err)
		}
	}()
}

// TriggerUserInvited marca o step de convidar usuarios como concluido
func (s *Service) TriggerUserInvited(companyID primitive.ObjectID) {
	go func() {
		metadata := map[string]interface{}{
			"triggered_by": "user_invited",
			"triggered_at": time.Now(),
		}
		if err := s.CompleteOnboardingStep(companyID, StepInviteUsers, metadata); err != nil {
			fmt.Printf("Warning: failed to complete onboarding step %s: %v\n", StepInviteUsers, err)
		}
	}()
}

// TriggerTaskCreated marca o step de criar tarefa como concluido
func (s *Service) TriggerTaskCreated(companyID primitive.ObjectID) {
	go func() {
		metadata := map[string]interface{}{
			"triggered_by": "task_created",
			"triggered_at": time.Now(),
		}
		if err := s.CompleteOnboardingStep(companyID, StepCreateFirstTask, metadata); err != nil {
			fmt.Printf("Warning: failed to complete onboarding step %s: %v\n", StepCreateFirstTask, err)
		}
	}()
}

// TriggerTaskCompleted marca o step de concluir tarefa como concluido
func (s *Service) TriggerTaskCompleted(companyID primitive.ObjectID) {
	go func() {
		metadata := map[string]interface{}{
			"triggered_by": "task_completed",
			"triggered_at": time.Now(),
		}
		if err := s.CompleteOnboardingStep(companyID, StepCompleteFirstTask, metadata); err != nil {
			fmt.Printf("Warning: failed to complete onboarding step %s: %v\n", StepCompleteFirstTask, err)
		}
	}()
}

// TriggerSettingsConfigured marca o step de configurar como concluido
func (s *Service) TriggerSettingsConfigured(companyID primitive.ObjectID) {
	go func() {
		metadata := map[string]interface{}{
			"triggered_by": "settings_updated",
			"triggered_at": time.Now(),
		}
		if err := s.CompleteOnboardingStep(companyID, StepConfigureSettings, metadata); err != nil {
			fmt.Printf("Warning: failed to complete onboarding step %s: %v\n", StepConfigureSettings, err)
		}
	}()
}
