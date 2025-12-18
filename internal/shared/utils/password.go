package utils

import (
	"errors"
	"unicode"
)

// PasswordValidationResult contém os resultados da validação de senha
type PasswordValidationResult struct {
	Valid           bool     `json:"valid"`
	Errors          []string `json:"errors,omitempty"`
	HasMinLength    bool     `json:"has_min_length"`
	HasUppercase    bool     `json:"has_uppercase"`
	HasLowercase    bool     `json:"has_lowercase"`
	HasNumber       bool     `json:"has_number"`
	HasSpecialChar  bool     `json:"has_special_char"`
}

const (
	MinPasswordLength = 12
)

// ValidatePasswordStrength valida a força da senha
// Requisitos:
// - Mínimo 12 caracteres
// - Pelo menos 1 letra maiúscula
// - Pelo menos 1 letra minúscula
// - Pelo menos 1 número
// - Pelo menos 1 caractere especial (!@#$%^&*()_+-=[]{}|;:,.<>?)
func ValidatePasswordStrength(password string) (*PasswordValidationResult, error) {
	result := &PasswordValidationResult{
		Valid:  true,
		Errors: []string{},
	}

	// Verificar comprimento mínimo
	if len(password) >= MinPasswordLength {
		result.HasMinLength = true
	} else {
		result.Errors = append(result.Errors, "A senha deve ter no mínimo 12 caracteres")
	}

	// Verificar cada caractere
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			result.HasUppercase = true
		case unicode.IsLower(char):
			result.HasLowercase = true
		case unicode.IsNumber(char):
			result.HasNumber = true
		case isSpecialChar(char):
			result.HasSpecialChar = true
		}
	}

	// Adicionar erros para requisitos não atendidos
	if !result.HasUppercase {
		result.Errors = append(result.Errors, "A senha deve conter pelo menos 1 letra maiúscula")
	}
	if !result.HasLowercase {
		result.Errors = append(result.Errors, "A senha deve conter pelo menos 1 letra minúscula")
	}
	if !result.HasNumber {
		result.Errors = append(result.Errors, "A senha deve conter pelo menos 1 número")
	}
	if !result.HasSpecialChar {
		result.Errors = append(result.Errors, "A senha deve conter pelo menos 1 caractere especial (!@#$%^&*)")
	}

	// Definir se a senha é válida
	result.Valid = result.HasMinLength && result.HasUppercase && result.HasLowercase && result.HasNumber && result.HasSpecialChar

	if !result.Valid {
		return result, errors.New("a senha não atende aos requisitos de segurança")
	}

	return result, nil
}

// isSpecialChar verifica se o caractere é um caractere especial permitido
func isSpecialChar(char rune) bool {
	specialChars := "!@#$%^&*()_+-=[]{}|;:,.<>?/\\~`'\""
	for _, sc := range specialChars {
		if char == sc {
			return true
		}
	}
	return false
}

// GetPasswordRequirements retorna os requisitos de senha em formato legível
func GetPasswordRequirements() []string {
	return []string{
		"Mínimo de 12 caracteres",
		"Pelo menos 1 letra maiúscula (A-Z)",
		"Pelo menos 1 letra minúscula (a-z)",
		"Pelo menos 1 número (0-9)",
		"Pelo menos 1 caractere especial (!@#$%^&*)",
	}
}
