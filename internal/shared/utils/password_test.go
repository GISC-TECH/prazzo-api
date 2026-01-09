package utils

import (
	"testing"
)

func TestValidatePasswordStrength(t *testing.T) {
	tests := []struct {
		name           string
		password       string
		wantValid      bool
		wantErr        bool
		wantMinLength  bool
		wantUppercase  bool
		wantLowercase  bool
		wantNumber     bool
		wantSpecial    bool
	}{
		{
			name:          "valid password - all requirements met",
			password:      "SecurePass123!",
			wantValid:     true,
			wantErr:       false,
			wantMinLength: true,
			wantUppercase: true,
			wantLowercase: true,
			wantNumber:    true,
			wantSpecial:   true,
		},
		{
			name:          "valid password - exactly 12 characters",
			password:      "Abcdefgh12!@",
			wantValid:     true,
			wantErr:       false,
			wantMinLength: true,
			wantUppercase: true,
			wantLowercase: true,
			wantNumber:    true,
			wantSpecial:   true,
		},
		{
			name:          "valid password - long password",
			password:      "ThisIsAVeryLongSecurePassword123!@#",
			wantValid:     true,
			wantErr:       false,
			wantMinLength: true,
			wantUppercase: true,
			wantLowercase: true,
			wantNumber:    true,
			wantSpecial:   true,
		},
		{
			name:          "invalid - too short",
			password:      "Short1!",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: false,
			wantUppercase: true,
			wantLowercase: true,
			wantNumber:    true,
			wantSpecial:   true,
		},
		{
			name:          "invalid - no uppercase",
			password:      "nouppercase123!",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: true,
			wantUppercase: false,
			wantLowercase: true,
			wantNumber:    true,
			wantSpecial:   true,
		},
		{
			name:          "invalid - no lowercase",
			password:      "NOLOWERCASE123!",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: true,
			wantUppercase: true,
			wantLowercase: false,
			wantNumber:    true,
			wantSpecial:   true,
		},
		{
			name:          "invalid - no number",
			password:      "NoNumbersHere!!",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: true,
			wantUppercase: true,
			wantLowercase: true,
			wantNumber:    false,
			wantSpecial:   true,
		},
		{
			name:          "invalid - no special character",
			password:      "NoSpecialChar12",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: true,
			wantUppercase: true,
			wantLowercase: true,
			wantNumber:    true,
			wantSpecial:   false,
		},
		{
			name:          "invalid - empty password",
			password:      "",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: false,
			wantUppercase: false,
			wantLowercase: false,
			wantNumber:    false,
			wantSpecial:   false,
		},
		{
			name:          "invalid - only spaces",
			password:      "            ",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: true,
			wantUppercase: false,
			wantLowercase: false,
			wantNumber:    false,
			wantSpecial:   false,
		},
		{
			name:          "invalid - missing multiple requirements",
			password:      "short",
			wantValid:     false,
			wantErr:       true,
			wantMinLength: false,
			wantUppercase: false,
			wantLowercase: true,
			wantNumber:    false,
			wantSpecial:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ValidatePasswordStrength(tt.password)

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePasswordStrength() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if result.Valid != tt.wantValid {
				t.Errorf("ValidatePasswordStrength() Valid = %v, want %v", result.Valid, tt.wantValid)
			}

			if result.HasMinLength != tt.wantMinLength {
				t.Errorf("ValidatePasswordStrength() HasMinLength = %v, want %v", result.HasMinLength, tt.wantMinLength)
			}

			if result.HasUppercase != tt.wantUppercase {
				t.Errorf("ValidatePasswordStrength() HasUppercase = %v, want %v", result.HasUppercase, tt.wantUppercase)
			}

			if result.HasLowercase != tt.wantLowercase {
				t.Errorf("ValidatePasswordStrength() HasLowercase = %v, want %v", result.HasLowercase, tt.wantLowercase)
			}

			if result.HasNumber != tt.wantNumber {
				t.Errorf("ValidatePasswordStrength() HasNumber = %v, want %v", result.HasNumber, tt.wantNumber)
			}

			if result.HasSpecialChar != tt.wantSpecial {
				t.Errorf("ValidatePasswordStrength() HasSpecialChar = %v, want %v", result.HasSpecialChar, tt.wantSpecial)
			}
		})
	}
}

func TestValidatePasswordStrength_ErrorMessages(t *testing.T) {
	// Test that appropriate error messages are returned
	result, _ := ValidatePasswordStrength("short")

	expectedErrors := 4 // min length, uppercase, number, special
	if len(result.Errors) != expectedErrors {
		t.Errorf("ValidatePasswordStrength() returned %d errors, want %d", len(result.Errors), expectedErrors)
	}
}

func TestIsSpecialChar(t *testing.T) {
	tests := []struct {
		name string
		char rune
		want bool
	}{
		{"exclamation", '!', true},
		{"at sign", '@', true},
		{"hash", '#', true},
		{"dollar", '$', true},
		{"percent", '%', true},
		{"caret", '^', true},
		{"ampersand", '&', true},
		{"asterisk", '*', true},
		{"open paren", '(', true},
		{"close paren", ')', true},
		{"underscore", '_', true},
		{"plus", '+', true},
		{"minus", '-', true},
		{"equals", '=', true},
		{"open bracket", '[', true},
		{"close bracket", ']', true},
		{"open brace", '{', true},
		{"close brace", '}', true},
		{"pipe", '|', true},
		{"semicolon", ';', true},
		{"colon", ':', true},
		{"comma", ',', true},
		{"period", '.', true},
		{"less than", '<', true},
		{"greater than", '>', true},
		{"question", '?', true},
		{"slash", '/', true},
		{"backslash", '\\', true},
		{"tilde", '~', true},
		{"backtick", '`', true},
		{"single quote", '\'', true},
		{"double quote", '"', true},
		{"letter a", 'a', false},
		{"letter Z", 'Z', false},
		{"number 5", '5', false},
		{"space", ' ', false},
		{"tab", '\t', false},
		{"newline", '\n', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSpecialChar(tt.char)
			if got != tt.want {
				t.Errorf("isSpecialChar(%c) = %v, want %v", tt.char, got, tt.want)
			}
		})
	}
}

func TestGetPasswordRequirements(t *testing.T) {
	requirements := GetPasswordRequirements()

	if len(requirements) != 5 {
		t.Errorf("GetPasswordRequirements() returned %d requirements, want 5", len(requirements))
	}

	// Verify all requirements are non-empty strings
	for i, req := range requirements {
		if req == "" {
			t.Errorf("GetPasswordRequirements()[%d] is empty", i)
		}
	}
}

func TestMinPasswordLength(t *testing.T) {
	if MinPasswordLength != 12 {
		t.Errorf("MinPasswordLength = %d, want 12", MinPasswordLength)
	}
}
