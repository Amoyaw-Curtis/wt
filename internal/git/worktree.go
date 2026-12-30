package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type Worktree struct {
	Path     string
	Branch   string
	Head     string
	Bare     bool
	Detached bool
	Dirty    bool
}

func Run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(errBuf.String())
		outMsg := strings.TrimSpace(out.String())
		var details string
		switch {
		case errMsg != "" && outMsg != "":
			details = errMsg + "\n" + outMsg
		case errMsg != "":
			details = errMsg
		default:
			details = outMsg
		}
		if details != "" {
			return "", fmt.Errorf("git %s: %s (%w)", strings.Join(args, " "), details, err)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(out.String()), nil
}

func List() ([]Worktree, error) {
	out, err := Run("", "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var list []Worktree
	var cur Worktree
	flush := func() {
		if cur.Path == "" {
			return
		}
		if !cur.Bare {
			cur.Dirty, _ = IsDirty(cur.Path)
		}
		list = append(list, cur)
		cur = Worktree{}
	}

	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			cur.Path = strings.TrimPrefix(line, "worktree ")
		case strings.HasPrefix(line, "HEAD "):
			cur.Head = strings.TrimPrefix(line, "HEAD ")
		case strings.HasPrefix(line, "branch "):
			cur.Branch = strings.TrimPrefix(line, "branch refs/heads/")
		case line == "detached":
			cur.Detached = true
			cur.Branch = "(detached)"
		case line == "bare":
			cur.Bare = true
		case line == "":
			flush()
		}
	}
	flush()
	return list, nil
}

func MainRoot() (string, error) {
	wts, err := List()
	if err != nil {
		return "", err
	}
	for _, wt := range wts {
		if !wt.Bare {
			return wt.Path, nil
		}
	}
	return "", fmt.Errorf("no non-bare worktree found")
}

func CurrentRoot() (string, error) {
	return Run("", "rev-parse", "--show-toplevel")
}

func CurrentBranch(dir string) (string, error) {
	return Run(dir, "branch", "--show-current")
}

func StatusShort(dir string, trackedOnly bool) (string, error) {
	args := []string{"status", "--porcelain"}
	if trackedOnly {
		args = append(args, "--untracked-files=no")
	}
	return Run(dir, args...)
}

func IsDirty(dir string) (bool, error) {
	status, err := StatusShort(dir, false)
	if err != nil {
		return false, err
	}
	return status != "", nil
}

func CommonDir(dir string) (string, error) {
	return Run(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
}

func DefaultBranch(mainRoot string) string {
	if out, err := Run(mainRoot, "symbolic-ref", "refs/remotes/origin/HEAD"); err == nil {
		if b := strings.TrimPrefix(out, "refs/remotes/origin/"); b != "" && b != out {
			return b
		}
	}
	if BranchExists(mainRoot, "main") {
		return "main"
	}
	if BranchExists(mainRoot, "master") {
		return "master"
	}
	if b, err := CurrentBranch(mainRoot); err == nil && b != "" {
		return b
	}
	return "main"
}

func LocalBranches(dir string) ([]string, error) {
	out, err := Run(dir, "for-each-ref", "--format=%(refname:short)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

func RemoteBranches(dir string) ([]string, error) {
	out, err := Run(dir, "for-each-ref", "--format=%(refname:short)", "refs/remotes/origin/")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	var branches []string
	for _, line := range strings.Split(out, "\n") {
		if line == "origin/HEAD" || line == "origin" {
			continue
		}
		if b := strings.TrimPrefix(line, "origin/"); b != "" && b != line {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

func BranchExists(dir, branch string) bool {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	if dir != "" {
		cmd.Dir = dir
	}
	return cmd.Run() == nil
}

func RemoteBranchExists(dir, branch string) bool {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/remotes/origin/"+branch)
	if dir != "" {
		cmd.Dir = dir
	}
	return cmd.Run() == nil
}

func MergedBranches(dir, target string) (map[string]bool, error) {
	out, err := Run(dir, "branch", "--merged", target, "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	res := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		if b := strings.TrimSpace(line); b != "" {
			res[b] = true
		}
	}
	return res, nil
}

func GoneBranches(dir string) (map[string]bool, error) {
	out, err := Run(dir, "for-each-ref", "--format=%(refname:short)\t%(upstream:track)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	res := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 && strings.Contains(parts[1], "[gone]") {
			res[parts[0]] = true
		}
	}
	return res, nil
}

var (
	aheadRe  = regexp.MustCompile(`ahead (\d+)`)
	behindRe = regexp.MustCompile(`behind (\d+)`)
)

func FormatTrackBadge(track string) string {
	track = strings.TrimSpace(track)
	if track == "" {
		return ""
	}
	if strings.Contains(track, "[gone]") {
		return "[gone]"
	}
	var parts []string
	if m := aheadRe.FindStringSubmatch(track); len(m) == 2 {
		parts = append(parts, "↑"+m[1])
	}
	if m := behindRe.FindStringSubmatch(track); len(m) == 2 {
		parts = append(parts, "↓"+m[1])
	}
	return strings.Join(parts, " ")
}

func BranchTrackStatus(dir string) (map[string]string, error) {
	out, err := Run(dir, "for-each-ref", "--format=%(refname:short)\t%(upstream:track)", "refs/heads/")
	if err != nil {
		return nil, err
	}
	res := make(map[string]string)
	for _, line := range strings.Split(out, "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			if badge := FormatTrackBadge(parts[1]); badge != "" {
				res[parts[0]] = badge
			}
		}
	}
	return res, nil
}

func WorktreeDir(mainRoot, branch string) string {
	repoName := filepath.Base(mainRoot)
	dirName := strings.ReplaceAll(branch, "/", "-")
	if base := os.Getenv("WT_WORKTREE_DIR"); base != "" {
		if base == "~" || strings.HasPrefix(base, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				base = filepath.Join(home, strings.TrimPrefix(base, "~"))
			}
		}
		return filepath.Join(base, repoName, dirName)
	}
	return filepath.Join(filepath.Dir(mainRoot), ".worktrees", repoName, dirName)
}

func RemoveWorktree(mainRoot, path string, force bool) error {
	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, path)
	_, err := Run(mainRoot, args...)
	return err
}
