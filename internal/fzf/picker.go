package fzf

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/Amoyaw-Curtis/wt/internal/git"
)

func PickBranch(wts []git.Worktree, localBranches, remoteBranches []string) (string, error) {
	if _, err := exec.LookPath("fzf"); err != nil {
		return "", fmt.Errorf("fzf is not installed; run: wt switch <branch>")
	}

	seen := make(map[string]bool)
	var lines []string
	for _, wt := range wts {
		if wt.Bare || wt.Detached || wt.Branch == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("[wt]\t%s\t%s", wt.Branch, wt.Path))
		seen[wt.Branch] = true
	}
	for _, b := range localBranches {
		if !seen[b] {
			lines = append(lines, fmt.Sprintf("[branch]\t%s\t", b))
			seen[b] = true
		}
	}
	for _, b := range remoteBranches {
		if !seen[b] {
			lines = append(lines, fmt.Sprintf("[remote]\t%s\t", b))
			seen[b] = true
		}
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("no branches or worktrees available")
	}

	preview := `p={3}; b={2}; if [ -n "$p" ]; then echo "=== Worktree: $p ==="; git -C "$p" status -s; echo ""; git -C "$p" log --oneline -n 8 --color=always; else echo "=== Branch: $b ==="; git log --oneline -n 10 --color=always "$b" 2>/dev/null || git log --oneline -n 10 --color=always "origin/$b" 2>/dev/null; fi`

	cmd := exec.Command("fzf",
		"--delimiter=\t",
		"--with-nth=1,2",
		"--prompt=Switch worktree > ",
		"--height=40%",
		"--reverse",
		"--preview="+preview,
		"--preview-window=right:55%:wrap",
	)
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n"))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("selection cancelled")
	}
	parts := strings.Split(strings.TrimRight(string(out), "\r\n"), "\t")
	if len(parts) < 2 || parts[1] == "" {
		return "", fmt.Errorf("invalid selection")
	}
	return parts[1], nil
}

func PickWorktree(wts []git.Worktree, prompt string) (git.Worktree, error) {
	if _, err := exec.LookPath("fzf"); err != nil {
		return git.Worktree{}, fmt.Errorf("fzf is not installed; specify a branch name")
	}
	if len(wts) == 0 {
		return git.Worktree{}, fmt.Errorf("no linked worktrees to select")
	}

	var lines []string
	byBranch := make(map[string]git.Worktree, len(wts))
	for _, wt := range wts {
		lines = append(lines, fmt.Sprintf("[wt]\t%s\t%s", wt.Branch, wt.Path))
		byBranch[wt.Branch] = wt
	}

	preview := `p={3}; echo "=== Worktree: $p ==="; git -C "$p" status -s; echo ""; git -C "$p" log --oneline -n 8 --color=always`
	cmd := exec.Command("fzf",
		"--delimiter=\t",
		"--with-nth=1,2",
		"--prompt="+prompt,
		"--height=40%",
		"--reverse",
		"--preview="+preview,
		"--preview-window=right:55%:wrap",
	)
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n"))
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return git.Worktree{}, fmt.Errorf("selection cancelled")
	}
	parts := strings.Split(strings.TrimRight(string(out), "\r\n"), "\t")
	if len(parts) < 2 {
		return git.Worktree{}, fmt.Errorf("invalid selection")
	}
	wt, ok := byBranch[parts[1]]
	if !ok {
		return git.Worktree{}, fmt.Errorf("worktree not found for %s", parts[1])
	}
	return wt, nil
}
