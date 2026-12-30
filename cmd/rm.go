package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Amoyaw-Curtis/wt/internal/env"
	"github.com/Amoyaw-Curtis/wt/internal/fzf"
	"github.com/Amoyaw-Curtis/wt/internal/git"
)

var (
	rmForce      bool
	rmForceDel   bool
	rmKeepBranch bool
)

var rmCmd = &cobra.Command{
	Use:               "rm [branch]",
	Aliases:           []string{"remove"},
	Short:             "Remove a worktree and delete its local branch",
	ValidArgsFunction: completeLinkedWorktrees,
	RunE:              runRm,
}

func init() {
	rmCmd.Flags().BoolVarP(&rmForce, "force", "f", false, "Force removal even if worktree has uncommitted changes")
	rmCmd.Flags().BoolVarP(&rmForceDel, "delete-force", "D", false, "Force delete the local branch (-D)")
	rmCmd.Flags().BoolVar(&rmKeepBranch, "keep-branch", false, "Keep the local branch after removing the worktree")
	rootCmd.AddCommand(rmCmd)
}

func runRm(cmd *cobra.Command, args []string) error {
	mainRoot, err := git.MainRoot()
	if err != nil {
		return err
	}
	currentRoot, _ := git.CurrentRoot()
	wts, err := git.List()
	if err != nil {
		return err
	}

	var linked []git.Worktree
	for _, wt := range wts {
		if wt.Path != mainRoot && !wt.Bare {
			linked = append(linked, wt)
		}
	}
	if len(linked) == 0 {
		return fmt.Errorf("no linked worktrees to remove")
	}

	var target git.Worktree
	if len(args) > 0 {
		found := false
		for _, wt := range linked {
			if wt.Branch == args[0] {
				target = wt
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("no linked worktree found for branch %q", args[0])
		}
	} else if currentRoot != "" && currentRoot != mainRoot {
		for _, wt := range linked {
			if wt.Path == currentRoot {
				target = wt
				break
			}
		}
	} else {
		target, err = fzf.PickWorktree(linked, "Remove worktree > ")
		if err != nil {
			return err
		}
	}

	if target.Path == "" || target.Path == mainRoot {
		return fmt.Errorf("refusing to remove main worktree")
	}

	if !rmForce {
		status, err := git.StatusShort(target.Path, false)
		if err != nil {
			return err
		}
		if status != "" {
			return fmt.Errorf("worktree %q has uncommitted changes; commit/stash or pass -f:\n%s", target.Branch, status)
		}
		if mod := env.ModifiedEnvFiles(mainRoot, target.Path); len(mod) > 0 {
			return fmt.Errorf("worktree %q has modified env files (%s); sync them back or pass -f", target.Branch, strings.Join(mod, ", "))
		}
	}

	if err := git.RemoveWorktree(mainRoot, target.Path, true); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Removed worktree: %s\n", target.Path)

	if !rmKeepBranch && target.Branch != "" && !target.Detached {
		flag := "-d"
		if rmForceDel || rmForce {
			flag = "-D"
		}
		if _, err := git.Run(mainRoot, "branch", flag, target.Branch); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not delete branch %q (%v)\n", target.Branch, err)
		} else {
			fmt.Fprintf(os.Stderr, "Deleted branch: %s\n", target.Branch)
		}
	}

	if currentRoot == target.Path {
		return writeCDTarget(mainRoot)
	}
	return nil
}
