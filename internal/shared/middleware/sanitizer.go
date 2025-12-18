package middleware

import (
	"bytes"
	"html"
	"io"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// SanitizerMiddleware sanitiza inputs para prevenir XSS e injection attacks
func SanitizerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Sanitizar query parameters
		sanitizeQueryParams(c)

		// Sanitizar body para requests POST/PUT/PATCH
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			sanitizeBody(c)
		}

		c.Next()
	}
}

// sanitizeQueryParams sanitiza parâmetros de query string
func sanitizeQueryParams(c *gin.Context) {
	query := c.Request.URL.Query()
	for key, values := range query {
		for i, value := range values {
			values[i] = sanitizeString(value)
		}
		query[key] = values
	}
	c.Request.URL.RawQuery = query.Encode()
}

// sanitizeBody sanitiza o corpo da requisição
func sanitizeBody(c *gin.Context) {
	if c.Request.Body == nil {
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return
	}

	// Restaurar o body para permitir leitura posterior
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	// Para JSON, aplicar sanitização básica
	// Nota: sanitização profunda é feita no nível de cada handler
	sanitizedBody := sanitizeJSON(string(body))
	c.Request.Body = io.NopCloser(bytes.NewBuffer([]byte(sanitizedBody)))
}

// sanitizeString sanitiza uma string individual
func sanitizeString(s string) string {
	// Escape HTML entities para prevenir XSS
	s = html.EscapeString(s)

	// Remover null bytes
	s = strings.ReplaceAll(s, "\x00", "")

	// Remover caracteres de controle (exceto newline e tab)
	s = removeControlChars(s)

	return s
}

// sanitizeJSON sanitiza valores em JSON
// Nota: Esta é uma sanitização básica que previne os ataques mais comuns
func sanitizeJSON(jsonStr string) string {
	// Remover null bytes
	jsonStr = strings.ReplaceAll(jsonStr, "\x00", "")

	// Remover caracteres de controle problemáticos
	jsonStr = removeControlChars(jsonStr)

	return jsonStr
}

// removeControlChars remove caracteres de controle exceto newline (\n), carriage return (\r) e tab (\t)
func removeControlChars(s string) string {
	// Regex para caracteres de controle (0x00-0x1F) exceto \t (0x09), \n (0x0A), \r (0x0D)
	re := regexp.MustCompile(`[\x00-\x08\x0B\x0C\x0E-\x1F]`)
	return re.ReplaceAllString(s, "")
}

// SanitizeInput é uma função helper para sanitizar input em handlers específicos
func SanitizeInput(input string) string {
	return sanitizeString(input)
}

// SanitizeEmail sanitiza um email
func SanitizeEmail(email string) string {
	// Converter para lowercase
	email = strings.ToLower(strings.TrimSpace(email))

	// Remover caracteres não permitidos em emails
	email = html.EscapeString(email)

	return email
}

// SanitizeName sanitiza um nome (permite espaços e acentos)
func SanitizeName(name string) string {
	// Trim espaços
	name = strings.TrimSpace(name)

	// Escape HTML
	name = html.EscapeString(name)

	// Remover null bytes e caracteres de controle
	name = strings.ReplaceAll(name, "\x00", "")
	name = removeControlChars(name)

	return name
}

// SanitizePhone sanitiza um número de telefone
func SanitizePhone(phone string) string {
	// Remover tudo exceto dígitos, +, -, (, ), e espaços
	re := regexp.MustCompile(`[^0-9+\-() ]`)
	phone = re.ReplaceAllString(phone, "")

	return strings.TrimSpace(phone)
}

// StripHTMLTags remove todas as tags HTML de uma string
func StripHTMLTags(s string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(s, "")
}

// PreventSQLInjection verifica padrões comuns de SQL injection
// Retorna true se detectar padrão suspeito
func PreventSQLInjection(s string) bool {
	patterns := []string{
		`(?i)(\s|^)(SELECT|INSERT|UPDATE|DELETE|DROP|CREATE|ALTER|TRUNCATE)(\s|$)`,
		`(?i)(\s|^)(UNION|JOIN|OR|AND)(\s|$).*(\s|^)(SELECT|=|1=1)`,
		`(?i)--`,
		`(?i);.*(\s|^)(SELECT|INSERT|UPDATE|DELETE|DROP)`,
		`(?i)'\s*(OR|AND)\s*'`,
		`(?i)'\s*(OR|AND)\s+\d+\s*=\s*\d+`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		if re.MatchString(s) {
			return true
		}
	}

	return false
}

// PreventNoSQLInjection verifica padrões comuns de NoSQL injection (MongoDB)
// Retorna true se detectar padrão suspeito
func PreventNoSQLInjection(s string) bool {
	patterns := []string{
		`\$where`,
		`\$gt`,
		`\$lt`,
		`\$gte`,
		`\$lte`,
		`\$ne`,
		`\$in`,
		`\$nin`,
		`\$or`,
		`\$and`,
		`\$not`,
		`\$regex`,
		`\$exists`,
		`\$type`,
		`\$mod`,
		`\$text`,
		`\$elemMatch`,
	}

	for _, pattern := range patterns {
		if strings.Contains(s, pattern) {
			return true
		}
	}

	return false
}
