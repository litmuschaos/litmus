package chaoshubops_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/google/uuid"
	"github.com/litmuschaos/litmus/chaoscenter/graphql/server/graph/model"
	chaosHubOps "github.com/litmuschaos/litmus/chaoscenter/graphql/server/pkg/chaoshub/ops"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitSyncTagHub(t *testing.T) {
	source := t.TempDir()
	repo, err := git.PlainInit(source, false)
	require.NoError(t, err)
	workTree, err := repo.Worktree()
	require.NoError(t, err)

	author := &object.Signature{Name: "t", Email: "t@example.com"}
	commitAndTag := func(file string) {
		require.NoError(t, os.WriteFile(filepath.Join(source, file), []byte(file), 0o600))
		_, err := workTree.Add(file)
		require.NoError(t, err)
		hash, err := workTree.Commit(file, &git.CommitOptions{Author: author})
		require.NoError(t, err)
		_ = repo.DeleteTag("v1")
		// an annotated tag, so the tag object has to be resolved to its commit
		_, err = repo.CreateTag("v1", hash, &git.CreateTagOptions{Tagger: author, Message: "v1"})
		require.NoError(t, err)
	}
	commitAndTag("first")

	projectID := uuid.New().String()
	defer clearCloneRepository(projectID)
	input := model.CloningInput{Name: "hub", RepoURL: source, RepoBranch: "v1"}
	require.NoError(t, chaosHubOps.GitClone(input, projectID))

	assert.NoError(t, chaosHubOps.GitSyncHandlerForProjects(input, projectID))

	// the tag is moved upstream
	commitAndTag("second")
	require.NoError(t, chaosHubOps.GitSyncHandlerForProjects(input, projectID))

	clone := chaosHubOps.GetClonePath(chaosHubOps.GitConfigConstruct(input, projectID))
	assert.FileExists(t, filepath.Join(clone, "second"))
}
