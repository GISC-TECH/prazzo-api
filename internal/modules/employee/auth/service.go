package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"prazzo-api/internal/core/domain"
	"prazzo-api/internal/shared/services"
	"prazzo-api/internal/shared/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Service struct {
	repo         *Repository
	emailService *services.EmailService
}

func NewService(repo *Repository, emailService *services.EmailService) *Service {
	return &Service{
		repo:         repo,
		emailService: emailService,
	}
}

// GetAllUnits retorna todas as unidades disponíveis
func (s *Service) GetAllUnits(ctx context.Context) ([]domain.Unit, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return s.repo.GetAllUnits(ctx)
}

// GetUsersByUnitID retorna todos os usuários de uma unidade
func (s *Service) GetUsersByUnitID(ctx context.Context, unitID primitive.ObjectID) ([]domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Verificar se a unidade existe
	_, err := s.repo.GetUnitByID(ctx, unitID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetUsersByUnitID(ctx, unitID)
}

// LoginWithPIN autentica um usuário com PIN
func (s *Service) LoginWithPIN(ctx context.Context, req PINLoginRequest) (*LoginResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar usuário por email e unidade
	user, err := s.repo.GetUserByEmailAndUnitID(ctx, req.Email, req.UnitID)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Verificar se o usuário está ativo
	if !user.IsActive() {
		return nil, errors.New("user is not active")
	}

	// Verificar se o usuário é colaborador
	if !user.IsEmployee() {
		return nil, errors.New("invalid user role")
	}

	// Verificar PIN
	if user.PIN == "" {
		return nil, errors.New("PIN not configured for this user")
	}

	if !utils.CheckPIN(req.PIN, user.PIN) {
		return nil, errors.New("invalid credentials")
	}

	// Atualizar último login
	if err := s.repo.UpdateUserLastLogin(ctx, user.ID); err != nil {
		return nil, err
	}

	// Gerar token JWT (24 horas para colaboradores)
	token, err := utils.GenerateToken(user.ID, user.Email, user.Role, user.CompanyID, 24)
	if err != nil {
		return nil, err
	}

	// Limpar senha/PIN antes de retornar
	user.Password = ""
	user.PIN = ""

	return &LoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// LoginAsGuest cria um usuário temporário em modo visitante
func (s *Service) LoginAsGuest(ctx context.Context, req GuestLoginRequest) (*LoginResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Verificar se a unidade existe
	unit, err := s.repo.GetUnitByID(ctx, req.UnitID)
	if err != nil {
		return nil, err
	}

	// Criar usuário guest temporário
	guestEmail := fmt.Sprintf("guest_%s_%d@prazzo.temp",
		generateRandomString(8),
		time.Now().Unix())

	guestUser := &domain.User{
		Name:      req.Name,
		Email:     guestEmail,
		Role:      "employee",
		Status:    "active",
		IsGuest:   true,
		CompanyID: unit.CompanyID,
		UnitID:    req.UnitID,
	}

	if err := s.repo.CreateUser(ctx, guestUser); err != nil {
		return nil, err
	}

	// Gerar token JWT com validade curta (24h)
	token, err := utils.GenerateToken(guestUser.ID, guestUser.Email, guestUser.Role, guestUser.CompanyID, 24)
	if err != nil {
		return nil, err
	}

	// Limpar dados sensíveis
	guestUser.Password = ""
	guestUser.PIN = ""

	return &LoginResponse{
		Token: token,
		User:  guestUser,
	}, nil
}

// Register realiza o auto-cadastro de um colaborador
func (s *Service) Register(ctx context.Context, req RegisterRequest) (*LoginResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Verificar se a unidade existe
	unit, err := s.repo.GetUnitByID(ctx, req.UnitID)
	if err != nil {
		return nil, err
	}

	// Verificar se o email já existe
	exists, err := s.repo.CheckEmailExists(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email already registered")
	}

	// Hash do PIN
	hashedPIN, err := utils.HashPIN(req.PIN)
	if err != nil {
		return nil, err
	}

	// Criar novo usuário
	newUser := &domain.User{
		Name:      req.Name,
		Email:     req.Email,
		Phone:     req.Phone,
		PIN:       hashedPIN,
		Role:      "employee",
		Status:    "active",
		CompanyID: unit.CompanyID,
		UnitID:    req.UnitID,
		IsGuest:   false,
	}

	if err := s.repo.CreateUser(ctx, newUser); err != nil {
		return nil, err
	}

	// Gerar token JWT
	token, err := utils.GenerateToken(newUser.ID, newUser.Email, newUser.Role, newUser.CompanyID, 24)
	if err != nil {
		return nil, err
	}

	// Limpar dados sensíveis
	newUser.Password = ""
	newUser.PIN = ""

	return &LoginResponse{
		Token: token,
		User:  newUser,
	}, nil
}

// ForgotPIN inicia o processo de reset de PIN
func (s *Service) ForgotPIN(ctx context.Context, req ForgotPINRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar usuário por email
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		// Por segurança, não revelar se o email existe ou não
		return nil
	}

	// Invalidar tokens antigos
	if err := s.repo.InvalidateOldResetTokens(ctx, user.ID); err != nil {
		return err
	}

	// Gerar token de reset (6 dígitos)
	resetToken := generateNumericToken(6)

	// Criar registro de token de reset
	tokenRecord := &domain.PasswordResetToken{
		UserID:    user.ID,
		Token:     resetToken,
		ExpiresAt: time.Now().Add(15 * time.Minute), // 15 minutos de validade
	}

	if err := s.repo.CreateResetToken(ctx, tokenRecord); err != nil {
		return err
	}

	// Enviar token de recuperação por email
	if err := s.emailService.SendPINRecoveryEmail(user.Email, user.Name, resetToken); err != nil {
		fmt.Printf("Warning: failed to send PIN recovery email to %s: %v\n", user.Email, err)
		// Não falhar a operação se o email não for enviado
		// O token ainda foi criado e pode ser usado
	}

	return nil
}

// VerifyPINToken verifica se o token de reset é válido
func (s *Service) VerifyPINToken(ctx context.Context, req VerifyPINTokenRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar token
	token, err := s.repo.GetResetTokenByToken(ctx, req.Token)
	if err != nil {
		return errors.New("invalid or expired token")
	}

	// Verificar se o token é válido
	if !token.IsValid() {
		return errors.New("invalid or expired token")
	}

	return nil
}

// ResetPIN redefine o PIN do usuário
func (s *Service) ResetPIN(ctx context.Context, req ResetPINRequest) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Buscar token
	token, err := s.repo.GetResetTokenByToken(ctx, req.Token)
	if err != nil {
		return errors.New("invalid or expired token")
	}

	// Verificar se o token é válido
	if !token.IsValid() {
		return errors.New("invalid or expired token")
	}

	// Hash do novo PIN
	hashedPIN, err := utils.HashPIN(req.NewPIN)
	if err != nil {
		return err
	}

	// Atualizar PIN do usuário
	if err := s.repo.UpdateUserPIN(ctx, token.UserID, hashedPIN); err != nil {
		return err
	}

	// Marcar token como usado
	if err := s.repo.MarkTokenAsUsed(ctx, token.ID); err != nil {
		return err
	}

	return nil
}

// generateRandomString gera uma string aleatória
func generateRandomString(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)[:length]
}

// generateNumericToken gera um token numérico de N dígitos
func generateNumericToken(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "000000"
	}

	token := ""
	for _, b := range bytes {
		token += fmt.Sprintf("%d", b%10)
	}

	return token[:length]
}
