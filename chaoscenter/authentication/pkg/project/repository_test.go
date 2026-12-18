package project_test

import (
	"testing"

	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/entities"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/project"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestUpdateProjectStateRequiresAcceptedOwner(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	for _, tc := range []struct {
		name       string
		timestamp  int64
		deactivate bool
	}{
		{"deactivate", 123, true},
		{"reactivate", 0, false},
	} {
		mt.Run(tc.name, func(mt *mtest.T) {
			mt.AddMockResponses(mtest.CreateSuccessResponse(), mtest.CreateSuccessResponse())
			repo := project.NewRepo(mt.Coll)
			require.NoError(mt, repo.UpdateProjectState(mt.Context(), "target", tc.timestamp, tc.deactivate))

			for _, event := range mt.GetAllStartedEvents() {
				removed, ok := event.Command.Lookup("updates", "0", "u", "$set", "is_removed").BooleanOK()
				if !ok {
					continue
				}
				require.Equal(mt, tc.deactivate, removed)

				var member bson.M
				err := event.Command.Lookup("updates", "0", "q", "members", "$elemMatch").Unmarshal(&member)
				require.NoError(mt, err)
				require.Equal(mt, "target", member["user_id"])
				require.Equal(mt, bson.M{"$eq": string(entities.RoleOwner)}, member["role"])
				require.Equal(mt, string(entities.AcceptedInvitation), member["invitation"], "only accepted Owners can change project visibility")
				return
			}
			mt.Fatal("missing project visibility update")
		})
	}
}
