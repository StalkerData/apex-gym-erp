package auth_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/apex-gym-erp/backend/internal/platform/auth"
)

func TestPasswordHashing(t *testing.T) {
	password := "Admin123*"

	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("error generando hash: %v", err)
	}
	fmt.Printf("\n--- GENERATED HASH FOR Admin123* ---\n%s\n-----------------------------------\n", hash)

	match, err := auth.CheckPasswordHash(password, hash)
	if err != nil || !match {
		t.Errorf("esperaba que la contraseña coincidiera con el hash, got match=%v, err=%v", match, err)
	}

	matchWrong, err := auth.CheckPasswordHash("WrongPassword", hash)
	if err != nil || matchWrong {
		t.Errorf("esperaba que contraseña incorrecta fallara, got match=%v", matchWrong)
	}
}

func TestJWTGenerationAndValidation(t *testing.T) {
	secret := "test-jwt-secret-key-12345"
	userID := int64(1)
	email := "admin@apexgym.co"
	rolCodigo := "ADMIN"

	token, err := auth.GenerateToken(userID, email, rolCodigo, secret, 1*time.Hour)
	if err != nil {
		t.Fatalf("error generando token JWT: %v", err)
	}

	claims, err := auth.ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("error validando token JWT: %v", err)
	}

	if claims.UserID != userID || claims.Email != email || claims.RolCodigo != rolCodigo {
		t.Errorf("claims no coinciden: got %+v", claims)
	}

	_, err = auth.ValidateToken(token, "wrong-secret")
	if err == nil {
		t.Errorf("esperaba error al validar con secreto incorrecto")
	}
}
