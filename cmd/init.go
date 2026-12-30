package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:       "init <zsh|bash>",
	Short:     "Print shell wrapper and completions for zsh or bash",
	Args:      cobra.ExactArgs(1),
	ValidArgs: []string{"zsh", "bash"},
	RunE:      runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

const shellWrapper = `wt() {
  local cd_file target rc
  cd_file=$(mktemp) || return 1
  WT_CD_FILE="$cd_file" command wt "$@"
  rc=$?
  if [[ -s "$cd_file" ]]; then
    target=$(cat "$cd_file")
  fi
  rm -f "$cd_file"
  if [[ $rc -eq 0 && -n "$target" && -d "$target" ]]; then
    cd "$target"
  fi
  return $rc
}
`

func runInit(cmd *cobra.Command, args []string) error {
	fmt.Print(shellWrapper)
	switch args[0] {
	case "zsh":
		return rootCmd.GenZshCompletion(os.Stdout)
	case "bash":
		return rootCmd.GenBashCompletionV2(os.Stdout, true)
	default:
		return fmt.Errorf("unsupported shell %q (use zsh or bash)", args[0])
	}
}
