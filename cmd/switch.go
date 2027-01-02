package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Amoyaw-Curtis/wt/internal/env"
	"github.com/Amoyaw-Curtis/wt/internal/fzf"
	"github.com/Amoyaw-Curtis/wt/internal/git"
)

var (
	switchFrom  string
	switchNoEnv bool
)

var switchCmd = &cobra.Command{
	Use:               "switch [branch]",
	Aliases:           []string{"sw"},
	Short:             "Switch to or create a worktree (uses fzf if omitted)",
	ValidArgsFunction: completeBranches,
	RunE:              runSwitch,
}

func init() {
	switchCmd.Flags().StringVar(&switchFrom, "from", "", "Base branch or ref when creating a new branch")
	switchCmd.Flags().BoolVar(&switchNoEnv, "no-env", false, "Skip copying .env* and setting up node_modules")
	rootCmd.AddCommand(switchCmd)
}

func prevWorktreePath(mainRoot string) string {
	commonDir, err := git.CommonDir(mainRoot)
	if err != nil || commonDir == "" {
		return ""
	}
	return filepath.Join(commonDir, "wt-prev")
}

func savePrevWorktree(mainRoot, currentRoot, targetPath string) {
	if currentRoot == "" || currentRoot == targetPath {
		return
	}
	if p := prevWorktreePath(mainRoot); p != "" {
		_ = os.WriteFile(p, []byte(currentRoot), 0o600)
	}
}

func runSwitch(cmd *cobra.Command, args []string) error {
	mainRoot, err := git.MainRoot()
	if err != nil {
		return err
	}
	currentRoot, _ := git.CurrentRoot()
	wts, err := git.List()
	if err != nil {
		return err
	}

	var branch string
	if len(args) > 0 {
		branch = args[0]
	} else {
		local, err := git.LocalBranches(mainRoot)
		if err != nil {
			return err
		}
		remote, _ := git.RemoteBranches(mainRoot)
		branch, err = fzf.PickBranch(wts, local, remote)
		if err != nil {
			return err
		}
	}

	if branch == "-" {
		p := prevWorktreePath(mainRoot)
		data, err := os.ReadFile(p)
		prev := strings.TrimSpace(string(data))
		if err != nil || prev == "" {
			return fmt.Errorf("no previous worktree recorded")
		}
		info, err := os.Stat(prev)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("previous worktree %q no longer exists", prev)
		}
		savePrevWorktree(mainRoot, currentRoot, prev)
		fmt.Fprintf(os.Stderr, "Switched to: %s\n", prev)
		return writeCDTarget(prev)
	}

	for _, wt := range wts {
		if wt.Branch == branch {
			savePrevWorktree(mainRoot, currentRoot, wt.Path)
			fmt.Fprintf(os.Stderr, "Switched to: %s\n", branch)
			return writeCDTarget(wt.Path)
		}
	}

	targetDir := git.WorktreeDir(mainRoot, branch)
	if err := os.MkdirAll(filepath.Dir(targetDir), 0o755); err != nil {
		return err
	}

	switch {
	case git.BranchExists(mainRoot, branch):
		if _, err := git.Run(mainRoot, "worktree", "add", targetDir, branch); err != nil {
			return err
		}
	case git.RemoteBranchExists(mainRoot, branch):
		if _, err := git.Run(mainRoot, "worktree", "add", "--track", "-b", branch, targetDir, "origin/"+branch); err != nil {
			return err
		}
	default:
		base := switchFrom
		if base == "" {
			base = resolveDefaultBranch(mainRoot)
		}
		if _, err := git.Run(mainRoot, "worktree", "add", "-b", branch, targetDir, base); err != nil {
			return err
		}
	}

	if !switchNoEnv {
		env.Setup(mainRoot, targetDir, os.Stderr)
	}
	savePrevWorktree(mainRoot, currentRoot, targetDir)
	fmt.Fprintf(os.Stderr, "Created and switched to: %s\n", branch)
	return writeCDTarget(targetDir)
}
