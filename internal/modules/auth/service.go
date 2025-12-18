package auth

import (
	"errors"
	"fmt"
	"time"

	"prazzo-api/internal/core/domain"
	"prazzo-api/internal/shared/services"
	"prazzo-api/internal/shared/utils"
)

// Service contém a lógica de negócios de autenticação
type Service struct {
	repo         *Repository
	emailService *services.EmailService
}

// NewService cria uma nova instância do service
func NewService(repo *Repository, emailService *services.EmailService) *Service {
	return &Service{
		repo:         repo,
		emailService: emailService,
	}
}

// AuthenticateUser autentica um usuário e retorna o usuário e tokens
func (s *Service) AuthenticateUser(email, password string) (*domain.User, string, string, error) {
	// Buscar usuário por email
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return nil, "", "", errors.New("invalid credentials")
	}

	// Verificar se o usuário está ativo
	if !user.IsActive() {
		return nil, "", "", errors.New("user account is inactive")
	}

	// Verificar senha
	if !utils.CheckPassword(password, user.Password) {
		return nil, "", "", errors.New("invalid credentials")
	}

	// Gerar access token (válido por 24 horas)
	accessToken, err := utils.GenerateToken(user.ID, user.Email, user.Role, user.CompanyID, 24)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	// Gerar refresh token (válido por 7 dias)
	refreshToken, err := utils.GenerateToken(user.ID, user.Email, user.Role, user.CompanyID, 24*7)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Atualizar último login
	if err := s.repo.UpdateLastLogin(user.ID); err != nil {
		// Log error but don't fail authentication
		fmt.Printf("Warning: failed to update last login for user %s: %v\n", user.ID.Hex(), err)
	}

	return user, accessToken, refreshToken, nil
}

// GenerateResetToken gera um token de redefinição de senha e envia por email
func (s *Service) GenerateResetToken(email string) (string, error) {
	// Buscar usuário
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		// Retornar sucesso mesmo se o usuário não existir (segurança)
		return "", nil
	}

	// Verificar se o usuário está ativo
	if !user.IsActive() {
		return "", nil
	}

	// Invalidar tokens antigos
	if err := s.repo.InvalidateOldPasswordResetTokens(user.ID); err != nil {
		return "", fmt.Errorf("failed to invalidate old tokens: %w", err)
	}

	// Criar novo token
	token, err := s.repo.CreatePasswordResetToken(user.ID)
	if err != nil {
		return "", fmt.Errorf("failed to create reset token: %w", err)
	}

	// Enviar email com o token de recuperação
	if err := s.emailService.SendPasswordResetEmail(email, user.Name, token); err != nil {
		fmt.Printf("Warning: failed to send password reset email to %s: %v\n", email, err)
		// Não falhar a operação se o email não for enviado
		// O token ainda foi criado e pode ser usado
	}

	return token, nil
}

// ResetPassword redefine a senha usando o token
func (s *Service) ResetPassword(token, newPassword string) error {
    // Validar força da senha
	if _, err := utils.ValidatePasswordStrength(newPassword); err != nil {
		return err
	}

	// Buscar token
	resetToken, err := s.repo.FindPasswordResetToken(token)
	if err != nil {
		return errors.New("invalid or expired token")
	}

	// Verificar se o token é válido
	if !resetToken.IsValid() {
		return errors.New("invalid or expired token")
	}

	// Buscar usuário
	user, err := s.repo.FindUserByID(resetToken.UserID)
	if err != nil {
		return errors.New("user not found")
	}

	// Hash da nova senha
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Atualizar senha
	user.Password = hashedPassword
	if err := s.repo.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Marcar token como usado
	if err := s.repo.MarkTokenAsUsed(resetToken.ID); err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Warning: failed to mark token as used: %v\n", err)
	}

	return nil
}

// RefreshAccessToken gera um novo access token a partir de um refresh token
func (s *Service) RefreshAccessToken(refreshToken string) (string, string, error) {
	// Validar refresh token
	claims, err := utils.ValidateToken(refreshToken)
	if err != nil {
		return "", "", errors.New("invalid or expired refresh token")
	}

	// Converter UserID string para ObjectID
	userID, err := utils.GetUserIDFromClaims(claims)
	if err != nil {
		return "", "", errors.New("invalid user ID in token")
	}

	// Buscar usuário
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return "", "", errors.New("user not found")
	}

	// Verificar se o usuário está ativo
	if !user.IsActive() {
		return "", "", errors.New("user account is inactive")
	}

	// Gerar novo access token (válido por 24 horas)
	newAccessToken, err := utils.GenerateToken(user.ID, user.Email, user.Role, user.CompanyID, 24)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	// Gerar novo refresh token (válido por 7 dias)
	newRefreshToken, err := utils.GenerateToken(user.ID, user.Email, user.Role, user.CompanyID, 24*7)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return newAccessToken, newRefreshToken, nil
}

// ValidateToken valida um token e retorna os claims
func (s *Service) ValidateToken(tokenString string) (*utils.Claims, error) {
	claims, err := utils.ValidateToken(tokenString)
	if err != nil {
		return nil, errors.New("invalid or expired token")
	}
	return claims, nil
}

// FirstAccess processa o primeiro acesso de um usuário
func (s *Service) FirstAccess(email, token, newPassword, name, phone string) (*domain.User, string, string, error) {
	// Validar força da senha
	if _, err := utils.ValidatePasswordStrength(newPassword); err != nil {
		return nil, "", "", err
	}

	// Buscar token de redefinição
	resetToken, err := s.repo.FindPasswordResetToken(token)
	if err != nil {
		return nil, "", "", errors.New("invalid or expired token")
	}

	// Verificar se o token é válido
	if !resetToken.IsValid() {
		return nil, "", "", errors.New("invalid or expired token")
	}

	// Buscar usuário
	user, err := s.repo.FindUserByID(resetToken.UserID)
	if err != nil {
		return nil, "", "", errors.New("user not found")
	}

	// Verificar se o email corresponde
	if user.Email != email {
		return nil, "", "", errors.New("email does not match")
	}

	// Hash da nova senha
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to hash password: %w", err)
	}

	// Atualizar dados do usuário
	user.Password = hashedPassword
	user.Name = name
	if phone != "" {
		user.Phone = phone
	}
	user.Status = "active"
	now := time.Now()
	user.LastLoginAt = &now

	if err := s.repo.UpdateUser(user); err != nil {
		return nil, "", "", fmt.Errorf("failed to update user: %w", err)
	}

	// Marcar token como usado
	if err := s.repo.MarkTokenAsUsed(resetToken.ID); err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Warning: failed to mark token as used: %v\n", err)
	}

	// Gerar tokens de autenticação
	accessToken, err := utils.GenerateToken(user.ID, user.Email, user.Role, user.CompanyID, 24)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := utils.GenerateToken(user.ID, user.Email, user.Role, user.CompanyID, 24*7)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return user, accessToken, refreshToken, nil
}

// Logout realiza o logout do usuário (pode ser expandido para blacklist de tokens)
func (s *Service) Logout(userID string) error {
	// Por enquanto, apenas retorna sucesso
	// Em uma implementação mais robusta, você pode:
	// - Adicionar o token a uma blacklist
	// - Registrar o logout em um log de auditoria
	// - Invalidar sessões ativas
	fmt.Printf("User %s logged out\n", userID)
	return nil
}
