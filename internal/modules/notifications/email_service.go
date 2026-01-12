package notifications

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"

	"prazzo-api/pkg/config"
	"prazzo-api/pkg/logger"
)

// EmailService handles email sending
type EmailService struct {
	config    config.SMTPConfig
	templates map[string]*template.Template
}

// NewEmailService creates a new email service
func NewEmailService(cfg config.SMTPConfig) *EmailService {
	service := &EmailService{
		config:    cfg,
		templates: make(map[string]*template.Template),
	}

	// Initialize default templates
	service.initDefaultTemplates()

	return service
}

// initDefaultTemplates initializes built-in email templates
func (s *EmailService) initDefaultTemplates() {
	// Task assigned template
	s.templates["task_assigned"] = template.Must(template.New("task_assigned").Parse(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Nova Tarefa Atribuida</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #2563eb;">Nova Tarefa Atribuida</h2>
        <p>Ola {{.UserName}},</p>
        <p>Voce recebeu uma nova tarefa:</p>
        <div style="background-color: #f3f4f6; padding: 15px; border-radius: 8px; margin: 20px 0;">
            <h3 style="margin: 0 0 10px 0;">{{.TaskTitle}}</h3>
            <p style="margin: 0; color: #6b7280;">{{.TaskDescription}}</p>
        </div>
        <p>
            <a href="{{.TaskURL}}" style="display: inline-block; background-color: #2563eb; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">
                Ver Tarefa
            </a>
        </p>
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 20px 0;">
        <p style="color: #6b7280; font-size: 12px;">
            Este e-mail foi enviado automaticamente pelo Prazzo.
        </p>
    </div>
</body>
</html>
`))

	// Task overdue template
	s.templates["task_overdue"] = template.Must(template.New("task_overdue").Parse(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Tarefa Atrasada</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #dc2626;">Tarefa Atrasada</h2>
        <p>Ola {{.UserName}},</p>
        <p>A seguinte tarefa esta atrasada:</p>
        <div style="background-color: #fef2f2; padding: 15px; border-radius: 8px; margin: 20px 0; border-left: 4px solid #dc2626;">
            <h3 style="margin: 0 0 10px 0;">{{.TaskTitle}}</h3>
            <p style="margin: 0; color: #6b7280;">Prazo: {{.DueDate}}</p>
        </div>
        <p>
            <a href="{{.TaskURL}}" style="display: inline-block; background-color: #dc2626; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">
                Ver Tarefa
            </a>
        </p>
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 20px 0;">
        <p style="color: #6b7280; font-size: 12px;">
            Este e-mail foi enviado automaticamente pelo Prazzo.
        </p>
    </div>
</body>
</html>
`))

	// Ticket reply template
	s.templates["ticket_reply"] = template.Must(template.New("ticket_reply").Parse(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Nova Resposta no Ticket</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #2563eb;">Nova Resposta no Ticket</h2>
        <p>Ola {{.UserName}},</p>
        <p>O seu ticket recebeu uma nova resposta:</p>
        <div style="background-color: #f3f4f6; padding: 15px; border-radius: 8px; margin: 20px 0;">
            <h3 style="margin: 0 0 10px 0;">{{.TicketSubject}}</h3>
            <p style="margin: 0; color: #6b7280;">{{.ReplyMessage}}</p>
        </div>
        <p>
            <a href="{{.TicketURL}}" style="display: inline-block; background-color: #2563eb; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">
                Ver Ticket
            </a>
        </p>
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 20px 0;">
        <p style="color: #6b7280; font-size: 12px;">
            Este e-mail foi enviado automaticamente pelo Prazzo.
        </p>
    </div>
</body>
</html>
`))

	// Broadcast template
	s.templates["broadcast"] = template.Must(template.New("broadcast").Parse(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>{{.Title}}</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #2563eb;">{{.Title}}</h2>
        <div style="background-color: #f3f4f6; padding: 15px; border-radius: 8px; margin: 20px 0;">
            <p style="margin: 0;">{{.Message}}</p>
        </div>
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 20px 0;">
        <p style="color: #6b7280; font-size: 12px;">
            Este e-mail foi enviado automaticamente pelo Prazzo.
        </p>
    </div>
</body>
</html>
`))

	// Welcome template
	s.templates["welcome"] = template.Must(template.New("welcome").Parse(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Bem-vindo ao Prazzo</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #2563eb;">Bem-vindo ao Prazzo!</h2>
        <p>Ola {{.UserName}},</p>
        <p>Sua conta foi criada com sucesso. Agora voce pode gerenciar suas tarefas e prazos de forma eficiente.</p>
        <p>
            <a href="{{.LoginURL}}" style="display: inline-block; background-color: #2563eb; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">
                Acessar Plataforma
            </a>
        </p>
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 20px 0;">
        <p style="color: #6b7280; font-size: 12px;">
            Este e-mail foi enviado automaticamente pelo Prazzo.
        </p>
    </div>
</body>
</html>
`))

	// Password reset template
	s.templates["password_reset"] = template.Must(template.New("password_reset").Parse(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Redefinir Senha</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #2563eb;">Redefinir Senha</h2>
        <p>Ola {{.UserName}},</p>
        <p>Recebemos uma solicitacao para redefinir sua senha. Clique no botao abaixo para criar uma nova senha:</p>
        <p>
            <a href="{{.ResetURL}}" style="display: inline-block; background-color: #2563eb; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">
                Redefinir Senha
            </a>
        </p>
        <p style="color: #6b7280; font-size: 14px;">
            Este link expira em 1 hora. Se voce nao solicitou a redefinicao de senha, ignore este e-mail.
        </p>
        <hr style="border: none; border-top: 1px solid #e5e7eb; margin: 20px 0;">
        <p style="color: #6b7280; font-size: 12px;">
            Este e-mail foi enviado automaticamente pelo Prazzo.
        </p>
    </div>
</body>
</html>
`))
}

// SendEmail sends a simple email
func (s *EmailService) SendEmail(to, subject, body string) error {
	return s.sendEmail(to, subject, body, false)
}

// SendHTMLEmail sends an HTML email
func (s *EmailService) SendHTMLEmail(to, subject, body string) error {
	return s.sendEmail(to, subject, body, true)
}

// SendTemplateEmail sends an email using a template
func (s *EmailService) SendTemplateEmail(to, templateName string, data map[string]interface{}) error {
	tmpl, exists := s.templates[templateName]
	if !exists {
		return fmt.Errorf("template '%s' not found", templateName)
	}

	var bodyBuffer bytes.Buffer
	if err := tmpl.Execute(&bodyBuffer, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	subject := ""
	if s, ok := data["Subject"].(string); ok {
		subject = s
	} else if s, ok := data["Title"].(string); ok {
		subject = s
	}

	return s.SendHTMLEmail(to, subject, bodyBuffer.String())
}

// sendEmail is the internal method that sends emails
func (s *EmailService) sendEmail(to, subject, body string, isHTML bool) error {
	// Skip if SMTP is not configured
	if s.config.Host == "" || s.config.User == "" {
		logger.Warn("SMTP not configured, skipping email send")
		return nil
	}

	from := s.config.From
	if from == "" {
		from = s.config.User
	}

	// Build email headers
	var msg strings.Builder
	msg.WriteString(fmt.Sprintf("From: %s\r\n", from))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", to))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))

	if isHTML {
		msg.WriteString("MIME-Version: 1.0\r\n")
		msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	} else {
		msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	}

	msg.WriteString("\r\n")
	msg.WriteString(body)

	// Send email
	addr := fmt.Sprintf("%s:%s", s.config.Host, s.config.Port)
	auth := smtp.PlainAuth("", s.config.User, s.config.Password, s.config.Host)

	// Use TLS for secure connection
	tlsConfig := &tls.Config{
		InsecureSkipVerify: false,
		ServerName:         s.config.Host,
	}

	// Try TLS connection first (port 465)
	if s.config.Port == "465" {
		return s.sendEmailTLS(addr, auth, from, to, msg.String(), tlsConfig)
	}

	// Use STARTTLS for port 587
	return s.sendEmailStartTLS(addr, auth, from, to, msg.String(), tlsConfig)
}

// sendEmailTLS sends email using direct TLS connection
func (s *EmailService) sendEmailTLS(addr string, auth smtp.Auth, from, to, msg string, tlsConfig *tls.Config) error {
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("failed to dial TLS: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.config.Host)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer client.Close()

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to open data writer: %w", err)
	}

	if _, err := w.Write([]byte(msg)); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return client.Quit()
}

// sendEmailStartTLS sends email using STARTTLS
func (s *EmailService) sendEmailStartTLS(addr string, auth smtp.Auth, from, to, msg string, tlsConfig *tls.Config) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("failed to dial SMTP: %w", err)
	}
	defer client.Close()

	// Try STARTTLS
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("failed to start TLS: %w", err)
		}
	}

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("failed to set recipient: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to open data writer: %w", err)
	}

	if _, err := w.Write([]byte(msg)); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return client.Quit()
}

// SendTaskAssignedEmail sends a task assigned email
func (s *EmailService) SendTaskAssignedEmail(to, userName, taskTitle, taskDescription, taskURL string) error {
	data := map[string]interface{}{
		"Subject":         "Nova Tarefa Atribuida",
		"UserName":        userName,
		"TaskTitle":       taskTitle,
		"TaskDescription": taskDescription,
		"TaskURL":         taskURL,
	}
	return s.SendTemplateEmail(to, "task_assigned", data)
}

// SendTaskOverdueEmail sends a task overdue email
func (s *EmailService) SendTaskOverdueEmail(to, userName, taskTitle, dueDate, taskURL string) error {
	data := map[string]interface{}{
		"Subject":   "Tarefa Atrasada",
		"UserName":  userName,
		"TaskTitle": taskTitle,
		"DueDate":   dueDate,
		"TaskURL":   taskURL,
	}
	return s.SendTemplateEmail(to, "task_overdue", data)
}

// SendTicketReplyEmail sends a ticket reply email
func (s *EmailService) SendTicketReplyEmail(to, userName, ticketSubject, replyMessage, ticketURL string) error {
	data := map[string]interface{}{
		"Subject":       "Nova Resposta no Ticket",
		"UserName":      userName,
		"TicketSubject": ticketSubject,
		"ReplyMessage":  replyMessage,
		"TicketURL":     ticketURL,
	}
	return s.SendTemplateEmail(to, "ticket_reply", data)
}

// SendWelcomeEmail sends a welcome email
func (s *EmailService) SendWelcomeEmail(to, userName, loginURL string) error {
	data := map[string]interface{}{
		"Subject":  "Bem-vindo ao Prazzo",
		"UserName": userName,
		"LoginURL": loginURL,
	}
	return s.SendTemplateEmail(to, "welcome", data)
}

// SendPasswordResetEmail sends a password reset email
func (s *EmailService) SendPasswordResetEmail(to, userName, resetURL string) error {
	data := map[string]interface{}{
		"Subject":  "Redefinir Senha",
		"UserName": userName,
		"ResetURL": resetURL,
	}
	return s.SendTemplateEmail(to, "password_reset", data)
}

// SendBroadcastEmail sends a broadcast email
func (s *EmailService) SendBroadcastEmail(to, title, message string) error {
	data := map[string]interface{}{
		"Title":   title,
		"Message": message,
	}
	return s.SendTemplateEmail(to, "broadcast", data)
}
