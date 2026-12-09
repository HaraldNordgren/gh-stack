package worktree

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/github/gh-stack/internal/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOtherCheckouts(t *testing.T) {
	base := t.TempDir()
	main := filepath.Join(base, "repo")
	current := filepath.Join(base, "repo-current")
	other := filepath.Join(base, "repo-other")
	gone := filepath.Join(base, "repo-gone")
	rebasing := filepath.Join(base, "repo-rebasing")
	restore := git.SetOps(&git.MockOps{
		RootDirFn:   func() (string, error) { return current, nil },
		CommonDirFn: func() (string, error) { return filepath.Join(main, ".git"), nil },
		WorktreesFn: func() ([]git.Worktree, error) {
			return []git.Worktree{
				{Path: main, Branch: "main"},
				{Path: current, Branch: "current"},
				{Path: other, Branch: "other"},
				{Path: gone, Branch: "gone", Prunable: true},
				{Path: rebasing, Branch: "rebasing", Detached: true},
				{Path: filepath.Join(base, "repo-detached"), Detached: true},
				{Path: filepath.Join(base, "repo-bare"), Bare: true},
			}, nil
		},
	})
	defer restore()

	checkouts, err := OtherCheckouts()

	require.NoError(t, err)
	assert.Equal(t, map[string]Checkout{
		"main":     {Path: main},
		"other":    {Path: other},
		"gone":     {Path: gone, Prunable: true},
		"rebasing": {Path: rebasing},
	}, checkouts)
}

func TestOtherCheckouts_SingleWorktree(t *testing.T) {
	restore := git.SetOps(&git.MockOps{
		RootDirFn: func() (string, error) {
			t.Fatal("a lone worktree needs no further Git calls")
			return "", nil
		},
		WorktreesFn: func() ([]git.Worktree, error) {
			return []git.Worktree{{Path: t.TempDir(), Branch: "main"}}, nil
		},
	})
	defer restore()

	checkouts, err := OtherCheckouts()

	require.NoError(t, err)
	assert.Empty(t, checkouts)
}

// With --separate-git-dir, Git can report the administration directory as the
// main worktree's path. That is not a working directory to send anyone to.
func TestOtherCheckouts_SkipsAdministrationDirectory(t *testing.T) {
	base := t.TempDir()
	common := filepath.Join(base, "repo.git")
	current := filepath.Join(base, "repo-current")
	restore := git.SetOps(&git.MockOps{
		RootDirFn:   func() (string, error) { return current, nil },
		CommonDirFn: func() (string, error) { return common, nil },
		WorktreesFn: func() ([]git.Worktree, error) {
			return []git.Worktree{
				{Path: common, Branch: "main"},
				{Path: current, Branch: "current"},
			}, nil
		},
	})
	defer restore()

	checkouts, err := OtherCheckouts()

	require.NoError(t, err)
	assert.Empty(t, checkouts)
}

func TestOtherCheckouts_ListingFails(t *testing.T) {
	restore := git.SetOps(&git.MockOps{
		WorktreesFn: func() ([]git.Worktree, error) { return nil, errors.New("old git") },
	})
	defer restore()

	checkouts, err := OtherCheckouts()

	require.ErrorContains(t, err, "old git")
	assert.Nil(t, checkouts)
}
