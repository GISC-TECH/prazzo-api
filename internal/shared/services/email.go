package services

import (
	"fmt"
	"net/smtp"
	"strings"

	"prazzo-api/pkg/config"
)

// EmailService gerencia o envio de emails
type EmailService struct {
	config config.SMTPConfig
	appCfg config.AppConfig
}

// NewEmailService cria uma nova instância do serviço de email
func NewEmailService(smtpConfig config.SMTPConfig, appConfig config.AppConfig) *EmailService {
	return &EmailService{
		config: smtpConfig,
		appCfg: appConfig,
	}
}

// SendPasswordResetEmail envia email de recuperação de senha
func (s *EmailService) SendPasswordResetEmail(to, userName, token string) error {
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", s.appCfg.FrontendURL, token)

	subject := "Redefinicao de Senha - Prazzo"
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
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Prazzo</h1>
        </div>
        <div class="content">
            <h2>Ola, %s!</h2>
            <p>Recebemos uma solicitacao para redefinir sua senha.</p>
            <p>Clique no botao abaixo para criar uma nova senha:</p>
            <center>
                <a href="%s" class="button">Redefinir Senha</a>
            </center>
            <p>Se voce nao solicitou essa alteracao, ignore este email. Sua senha permanecera a mesma.</p>
            <p>Este link expira em 1 hora.</p>
        </div>
        <div class="footer">
            <p>Este email foi enviado automaticamente pelo sistema Prazzo.</p>
            <p>Se tiver duvidas, entre em contato com o suporte.</p>
        </div>
    </div>
</body>
</html>
`, userName, resetURL)

	return s.sendHTML(to, subject, body)
}

// SendPINRecoveryEmail envia email de recuperação de PIN
func (s *EmailService) SendPINRecoveryEmail(to, userName, token string) error {
	subject := "Recuperacao de PIN - Prazzo"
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
        .token { font-size: 32px; font-weight: bold; color: #00A79D; text-align: center; padding: 20px; background: white; border-radius: 5px; letter-spacing: 5px; }
        .footer { text-align: center; margin-top: 20px; font-size: 12px; color: #666; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Prazzo</h1>
        </div>
        <div class="content">
            <h2>Ola, %s!</h2>
            <p>Voce solicitou a recuperacao do seu PIN de acesso.</p>
            <p>Use o codigo abaixo para redefinir seu PIN:</p>
            <div class="token">%s</div>
            <p>Este codigo expira em 15 minutos.</p>
            <p>Se voce nao solicitou essa alteracao, ignore este email.</p>
        </div>
        <div class="footer">
            <p>Este email foi enviado automaticamente pelo sistema Prazzo.</p>
        </div>
    </div>
</body>
</html>
`, userName, token)

	return s.sendHTML(to, subject, body)
}

// SendWelcomeEmail envia email de boas-vindas para novos usuarios
func (s *EmailService) SendWelcomeEmail(to, userName, token string) error {
	firstAccessURL := fmt.Sprintf("%s/first-access?token=%s&email=%s", s.appCfg.FrontendURL, token, to)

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
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Bem-vindo ao Prazzo!</h1>
        </div>
        <div class="content">
            <h2>Ola, %s!</h2>
            <p>Sua conta foi criada com sucesso no sistema Prazzo.</p>
            <p>Para comecar a usar, clique no botao abaixo para definir sua senha:</p>
            <center>
                <a href="%s" class="button">Configurar Minha Conta</a>
            </center>
            <p>Este link expira em 24 horas.</p>
        </div>
        <div class="footer">
            <p>Este email foi enviado automaticamente pelo sistema Prazzo.</p>
        </div>
    </div>
</body>
</html>
`, userName, firstAccessURL)

	return s.sendHTML(to, subject, body)
}

// SendHTML envia um email HTML (metodo publico)
func (s *EmailService) SendHTML(to, subject, body string) error {
	return s.sendHTML(to, subject, body)
}

// GetFrontendURL retorna a URL do frontend
func (s *EmailService) GetFrontendURL() string {
	return s.appCfg.FrontendURL
}

// sendHTML envia um email HTML
func (s *EmailService) sendHTML(to, subject, body string) error {
	// Se SMTP nao estiver configurado, apenas loga (para desenvolvimento)
	if s.config.Host == "" || s.config.Host == "smtp.example.com" {
		fmt.Printf("[EMAIL] To: %s | Subject: %s\n", to, subject)
		fmt.Printf("[EMAIL] Body preview: %s...\n", body[:min(200, len(body))])
		return nil
	}

	from := s.config.From
	if from == "" {
		from = s.config.User
	}

	// Construir mensagem
	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	var msg strings.Builder
	for k, v := range headers {
		msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msg.WriteString("\r\n")
	msg.WriteString(body)

	// Configurar autenticacao
	auth := smtp.PlainAuth("", s.config.User, s.config.Password, s.config.Host)

	// Enviar email
	addr := fmt.Sprintf("%s:%s", s.config.Host, s.config.Port)
	err := smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	fmt.Printf("[EMAIL SENT] To: %s | Subject: %s\n", to, subject)
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
