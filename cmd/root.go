package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/Amoyaw-Curtis/wt/internal/env"
	"github.com/Amoyaw-Curtis/wt/internal/git"
)

var rootCmd = &cobra.Command{
	Use:          "wt",
	Short:        "Git worktree wrapper with switch, list, rm, prune, and merge",
	SilenceUsage: true,
	RunE:         runList,
}

func Execute() error {
	return rootCmd.Execute()
}

func writeCDTarget(dir string) error {
	if path := os.Getenv("WT_CD_FILE"); path != "" {
		return os.WriteFile(path, []byte(dir), 0o600)
	}
	fmt.Println(dir)
	return nil
}

func resolveDefaultBranch(mainRoot string) string {
	if cfg := env.LoadConfig(mainRoot); cfg.DefaultBranch != "" {
		return cfg.DefaultBranch
	}
	return git.DefaultBranch(mainRoot)
}

func completeBranches(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	branches, err := git.LocalBranches("")
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return branches, cobra.ShellCompDirectiveNoFileComp
}

func completeLinkedWorktrees(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) != 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	mainRoot, err := git.MainRoot()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	wts, err := git.List()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var branches []string
	for _, wt := range wts {
		if wt.Path != mainRoot && !wt.Bare && wt.Branch != "" && !wt.Detached {
			branches = append(branches, wt.Branch)
		}
	}
	return branches, cobra.ShellCompDirectiveNoFileComp
}
