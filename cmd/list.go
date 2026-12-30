package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/Amoyaw-Curtis/wt/internal/git"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List active worktrees and dirty status",
	RunE:    runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	mainRoot, err := git.MainRoot()
	if err != nil {
		return err
	}
	currentRoot, _ := git.CurrentRoot()
	wts, err := git.List()
	if err != nil {
		return err
	}
	tracks, _ := git.BranchTrackStatus(mainRoot)
	fmt.Printf("WORKTREES (%s)\n", filepath.Base(mainRoot))
	fmt.Println(strings.Repeat("-", 76))
	for _, wt := range wts {
		if wt.Bare {
			continue
		}
		cur := " "
		if wt.Path == currentRoot {
			cur = ">"
		}
		dirty := " "
		if wt.Dirty {
			dirty = "*"
		}
		shortHead := wt.Head
		if len(shortHead) > 7 {
			shortHead = shortHead[:7]
		}
		branchLabel := "[" + wt.Branch + "]"
		if wt.Detached {
			branchLabel = "(detached)"
		} else if badge := tracks[wt.Branch]; badge != "" {
			branchLabel += " " + badge
		}
		fmt.Printf("%s%s %-7s %-32s %s\n", cur, dirty, shortHead, branchLabel, wt.Path)
	}
	return nil
}
