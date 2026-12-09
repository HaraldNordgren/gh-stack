package shared

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/github/gh-stack/internal/git"
	ghapi "github.com/github/gh-stack/internal/github"
	"github.com/github/gh-stack/internal/stack"
	"github.com/github/gh-stack/internal/worktree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renderedLines(node BranchNodeData, width int) []string {
	var b strings.Builder
	RenderNode(&b, node, false, width, nil)
	return strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
}

func TestRenderNode_WorktreeLine(t *testing.T) {
	node := BranchNodeData{
		Ref:          stack.BranchRef{Branch: "feature"},
		IsLinear:     true,
		PR:           &ghapi.PRDetails{Number: 7, State: "OPEN"},
		FilesChanged: []git.FileDiffStat{{Path: "a.go", Additions: 1}},
		Commits:      []git.CommitInfo{{SHA: "abc1234", Subject: "one"}},
	}
	plain := renderedLines(node, 80)
	require.Len(t, plain, NodeLineCount(node))
	assert.NotContains(t, strings.Join(plain, "\n"), "worktree")

	node.Worktree = &worktree.Checkout{Path: "/src/repo-feature"}
	located := renderedLines(node, 80)

	// The line sits below the branch name and shifts the toggles down, which
	// the click handling relies on.
	require.Len(t, located, NodeLineCount(node))
	assert.Len(t, located, len(plain)+1)
	assert.Contains(t, located[1], "feature")
	assert.Equal(t, "│  worktree: /src/repo-feature", located[2])
	assert.Contains(t, located[FilesToggleLineOffset(node)], "1 file changed")
	assert.Contains(t, located[CommitToggleLineOffset(node)], "1 commit")
}

func TestRenderWorktree_KeepsEndOfLongPath(t *testing.T) {
	var b strings.Builder
	wt := worktree.Checkout{Path: "/home/me/src/github.com/owner/repo-feature-branch"}

	RenderWorktree(&b, wt, "│", ConnectorStyle, 40)

	line := strings.TrimSuffix(b.String(), "\n")
	assert.Equal(t, 40, lipgloss.Width(line))
	assert.True(t, strings.HasPrefix(line, "│  worktree: …"), line)
	assert.True(t, strings.HasSuffix(line, "/repo-feature-branch"), line)
}

func TestRenderWorktree_Prunable(t *testing.T) {
	var b strings.Builder

	RenderWorktree(&b, worktree.Checkout{Path: "/src/gone", Prunable: true}, "│", ConnectorStyle, 80)

	assert.Equal(t, "│  worktree: /src/gone (prunable)\n", b.String())
}

func TestRenderTrunk_Worktree(t *testing.T) {
	var b strings.Builder
	RenderTrunk(&b, "main", nil, 80)
	assert.Equal(t, "└ main\n", b.String())

	b.Reset()
	RenderTrunk(&b, "main", &worktree.Checkout{Path: "/src/repo"}, 80)
	assert.Equal(t, "└ main  (worktree: /src/repo)\n", b.String())
}
