package chaos_infrastructure

import (
	"testing"

	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb"
	dbChaosInfra "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/database/mongodb/chaos_infrastructure"
	"github.com/stretchr/testify/assert"
)

func TestInfraDetailsToModelPreservesMetadata(t *testing.T) {
	infra := dbChaosInfra.ChaosInfraDetails{
		InfraID:       "infra-1",
		ProjectID:     "project-1",
		EnvironmentID: "env-1",
		PlatformName:  "GKE",
		IsActive:      true,
		ResourceDetails: mongodb.ResourceDetails{
			Name:        "my-infra",
			Description: "production cluster",
		},
		Audit: mongodb.Audit{
			CreatedAt: 1000,
			UpdatedAt: 2000,
			CreatedBy: mongodb.UserDetailResponse{UserID: "user-1", Username: "admin", Email: "admin@example.com"},
			UpdatedBy: mongodb.UserDetailResponse{UserID: "user-2", Username: "editor", Email: "editor@example.com"},
		},
	}

	got := infraDetailsToModel(infra)

	assert.Equal(t, "project-1", got.ProjectID)
	assert.Equal(t, "infra-1", got.InfraID)
	assert.Equal(t, "my-infra", got.Name)
	assert.Equal(t, "production cluster", *got.Description)
	assert.Equal(t, "1000", got.CreatedAt)
	assert.Equal(t, "2000", got.UpdatedAt)
	assert.Equal(t, "admin", got.CreatedBy.Username)
	assert.Equal(t, "user-1", got.CreatedBy.UserID)
	assert.Equal(t, "admin@example.com", got.CreatedBy.Email)
	assert.Equal(t, "editor", got.UpdatedBy.Username)
	assert.Equal(t, "user-2", got.UpdatedBy.UserID)
	assert.Equal(t, "editor@example.com", got.UpdatedBy.Email)
}
