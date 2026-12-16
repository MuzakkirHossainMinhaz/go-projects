package controllers

import (
	"TodoAPI/src/auth"
	"testing"
	"time"
)

func TestNormalizeEmail(t *testing.T) {
	if got := normalizeEmail("  User@Example.COM "); got != "user@example.com" {
		t.Fatalf("normalizeEmail() = %q, want %q", got, "user@example.com")
	}
}

func TestValidateRegisterRequest(t *testing.T) {
	tests := []struct {
		name    string
		request registerRequest
		wantErr bool
	}{
		{
			name: "valid",
			request: registerRequest{
				Username: "minhaz",
				Email:    "minhaz@example.com",
				Password: "secure-password",
			},
			wantErr: false,
		},
		{
			name: "short username",
			request: registerRequest{
				Username: "ab",
				Email:    "ab@example.com",
				Password: "secure-password",
			},
			wantErr: true,
		},
		{
			name: "invalid email",
			request: registerRequest{
				Username: "minhaz",
				Email:    "not-an-email",
				Password: "secure-password",
			},
			wantErr: true,
		},
		{
			name: "short password",
			request: registerRequest{
				Username: "minhaz",
				Email:    "minhaz@example.com",
				Password: "short",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegisterRequest(tt.request)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateRegisterRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTokenServiceSignAndParse(t *testing.T) {
	service, err := auth.NewTokenService("test-secret", 2*time.Hour, true)
	if err != nil {
		t.Fatalf("NewTokenService() error = %v", err)
	}
	token, _, err := service.Sign("507f1f77bcf86cd799439011")
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	userID, err := service.Parse(token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if userID != "507f1f77bcf86cd799439011" {
		t.Fatalf("Parse() userID = %q", userID)
	}
}

func TestTokenServiceRejectsInvalidConfiguration(t *testing.T) {
	if _, err := auth.NewTokenService("", time.Hour, false); err == nil {
		t.Fatal("NewTokenService() should reject an empty key")
	}
}
