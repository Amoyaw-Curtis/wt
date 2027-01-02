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
	pruneDryRun bool
	pruneFetch  bool
	pruneForce  bool
)

var pruneCmd = &cobra.Command{
	Use:     "prune",
	Aliases: []string{"clean"},
	Short:   "Remove worktrees whose branches are merged or gone on remote",
	RunE:    runPrune,
}

func init() {
	pruneCmd.Flags().BoolVar(&pruneDryRun, "dry-run", false, "Show what would be removed without deleting")
	pruneCmd.Flags().BoolVar(&pruneFetch, "fetch", false, "Run git fetch --prune before checking")
	pruneCmd.Flags().BoolVarP(&pruneForce, "force", "f", false, "Force removal of dirty worktrees")
	rootCmd.AddCommand(pruneCmd)
}

func runPrune(cmd *cobra.Command, args []string) error {
	mainRoot, err := git.MainRoot()
	if err != nil {
		return err
	}
	currentRoot, _ := git.CurrentRoot()

	if pruneFetch {
		fmt.Fprintln(os.Stderr, "Fetching and pruning remotes...")
		if _, err := git.Run(mainRoot, "fetch", "--prune"); err != nil {
			return err
		}
	}

	defBranch := resolveDefaultBranch(mainRoot)
	merged, err := git.MergedBranches(mainRoot, defBranch)
	if err != nil {
		return err
	}
	gone, err := git.GoneBranches(mainRoot)
	if err != nil {
		return err
	}

	wts, err := git.List()
	if err != nil {
		return err
	}

	removedCurrent := false
	count := 0
	for _, wt := range wts {
		if wt.Path == mainRoot || wt.Bare || wt.Detached || wt.Branch == "" {
			continue
		}
		reason := ""
		if gone[wt.Branch] {
			reason = "gone"
		} else if merged[wt.Branch] {
			reason = "merged"
		}
		if reason == "" {
			continue
		}

		if wt.Dirty && !pruneForce {
			fmt.Fprintf(os.Stderr, "Skipping dirty worktree %s (%s); pass -f to force\n", wt.Branch, reason)
			continue
		}
		if !pruneForce {
			if mod := env.ModifiedEnvFiles(mainRoot, wt.Path); len(mod) > 0 {
				fmt.Fprintf(os.Stderr, "Skipping %s (%s): modified env files (%s); pass -f to force\n", wt.Branch, reason, strings.Join(mod, ", "))
				continue
			}
		}

		if pruneDryRun {
			fmt.Fprintf(os.Stderr, "[dry-run] Would remove %s (%s) at %s\n", wt.Branch, reason, wt.Path)
			count++
			continue
		}

		if err := git.RemoveWorktree(mainRoot, wt.Path, true); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove %s: %v\n", wt.Path, err)
			continue
		}
		delFlag := "-d"
		if reason == "gone" || pruneForce {
			delFlag = "-D"
		}
		if _, err := git.Run(mainRoot, "branch", delFlag, wt.Branch); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not delete branch %s: %v\n", wt.Branch, err)
		}
		fmt.Fprintf(os.Stderr, "Pruned %s (%s)\n", wt.Branch, reason)
		if wt.Path == currentRoot {
			removedCurrent = true
		}
		count++
	}

	if count == 0 {
		fmt.Fprintln(os.Stderr, "Nothing to prune.")
	}
	if removedCurrent {
		return writeCDTarget(mainRoot)
	}
	return nil
}
