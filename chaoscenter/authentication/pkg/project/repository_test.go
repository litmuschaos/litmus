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
			_, members := projectStateFilters(mt, tc.timestamp, tc.deactivate)
			var member bson.M
			require.NoError(mt, members.Lookup("$elemMatch").Unmarshal(&member))
			require.Equal(mt, "target", member["user_id"])
			require.Equal(mt, bson.M{"$eq": string(entities.RoleOwner)}, member["role"])
			require.Equal(mt, string(entities.AcceptedInvitation), member["invitation"], "only accepted Owners can change project visibility")
		})
	}
}

func TestUpdateProjectStateChecksRemainingOwners(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("deactivate", func(mt *mtest.T) {
		_, members := projectStateFilters(mt, 123, true)
		owner, ok := members.Lookup("$not", "$elemMatch").DocumentOK()
		require.True(mt, ok, "the hide filter must exclude projects with an active, accepted Owner")
		require.Equal(mt, string(entities.RoleOwner), owner.Lookup("role").StringValue())
		require.Equal(mt, string(entities.AcceptedInvitation), owner.Lookup("invitation").StringValue())

		var timestamps []*int64
		require.NoError(mt, owner.Lookup("deactivated_at", "$in").Unmarshal(&timestamps))
		require.ElementsMatch(mt, []*int64{nil, new(int64)}, timestamps)
	})
	mt.Run("reactivate", func(mt *mtest.T) {
		_, members := projectStateFilters(mt, 0, false)
		require.True(mt, members.Lookup("$not").IsZero(), "reactivation must not depend on other Owners")
	})
}

func TestUpdateProjectStateLimitsMembershipUpdateToUserProjects(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	want := bson.M{"members.user_id": "target"}
	mt.Run("deactivate", func(mt *mtest.T) {
		filter, _ := projectStateFilters(mt, 123, true)
		require.Equal(mt, want, filter)
	})
	mt.Run("reactivate", func(mt *mtest.T) {
		filter, _ := projectStateFilters(mt, 0, false)
		require.Equal(mt, want, filter)
	})
}

func projectStateFilters(mt *mtest.T, timestamp int64, deactivate bool) (bson.M, bson.Raw) {
	mt.Helper()
	mt.AddMockResponses(mtest.CreateSuccessResponse(), mtest.CreateSuccessResponse())
	repo := project.NewRepo(mt.Coll)
	require.NoError(mt, repo.UpdateProjectState(mt.Context(), "target", timestamp, deactivate))

	events := mt.GetAllStartedEvents()
	require.Len(mt, events, 2)
	// The visibility check must see the target's updated membership timestamp.
	membership := events[0].Command.Lookup("updates", "0").Document()
	require.Equal(mt, timestamp, membership.Lookup("u", "$set", "members.$[elem].deactivated_at").AsInt64())
	require.Equal(mt, "target", membership.Lookup("arrayFilters", "0", "elem.user_id").StringValue())
	var filter bson.M
	require.NoError(mt, membership.Lookup("q").Unmarshal(&filter))

	visibility := events[1].Command.Lookup("updates", "0").Document()
	require.Equal(mt, deactivate, visibility.Lookup("u", "$set", "is_removed").Boolean())
	return filter, visibility.Lookup("q", "members").Document()
}
