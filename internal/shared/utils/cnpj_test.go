package utils

import (
	"testing"
)

func TestValidateCNPJ(t *testing.T) {
	tests := []struct {
		name     string
		cnpj     string
		expected bool
	}{
		// CNPJs validos
		{"CNPJ valido sem formatacao", "11222333000181", true},
		{"CNPJ valido com formatacao", "11.222.333/0001-81", true},
		{"CNPJ valido Petrobras", "33000167000101", true},
		{"CNPJ valido Banco do Brasil", "00000000000191", true},

		// CNPJs invalidos
		{"CNPJ muito curto", "1234567890", false},
		{"CNPJ muito longo", "123456789012345", false},
		{"CNPJ com todos digitos iguais", "11111111111111", false},
		{"CNPJ com digito verificador errado", "11222333000182", false},
		{"CNPJ vazio", "", false},
		{"CNPJ apenas zeros", "00000000000000", false},
		{"CNPJ com letras", "11222333000A81", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateCNPJ(tt.cnpj)
			if result != tt.expected {
				t.Errorf("ValidateCNPJ(%q) = %v, esperado %v", tt.cnpj, result, tt.expected)
			}
		})
	}
}

func TestFormatCNPJ(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"CNPJ sem formatacao", "11222333000181", "11.222.333/0001-81"},
		{"CNPJ ja formatado", "11.222.333/0001-81", "11.222.333/0001-81"},
		{"CNPJ parcial", "112223", "112223"},
		{"CNPJ vazio", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatCNPJ(tt.input)
			if result != tt.expected {
				t.Errorf("FormatCNPJ(%q) = %q, esperado %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestCleanCNPJ(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"CNPJ formatado", "11.222.333/0001-81", "11222333000181"},
		{"CNPJ sem formatacao", "11222333000181", "11222333000181"},
		{"CNPJ com espacos", "11 222 333 0001 81", "11222333000181"},
		{"CNPJ vazio", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CleanCNPJ(tt.input)
			if result != tt.expected {
				t.Errorf("CleanCNPJ(%q) = %q, esperado %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestNormalizeCNPJ(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedCNPJ  string
		expectedValid bool
	}{
		{"CNPJ valido formatado", "11.222.333/0001-81", "11222333000181", true},
		{"CNPJ valido sem formatacao", "11222333000181", "11222333000181", true},
		{"CNPJ invalido", "11222333000182", "", false},
		{"CNPJ vazio", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, valid := NormalizeCNPJ(tt.input)
			if valid != tt.expectedValid {
				t.Errorf("NormalizeCNPJ(%q) valid = %v, esperado %v", tt.input, valid, tt.expectedValid)
			}
			if result != tt.expectedCNPJ {
				t.Errorf("NormalizeCNPJ(%q) = %q, esperado %q", tt.input, result, tt.expectedCNPJ)
			}
		})
	}
}
