package utils

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "standard password",
			password: "SecurePassword123!",
			wantErr:  false,
		},
		{
			name:     "short password",
			password: "short",
			wantErr:  false,
		},
		{
			name:     "long password",
			password: "ThisIsAVeryLongPasswordThatShouldStillWorkFineWithBcrypt123!@#",
			wantErr:  false,
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  false,
		},
		{
			name:     "password with special characters",
			password: "P@$$w0rd!@#$%^&*()",
			wantErr:  false,
		},
		{
			name:     "password with unicode",
			password: "Senha123!áéíóú",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(tt.password)

			if (err != nil) != tt.wantErr {
				t.Errorf("HashPassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Hash should not be empty
				if hash == "" {
					t.Error("HashPassword() returned empty hash")
				}

				// Hash should be different from password
				if hash == tt.password {
					t.Error("HashPassword() returned hash equal to password")
				}

				// Hash should have bcrypt prefix
				if len(hash) < 4 || hash[:4] != "$2a$" {
					t.Errorf("HashPassword() hash doesn't have bcrypt prefix: %s", hash[:10])
				}
			}
		})
	}
}

func TestHashPassword_UniqueHashes(t *testing.T) {
	password := "SamePassword123!"

	hash1, err1 := HashPassword(password)
	hash2, err2 := HashPassword(password)

	if err1 != nil || err2 != nil {
		t.Fatalf("HashPassword() errors: err1=%v, err2=%v", err1, err2)
	}

	// Same password should produce different hashes (due to salt)
	if hash1 == hash2 {
		t.Error("HashPassword() produced identical hashes for same password (should be different due to salt)")
	}
}

func TestCheckPassword(t *testing.T) {
	password := "TestPassword123!"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() failed: %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
	}{
		{
			name:     "correct password",
			password: password,
			hash:     hash,
			want:     true,
		},
		{
			name:     "wrong password",
			password: "WrongPassword123!",
			hash:     hash,
			want:     false,
		},
		{
			name:     "empty password against valid hash",
			password: "",
			hash:     hash,
			want:     false,
		},
		{
			name:     "password against invalid hash",
			password: password,
			hash:     "invalid-hash",
			want:     false,
		},
		{
			name:     "password against empty hash",
			password: password,
			hash:     "",
			want:     false,
		},
		{
			name:     "case sensitive - wrong case",
			password: "testpassword123!",
			hash:     hash,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckPassword(tt.password, tt.hash)
			if got != tt.want {
				t.Errorf("CheckPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashPIN(t *testing.T) {
	tests := []struct {
		name    string
		pin     string
		wantErr bool
	}{
		{
			name:    "valid 6-digit PIN",
			pin:     "123456",
			wantErr: false,
		},
		{
			name:    "PIN with zeros",
			pin:     "000000",
			wantErr: false,
		},
		{
			name:    "PIN 999999",
			pin:     "999999",
			wantErr: false,
		},
		{
			name:    "empty PIN",
			pin:     "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPIN(tt.pin)

			if (err != nil) != tt.wantErr {
				t.Errorf("HashPIN() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && hash == "" {
				t.Error("HashPIN() returned empty hash")
			}
		})
	}
}

func TestCheckPIN(t *testing.T) {
	pin := "123456"
	hash, err := HashPIN(pin)
	if err != nil {
		t.Fatalf("HashPIN() failed: %v", err)
	}

	tests := []struct {
		name string
		pin  string
		hash string
		want bool
	}{
		{
			name: "correct PIN",
			pin:  pin,
			hash: hash,
			want: true,
		},
		{
			name: "wrong PIN",
			pin:  "654321",
			hash: hash,
			want: false,
		},
		{
			name: "similar PIN (one digit different)",
			pin:  "123457",
			hash: hash,
			want: false,
		},
		{
			name: "empty PIN",
			pin:  "",
			hash: hash,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckPIN(tt.pin, tt.hash)
			if got != tt.want {
				t.Errorf("CheckPIN() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashAndCheckPassword_Integration(t *testing.T) {
	passwords := []string{
		"SimplePass123!",
		"Complex@Password#2024$With%Many^Special&Chars*",
		"Short1!",
		"12345678901234567890",
		"ÁéÍóÚ123!@#",
	}

	for _, password := range passwords {
		t.Run(password, func(t *testing.T) {
			hash, err := HashPassword(password)
			if err != nil {
				t.Fatalf("HashPassword(%q) failed: %v", password, err)
			}

			if !CheckPassword(password, hash) {
				t.Errorf("CheckPassword() failed for password %q", password)
			}
		})
	}
}

func TestHashAndCheckPIN_Integration(t *testing.T) {
	pins := []string{
		"000000",
		"123456",
		"999999",
		"111111",
		"987654",
	}

	for _, pin := range pins {
		t.Run(pin, func(t *testing.T) {
			hash, err := HashPIN(pin)
			if err != nil {
				t.Fatalf("HashPIN(%q) failed: %v", pin, err)
			}

			if !CheckPIN(pin, hash) {
				t.Errorf("CheckPIN() failed for PIN %q", pin)
			}
		})
	}
}
