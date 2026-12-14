package project_test

import (
	"context"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/entities"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/project"
	"github.com/litmuschaos/litmus/chaoscenter/authentication/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const testMongoURIEnv = "LITMUS_TEST_MONGO_URI"

func setupTestRepo(t *testing.T) project.Repository {
	t.Helper()

	uri := os.Getenv(testMongoURIEnv)
	if uri == "" {
		t.Skipf("%s is not set; skipping MongoDB repository concurrency tests", testMongoURIEnv)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err)
	require.NoError(t, client.Ping(ctx, nil))

	dbName := "litmus_project_repo_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	db := client.Database(dbName)

	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanCancel()
		_ = db.Drop(cleanCtx)
		_ = client.Disconnect(cleanCtx)
	})

	return project.NewRepo(db.Collection("project"))
}

func int64Ptr(v int64) *int64 {
	return &v
}

func rolePtr(r entities.MemberRole) *entities.MemberRole {
	return &r
}

func newProjectDoc(id string, isRemoved bool, members ...*entities.Member) *entities.Project {
	return &entities.Project{
		ID:      id,
		Name:    "project-" + id,
		Members: members,
		Audit: entities.Audit{
			IsRemoved: isRemoved,
			CreatedBy: entities.UserDetailResponse{
				UserID:   "owner-a",
				Username: "owner-a",
			},
		},
	}
}

func countActiveOwners(p *entities.Project) int {
	n := 0
	for _, m := range p.Members {
		if m.Role == entities.RoleOwner && m.Invitation == entities.AcceptedInvitation && (m.DeactivatedAt == nil || *m.DeactivatedAt == 0) {
			n++
		}
	}
	return n
}

func TestRepository_GetProjectOwnersAndGetOwnerProjects(t *testing.T) {
	repo := setupTestRepo(t)

	projActive := newProjectDoc("proj-active", false,
		&entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
		&entities.Member{UserID: "owner-reactivated", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation, DeactivatedAt: int64Ptr(0)},
		&entities.Member{UserID: "owner-deactivated", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation, DeactivatedAt: int64Ptr(1700000000000)},
		&entities.Member{UserID: "owner-pending", Role: entities.RoleOwner, Invitation: entities.PendingInvitation},
		&entities.Member{UserID: "owner-exited", Role: entities.RoleOwner, Invitation: entities.ExitedProject},
	)
	projExited := newProjectDoc("proj-exited", false,
		&entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.ExitedProject},
		&entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
	)
	projPending := newProjectDoc("proj-pending", false,
		&entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.PendingInvitation},
		&entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
	)
	projRemoved := newProjectDoc("proj-removed", true,
		&entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
	)
	require.NoError(t, repo.CreateProject(projActive))
	require.NoError(t, repo.CreateProject(projExited))
	require.NoError(t, repo.CreateProject(projPending))
	require.NoError(t, repo.CreateProject(projRemoved))

	owners, err := repo.GetProjectOwners(projActive.ID)
	require.NoError(t, err)
	ownerIDs := make([]string, 0, len(owners))
	for _, o := range owners {
		ownerIDs = append(ownerIDs, o.UserID)
	}
	assert.ElementsMatch(t, []string{"owner-a", "owner-reactivated"}, ownerIDs)

	ownerProjects, err := repo.GetOwnerProjects(context.Background(), "owner-a")
	require.NoError(t, err)
	projectIDs := make([]string, 0, len(ownerProjects))
	for _, p := range ownerProjects {
		projectIDs = append(projectIDs, p.ID)
	}
	assert.Equal(t, []string{"proj-active"}, projectIDs)
}

func TestRepository_AtomicLastOwnerGuard(t *testing.T) {
	repo := setupTestRepo(t)

	proj := newProjectDoc("proj-sole", false,
		&entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
		&entities.Member{UserID: "owner-deactivated", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation, DeactivatedAt: int64Ptr(1700000000000)},
		&entities.Member{UserID: "owner-pending", Role: entities.RoleOwner, Invitation: entities.PendingInvitation},
		&entities.Member{UserID: "editor-exited", Role: entities.RoleEditor, Invitation: entities.ExitedProject},
	)
	require.NoError(t, repo.CreateProject(proj))

	assert.ErrorIs(t, repo.RemoveInvitation(proj.ID, "owner-a", entities.AcceptedInvitation), utils.ErrLastProjectOwner)
	assert.ErrorIs(t, repo.UpdateMemberRole(proj.ID, "owner-a", rolePtr(entities.RoleEditor)), utils.ErrLastProjectOwner)
	assert.ErrorIs(t, repo.UpdateInvite(proj.ID, "owner-a", entities.ExitedProject, nil), utils.ErrLastProjectOwner)

	// Non-existent or exited targets must NOT be misclassified as ErrLastProjectOwner.
	assert.ErrorIs(t, repo.RemoveInvitation(proj.ID, "outsider-d", entities.AcceptedInvitation), utils.ErrProjectMemberNotFound)
	assert.ErrorIs(t, repo.UpdateMemberRole(proj.ID, "outsider-d", rolePtr(entities.RoleViewer)), utils.ErrProjectMemberNotFound)
	assert.ErrorIs(t, repo.UpdateMemberRole(proj.ID, "editor-exited", rolePtr(entities.RoleViewer)), utils.ErrProjectMemberNotFound)
	assert.ErrorIs(t, repo.RemoveInvitation("non-existent-project", "owner-a", entities.AcceptedInvitation), utils.ErrProjectNotFound)

	// Cancelling pending Owner invitation and re-selecting Owner on sole owner must succeed.
	require.NoError(t, repo.UpdateMemberRole(proj.ID, "owner-a", rolePtr(entities.RoleOwner)))
	require.NoError(t, repo.RemoveInvitation(proj.ID, "owner-pending", entities.PendingInvitation))

	stored, err := repo.GetProjectByProjectID(proj.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, countActiveOwners(stored))
}

func TestRepository_ConcurrentOwnerOperations(t *testing.T) {
	const iterations = 15

	runTwoOwnerRace := func(
		t *testing.T,
		name string,
		op1 func(repo project.Repository, projID string) error,
		op2 func(repo project.Repository, projID string) error,
	) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			repo := setupTestRepo(t)

			for i := 0; i < iterations; i++ {
				projID := "proj-race-" + uuid.NewString()
				require.NoError(t, repo.CreateProject(newProjectDoc(projID, false,
					&entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
					&entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
				)))

				var successes int32
				var lastOwnerErrs int32
				start := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(2)

				run := func(op func(project.Repository, string) error) {
					defer wg.Done()
					<-start
					err := op(repo, projID)
					if err == nil {
						atomic.AddInt32(&successes, 1)
					} else if assert.ErrorIs(t, err, utils.ErrLastProjectOwner) {
						atomic.AddInt32(&lastOwnerErrs, 1)
					}
				}

				go run(op1)
				go run(op2)

				close(start)
				wg.Wait()

				stored, err := repo.GetProjectByProjectID(projID)
				require.NoError(t, err)
				require.Equal(t, int32(1), successes, "iteration %d: expected exactly 1 operation to succeed", i)
				require.Equal(t, int32(1), lastOwnerErrs, "iteration %d: expected the losing operation to fail with ErrLastProjectOwner", i)
				require.Equal(t, 1, countActiveOwners(stored), "iteration %d: expected exactly 1 active owner to remain", i)
			}
		})
	}

	runTwoOwnerRace(t, "concurrent mutual removal (A removes B while B removes A)",
		func(repo project.Repository, projID string) error {
			return repo.RemoveInvitation(projID, "owner-b", entities.AcceptedInvitation)
		},
		func(repo project.Repository, projID string) error {
			return repo.RemoveInvitation(projID, "owner-a", entities.AcceptedInvitation)
		},
	)

	runTwoOwnerRace(t, "concurrent leave (A leaves while B leaves)",
		func(repo project.Repository, projID string) error {
			return repo.UpdateInvite(projID, "owner-a", entities.ExitedProject, nil)
		},
		func(repo project.Repository, projID string) error {
			return repo.UpdateInvite(projID, "owner-b", entities.ExitedProject, nil)
		},
	)

	runTwoOwnerRace(t, "concurrent demotion (A demotes B while B demotes A)",
		func(repo project.Repository, projID string) error {
			return repo.UpdateMemberRole(projID, "owner-b", rolePtr(entities.RoleEditor))
		},
		func(repo project.Repository, projID string) error {
			return repo.UpdateMemberRole(projID, "owner-a", rolePtr(entities.RoleEditor))
		},
	)

	runTwoOwnerRace(t, "concurrent leave and demotion (A leaves while B demotes B)",
		func(repo project.Repository, projID string) error {
			return repo.UpdateInvite(projID, "owner-a", entities.ExitedProject, nil)
		},
		func(repo project.Repository, projID string) error {
			return repo.UpdateMemberRole(projID, "owner-b", rolePtr(entities.RoleEditor))
		},
	)

	runTwoOwnerRace(t, "concurrent leave and removal (A leaves while B is removed)",
		func(repo project.Repository, projID string) error {
			return repo.UpdateInvite(projID, "owner-a", entities.ExitedProject, nil)
		},
		func(repo project.Repository, projID string) error {
			return repo.RemoveInvitation(projID, "owner-b", entities.AcceptedInvitation)
		},
	)

	t.Run("three owners leaving simultaneously keeps exactly one active owner", func(t *testing.T) {
		repo := setupTestRepo(t)

		for i := 0; i < iterations; i++ {
			projID := "proj-race3-" + uuid.NewString()
			require.NoError(t, repo.CreateProject(newProjectDoc(projID, false,
				&entities.Member{UserID: "owner-a", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
				&entities.Member{UserID: "owner-b", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
				&entities.Member{UserID: "owner-c", Role: entities.RoleOwner, Invitation: entities.AcceptedInvitation},
			)))

			var successes int32
			var lastOwnerErrs int32
			start := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(3)

			for _, uid := range []string{"owner-a", "owner-b", "owner-c"} {
				uid := uid
				go func() {
					defer wg.Done()
					<-start
					err := repo.UpdateInvite(projID, uid, entities.ExitedProject, nil)
					if err == nil {
						atomic.AddInt32(&successes, 1)
					} else if assert.ErrorIs(t, err, utils.ErrLastProjectOwner) {
						atomic.AddInt32(&lastOwnerErrs, 1)
					}
				}()
			}

			close(start)
			wg.Wait()

			stored, err := repo.GetProjectByProjectID(projID)
			require.NoError(t, err)
			require.Equal(t, int32(2), successes, "iteration %d: expected 2 of 3 owners to leave", i)
			require.Equal(t, int32(1), lastOwnerErrs, "iteration %d: expected 1 owner to be blocked as last owner", i)
			require.Equal(t, 1, countActiveOwners(stored), "iteration %d: expected 1 active owner to remain", i)
		}
	})
}
