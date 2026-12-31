package services

import (
	"testing"

	"github.com/golang-jwt/jwt/v4"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/authConfig"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/entities"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/session"
)

type fakeAuthConfigRepository struct {
	authConfig.Repository
}

func (fakeAuthConfigRepository) GetConfig(string) (*authConfig.AuthConfig, error) {
	return &authConfig.AuthConfig{Key: "salt", Value: "test-secret"}, nil
}

type fakeApiTokenRepository struct {
	session.ApiTokenRepository
	tokens map[string]*entities.ApiToken
}

func (f *fakeApiTokenRepository) CreateApiToken(token *entities.ApiToken) error {
	f.tokens[token.Token] = token
	return nil
}

type fakeRevokedTokenRepository struct {
	session.RevokedTokenRepository
	revoked map[string]bool
}

func (f *fakeRevokedTokenRepository) RevokeToken(token *entities.RevokedToken) error {
	f.revoked[token.Token] = true
	return nil
}

func (f *fakeRevokedTokenRepository) IsTokenRevoked(token string) bool {
	return f.revoked[token]
}

func TestCreateApiTokenUniqueJTI(t *testing.T) { // distinct tokens, independent revocation
	service := &applicationService{
		authConfigRepo:         fakeAuthConfigRepository{},
		apiTokenRepository:     &fakeApiTokenRepository{tokens: map[string]*entities.ApiToken{}},
		revokedTokenRepository: &fakeRevokedTokenRepository{revoked: map[string]bool{}},
	}
	user := &entities.User{ID: "user-1", Username: "tester", Role: entities.RoleUser}
	request := entities.ApiTokenInput{Name: "test-token", DaysUntilExpiration: 30}

	first, err := service.CreateApiToken(user, request)
	if err != nil {
		t.Fatalf("creating first token: %v", err)
	}
	second, err := service.CreateApiToken(user, request)
	if err != nil {
		t.Fatalf("creating second token: %v", err)
	}
	if first == "" || second == "" {
		t.Fatal("expected non-empty tokens")
	}
	if first == second {
		t.Fatal("expected tokens created with identical input to differ")
	}

	jtis := make([]string, 0, 2)
	for _, tokenString := range []string{first, second} {
		parsed, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte("test-secret"), nil
		})
		if err != nil {
			t.Fatalf("parsing token: %v", err)
		}
		claims, ok := parsed.Claims.(jwt.MapClaims)
		if !ok {
			t.Fatal("expected map claims")
		}
		jti, ok := claims["jti"].(string)
		if !ok || jti == "" {
			t.Fatal("expected a non-empty jti claim")
		}
		jtis = append(jtis, jti)
	}
	if jtis[0] == jtis[1] {
		t.Fatal("expected jti claims to differ")
	}

	for _, tokenString := range []string{first, second} {
		if _, err := service.ValidateToken(tokenString); err != nil {
			t.Fatalf("validating token: %v", err)
		}
	}

	if err := service.RevokeToken(first); err != nil {
		t.Fatalf("revoking first token: %v", err)
	}
	if _, err := service.ValidateToken(first); err == nil {
		t.Fatal("expected revoked token to be invalid")
	}
	if _, err := service.ValidateToken(second); err != nil {
		t.Fatalf("expected second token to remain valid: %v", err)
	}
}
