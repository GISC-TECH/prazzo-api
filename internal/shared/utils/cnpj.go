package utils

import (
	"regexp"
	"strconv"
	"strings"
)

// ValidateCNPJ valida um CNPJ brasileiro
// Aceita CNPJs com ou sem formatacao (00.000.000/0000-00 ou 00000000000000)
func ValidateCNPJ(cnpj string) bool {
	// Remover caracteres nao numericos
	cnpj = regexp.MustCompile(`[^0-9]`).ReplaceAllString(cnpj, "")

	// CNPJ deve ter 14 digitos
	if len(cnpj) != 14 {
		return false
	}

	// Verificar se todos os digitos sao iguais (invalido)
	allSame := true
	for i := 1; i < len(cnpj); i++ {
		if cnpj[i] != cnpj[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return false
	}

	// Calcular primeiro digito verificador
	weights1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i, w := range weights1 {
		digit, _ := strconv.Atoi(string(cnpj[i]))
		sum += digit * w
	}
	remainder := sum % 11
	firstDigit := 0
	if remainder >= 2 {
		firstDigit = 11 - remainder
	}

	// Verificar primeiro digito
	actualFirstDigit, _ := strconv.Atoi(string(cnpj[12]))
	if firstDigit != actualFirstDigit {
		return false
	}

	// Calcular segundo digito verificador
	weights2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum = 0
	for i, w := range weights2 {
		digit, _ := strconv.Atoi(string(cnpj[i]))
		sum += digit * w
	}
	remainder = sum % 11
	secondDigit := 0
	if remainder >= 2 {
		secondDigit = 11 - remainder
	}

	// Verificar segundo digito
	actualSecondDigit, _ := strconv.Atoi(string(cnpj[13]))
	return secondDigit == actualSecondDigit
}

// FormatCNPJ formata um CNPJ para o formato padrao (00.000.000/0000-00)
func FormatCNPJ(cnpj string) string {
	// Remover caracteres nao numericos
	cnpj = regexp.MustCompile(`[^0-9]`).ReplaceAllString(cnpj, "")

	if len(cnpj) != 14 {
		return cnpj
	}

	return cnpj[0:2] + "." + cnpj[2:5] + "." + cnpj[5:8] + "/" + cnpj[8:12] + "-" + cnpj[12:14]
}

// CleanCNPJ remove formatacao do CNPJ, mantendo apenas numeros
func CleanCNPJ(cnpj string) string {
	return regexp.MustCompile(`[^0-9]`).ReplaceAllString(cnpj, "")
}

// NormalizeCNPJ limpa e valida um CNPJ, retornando erro se invalido
func NormalizeCNPJ(cnpj string) (string, bool) {
	cleaned := CleanCNPJ(strings.TrimSpace(cnpj))
	if !ValidateCNPJ(cleaned) {
		return "", false
	}
	return cleaned, true
}
