package chaoshub

import (
	"context"
	"strings"
	"testing"

	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/graph/model"
)

func stringPointer(value string) *string {
	return &value
}

func TestAddChaosHubRejectsPrivateHubWithoutCredentials(t *testing.T) {
	tests := []struct {
		name    string
		request model.CreateChaosHubRequest
		wantErr string
	}{
		{
			name: "token authentication without a token",
			request: model.CreateChaosHubRequest{
				IsPrivate: true,
				AuthType:  model.AuthTypeToken,
			},
			wantErr: "token is required",
		},
		{
			name: "basic authentication without a user name",
			request: model.CreateChaosHubRequest{
				IsPrivate: true,
				AuthType:  model.AuthTypeBasic,
				Password:  stringPointer("password"),
			},
			wantErr: "userName is required",
		},
		{
			name: "basic authentication without a password",
			request: model.CreateChaosHubRequest{
				IsPrivate: true,
				AuthType:  model.AuthTypeBasic,
				UserName:  stringPointer("user"),
			},
			wantErr: "password is required",
		},
		{
			name: "ssh authentication without a private key",
			request: model.CreateChaosHubRequest{
				IsPrivate: true,
				AuthType:  model.AuthTypeSSH,
			},
			wantErr: "sshPrivateKey is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// A nil operator is safe here: validation must reject the request
			// before AddChaosHub reaches any persistence code.
			service := &chaosHubService{}
			hub, err := service.AddChaosHub(context.Background(), test.request, "project-id")
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if hub != nil {
				t.Fatalf("expected no hub to be returned, got %+v", hub)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("expected error containing %q, got %q", test.wantErr, err.Error())
			}
		})
	}
}

func TestValidateChaosHubCredentialsAcceptsCompleteCredentials(t *testing.T) {
	tests := []struct {
		name    string
		request model.CreateChaosHubRequest
	}{
		{
			name: "public hub",
			request: model.CreateChaosHubRequest{
				IsPrivate: false,
				AuthType:  model.AuthTypeNone,
			},
		},
		{
			name: "token authentication",
			request: model.CreateChaosHubRequest{
				IsPrivate: true,
				AuthType:  model.AuthTypeToken,
				Token:     stringPointer("token"),
			},
		},
		{
			name: "basic authentication",
			request: model.CreateChaosHubRequest{
				IsPrivate: true,
				AuthType:  model.AuthTypeBasic,
				UserName:  stringPointer("user"),
				Password:  stringPointer("password"),
			},
		},
		{
			name: "ssh authentication",
			request: model.CreateChaosHubRequest{
				IsPrivate:     true,
				AuthType:      model.AuthTypeSSH,
				SSHPrivateKey: stringPointer("private-key"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validateChaosHubCredentials(test.request); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
