package gitops

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/golang-jwt/jwt/v4"
	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/graph/model"
	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/authorization"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitUserFromContext(t *testing.T) {
	defaultUser := GitUser{
		username: "gitops@litmus-chaos",
		email:    "gitops@litmus.chaos",
	}

	tests := []struct {
		name string
		ctx  context.Context
		want GitUser
	}{
		{
			name: "nil context returns default user",
			ctx:  nil,
			want: defaultUser,
		},
		{
			name: "missing UserClaim returns default user",
			ctx:  context.Background(),
			want: defaultUser,
		},
		{
			name: "wrong UserClaim type returns default user without panicking",
			ctx:  context.WithValue(context.Background(), authorization.UserClaim, "not-map-claims"),
			want: defaultUser,
		},
		{
			name: "missing username claim returns default user without panicking",
			ctx:  context.WithValue(context.Background(), authorization.UserClaim, jwt.MapClaims{"email": "a@example.com"}),
			want: defaultUser,
		},
		{
			name: "non-string username claim returns default user without panicking",
			ctx:  context.WithValue(context.Background(), authorization.UserClaim, jwt.MapClaims{"username": 12345}),
			want: defaultUser,
		},
		{
			name: "valid username without email falls back to username@litmus-chaos",
			ctx:  context.WithValue(context.Background(), authorization.UserClaim, jwt.MapClaims{"username": "alice"}),
			want: GitUser{username: "alice@litmus-chaos", email: "alice@litmus-chaos"},
		},
		{
			name: "valid username with non-string email falls back without panicking",
			ctx:  context.WithValue(context.Background(), authorization.UserClaim, jwt.MapClaims{"username": "alice", "email": 42}),
			want: GitUser{username: "alice@litmus-chaos", email: "alice@litmus-chaos"},
		},
		{
			name: "valid username and email uses both",
			ctx:  context.WithValue(context.Background(), authorization.UserClaim, jwt.MapClaims{"username": "alice", "email": "alice@example.com"}),
			want: GitUser{username: "alice@litmus-chaos", email: "alice@example.com"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotPanics(t, func() {
				got := GitUserFromContext(tc.ctx)
				assert.Equal(t, tc.want, got)
			})
		})
	}
}

func TestGetAuthMethod_NilGuards(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	t.Run("token auth with nil Token returns error instead of panicking", func(t *testing.T) {
		cfg := GitConfig{AuthType: model.AuthTypeToken}
		auth, err := cfg.getAuthMethod()
		require.Error(t, err)
		assert.Nil(t, auth)
		assert.Contains(t, err.Error(), "token is nil")
	})

	t.Run("basic auth with nil UserName or Password returns error instead of panicking", func(t *testing.T) {
		cfg := GitConfig{AuthType: model.AuthTypeBasic, UserName: strPtr("user")}
		auth, err := cfg.getAuthMethod()
		require.Error(t, err)
		assert.Nil(t, auth)
		assert.Contains(t, err.Error(), "username or password is nil")

		cfg2 := GitConfig{AuthType: model.AuthTypeBasic, Password: strPtr("pass")}
		_, err2 := cfg2.getAuthMethod()
		require.Error(t, err2)
	})

	t.Run("ssh auth with nil SSHPrivateKey returns error instead of panicking", func(t *testing.T) {
		cfg := GitConfig{AuthType: model.AuthTypeSSH}
		auth, err := cfg.getAuthMethod()
		require.Error(t, err)
		assert.Nil(t, auth)
		assert.Contains(t, err.Error(), "SSH private key is nil")
	})

	t.Run("none auth returns nil auth and nil error", func(t *testing.T) {
		cfg := GitConfig{AuthType: model.AuthTypeNone}
		auth, err := cfg.getAuthMethod()
		require.NoError(t, err)
		assert.Nil(t, auth)
	})

	t.Run("unknown auth type returns error", func(t *testing.T) {
		cfg := GitConfig{AuthType: model.AuthType("UNKNOWN")}
		_, err := cfg.getAuthMethod()
		require.Error(t, err)
	})
}

func initTestRepo(t *testing.T, projectID string) (string, *git.Repository, string) {
	t.Helper()
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	require.NoError(t, err)

	wt, err := repo.Worktree()
	require.NoError(t, err)

	projectDir := filepath.Join(dir, ProjectDataPath, projectID)
	require.NoError(t, os.MkdirAll(projectDir, 0755))

	expFile := filepath.Join(projectDir, "exp1.yaml")
	require.NoError(t, os.WriteFile(expFile, []byte("kind: Workflow\n"), 0644))

	_, err = wt.Add(filepath.Join(ProjectDataPath, projectID, "exp1.yaml"))
	require.NoError(t, err)

	hash1, err := wt.Commit("initial commit", &git.CommitOptions{
		Author: &object.Signature{Name: "test", Email: "test@litmus.io", When: time.Now()},
	})
	require.NoError(t, err)

	return dir, repo, hash1.String()
}

func TestGitHardReset_And_RepoInspection(t *testing.T) {
	projectID := "proj-1"
	dir, repo, hash1 := initTestRepo(t, projectID)
	cfg := GitConfig{
		ProjectID: projectID,
		LocalPath: dir,
	}

	t.Run("GitHardReset resets dirty working tree", func(t *testing.T) {
		expFile := filepath.Join(dir, ProjectDataPath, projectID, "exp1.yaml")
		require.NoError(t, os.WriteFile(expFile, []byte("kind: Modified\n"), 0644))

		clean, err := cfg.GitGetStatus()
		require.NoError(t, err)
		assert.False(t, clean)

		require.NoError(t, cfg.GitHardReset())

		clean, err = cfg.GitGetStatus()
		require.NoError(t, err)
		assert.True(t, clean)
	})

	t.Run("GitHardReset on unborn HEAD returns actual error", func(t *testing.T) {
		emptyDir := t.TempDir()
		_, err := git.PlainInit(emptyDir, false)
		require.NoError(t, err)

		emptyCfg := GitConfig{ProjectID: projectID, LocalPath: emptyDir}
		err = emptyCfg.GitHardReset()
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "<nil>")
	})

	t.Run("GetLatestCommitHash and GetChanges track project commits", func(t *testing.T) {
		gotHash, err := cfg.GetLatestCommitHash()
		require.NoError(t, err)
		assert.Equal(t, hash1, gotHash)

		wt, err := repo.Worktree()
		require.NoError(t, err)
		exp2File := filepath.Join(dir, ProjectDataPath, projectID, "exp2.yaml")
		require.NoError(t, os.WriteFile(exp2File, []byte("kind: Workflow\n"), 0644))
		_, err = wt.Add(filepath.Join(ProjectDataPath, projectID, "exp2.yaml"))
		require.NoError(t, err)
		hash2, err := wt.Commit("second commit", &git.CommitOptions{
			Author: &object.Signature{Name: "test", Email: "test@litmus.io", When: time.Now().Add(time.Second)},
		})
		require.NoError(t, err)

		cfg.LatestCommit = hash1
		latest, visited, err := cfg.GetChanges()
		require.NoError(t, err)
		assert.Equal(t, hash2.String(), latest)
		assert.Equal(t, 1, visited[ProjectDataPath+"/"+projectID+"/exp2.yaml"])
		assert.NotContains(t, visited, ProjectDataPath+"/"+projectID+"/exp1.yaml")
	})
}
