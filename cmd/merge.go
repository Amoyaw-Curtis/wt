package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Amoyaw-Curtis/wt/internal/env"
	"github.com/Amoyaw-Curtis/wt/internal/git"
)

var (
	mergeSquash bool
	mergeForce  bool
)

var mergeCmd = &cobra.Command{
	Use:               "merge [target]",
	Short:             "Merge current worktree branch into target and clean up",
	ValidArgsFunction: completeBranches,
	RunE:              runMerge,
}

func init() {
	mergeCmd.Flags().BoolVar(&mergeSquash, "squash", false, "Squash commits into a single commit on target")
	mergeCmd.Flags().BoolVarP(&mergeForce, "force", "f", false, "Discard modified .env* files in the feature worktree")
	rootCmd.AddCommand(mergeCmd)
}

func runMerge(cmd *cobra.Command, args []string) error {
	mainRoot, err := git.MainRoot()
	if err != nil {
		return err
	}
	currentRoot, err := git.CurrentRoot()
	if err != nil {
		return err
	}
	if currentRoot == mainRoot {
		return fmt.Errorf("already in main worktree; switch to a feature worktree to merge")
	}

	currentBranch, err := git.CurrentBranch(currentRoot)
	if err != nil || currentBranch == "" {
		return fmt.Errorf("cannot determine current branch")
	}

	target := resolveDefaultBranch(mainRoot)
	if len(args) > 0 {
		target = args[0]
	}

	if status, err := git.StatusShort(currentRoot, false); err != nil {
		return err
	} else if status != "" {
		return fmt.Errorf("uncommitted changes in %q; commit or stash first:\n%s", currentBranch, status)
	}

	if status, err := git.StatusShort(mainRoot, true); err != nil {
		return err
	} else if status != "" {
		return fmt.Errorf("uncommitted changes in main worktree (%s); commit or stash first:\n%s", mainRoot, status)
	}

	if !mergeForce {
		if mod := env.ModifiedEnvFiles(mainRoot, currentRoot); len(mod) > 0 {
			return fmt.Errorf("worktree %q has modified env files (%s); sync them back or pass -f", currentBranch, strings.Join(mod, ", "))
		}
	}

	wts, err := git.List()
	if err != nil {
		return err
	}
	for _, wt := range wts {
		if wt.Branch == target && wt.Path != mainRoot {
			return fmt.Errorf("target branch %q is checked out in another worktree (%s)", target, wt.Path)
		}
	}

	fmt.Fprintf(os.Stderr, "Merging %q into %q...\n", currentBranch, target)
	if _, err := git.Run(mainRoot, "checkout", target); err != nil {
		return err
	}

	if mergeSquash {
		if _, err := git.Run(mainRoot, "merge", "--squash", currentBranch); err != nil {
			return fmt.Errorf("squash merge failed; resolve conflicts in %s: %w", mainRoot, err)
		}
		if _, err := git.Run(mainRoot, "commit", "-m", "merge: "+currentBranch); err != nil {
			return fmt.Errorf("commit failed after squash merge in %s: %w", mainRoot, err)
		}
	} else {
		if _, err := git.Run(mainRoot, "merge", "--no-ff", currentBranch); err != nil {
			return fmt.Errorf("merge failed; resolve conflicts in %s: %w", mainRoot, err)
		}
	}

	fmt.Fprintf(os.Stderr, "Cleaning up worktree %q...\n", currentBranch)
	if err := git.RemoveWorktree(mainRoot, currentRoot, true); err != nil {
		return err
	}
	delFlag := "-d"
	if mergeSquash {
		delFlag = "-D"
	}
	if _, err := git.Run(mainRoot, "branch", delFlag, currentBranch); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Done! Merged into %q.\n", target)
	return writeCDTarget(mainRoot)
}
