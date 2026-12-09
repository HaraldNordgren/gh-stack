package worktree

import (
	"fmt"
	"path/filepath"

	"github.com/github/gh-stack/internal/git"
)

// Checkout locates a branch that is checked out in another worktree.
type Checkout struct {
	Path string
	// Prunable is set when Git can no longer find the worktree's directory.
	// The branch stays reserved until the worktree is repaired or pruned.
	Prunable bool
}

// OtherCheckouts maps each branch checked out outside the current worktree to
// that worktree. A worktree paused in a rebase still reserves its branch.
func OtherCheckouts() (map[string]Checkout, error) {
	trees, err := git.Worktrees()
	if err != nil {
		return nil, fmt.Errorf("listing worktrees: %w", err)
	}
	if len(trees) < 2 {
		// The only worktree is the one this command runs in.
		return nil, nil
	}
	root, err := git.RootDir()
	if err != nil {
		return nil, fmt.Errorf("finding current worktree: %w", err)
	}
	common, err := git.CommonDir()
	if err != nil {
		return nil, fmt.Errorf("finding common Git directory: %w", err)
	}
	checkouts := make(map[string]Checkout)
	for _, tree := range trees {
		if tree.Bare || tree.Branch == "" || !filepath.IsAbs(tree.Path) {
			continue
		}
		// Git can report the administration directory as the main worktree
		// path for --separate-git-dir. That is not a place to work in.
		if SamePath(tree.Path, root) || SamePath(tree.Path, common) {
			continue
		}
		if _, ok := checkouts[tree.Branch]; !ok {
			checkouts[tree.Branch] = Checkout{Path: tree.Path, Prunable: tree.Prunable}
		}
	}
	return checkouts, nil
}
