package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/davidaparicio/microsvcs/projects/git-sync/internal/config"
	"github.com/davidaparicio/microsvcs/projects/git-sync/internal/sync"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newGitRepo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "repo")
	repo, err := git.PlainInitWithOptions(dir, &git.PlainInitOptions{
		InitOptions: git.InitOptions{DefaultBranch: plumbing.NewBranchReferenceName("main")},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "flags.yaml"), []byte("a: 1\n"), 0o600))
	w, err := repo.Worktree()
	require.NoError(t, err)
	_, err = w.Add("flags.yaml")
	require.NoError(t, err)
	_, err = w.Commit("init", &git.CommitOptions{
		Author: &object.Signature{Name: "test", Email: "test@example.com", When: time.Now()},
	})
	require.NoError(t, err)
	return dir
}

func probe(t *testing.T, h echo.HandlerFunc) int {
	t.Helper()
	rec := httptest.NewRecorder()
	require.NoError(t, h(echo.New().NewContext(httptest.NewRequest(http.MethodGet, "/", nil), rec)))
	return rec.Code
}

// Regression test: a failed sync used to turn both probes to 503, so a short
// outage of the git remote restarted the sidecar and pulled every pod out of
// its Service although the synced files were still valid.
func TestProbesSurviveRemoteOutage(t *testing.T) {
	repo := newGitRepo(t)
	syncer, err := sync.NewSyncer(&config.Config{
		RepoURL: repo, Branch: "main", SourcePath: "/", TargetPath: t.TempDir(),
	})
	require.NoError(t, err)
	defer func() { _ = syncer.Close() }()

	assert.Equal(t, http.StatusNoContent, probe(t, healthzHandler))
	assert.Equal(t, http.StatusServiceUnavailable, probe(t, readyzHandler(syncer)), "not ready before the first sync")

	require.NoError(t, syncer.Sync(context.Background()))
	assert.Equal(t, http.StatusOK, probe(t, readyzHandler(syncer)))

	require.NoError(t, os.Rename(repo, repo+".gone"))
	require.Error(t, syncer.Sync(context.Background()))
	assert.Equal(t, http.StatusNoContent, probe(t, healthzHandler))
	assert.Equal(t, http.StatusOK, probe(t, readyzHandler(syncer)), "stays ready on the cached files")
	assert.False(t, syncer.IsHealthy(), "the failure is still reported in /metrics")
}
