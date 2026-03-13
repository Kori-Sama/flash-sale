package jwtx

import (
	"testing"
	"time"
)

func TestSignAndParse(t *testing.T) {
	secret := "secret"
	now := time.Now().UTC()
	token, err := Sign(secret, "user-1", "13800138000", now)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	claims, err := Parse(secret, token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.UserID != "user-1" || claims.Phone != "13800138000" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
