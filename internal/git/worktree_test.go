package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func initTestRepo(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")

	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}

	runGit("init", "-b", "main")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "README.md")
	runGit("commit", "-m", "initial commit")
}

func TestWorktreeLifecycle(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "my repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	initTestRepo(t, repoDir)

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	if err := os.Chdir(repoDir); err != nil {
		t.Fatal(err)
	}

	mainRoot, err := MainRoot()
	if err != nil {
		t.Fatalf("MainRoot: %v", err)
	}
	if def := DefaultBranch(mainRoot); def != "main" {
		t.Fatalf("DefaultBranch = %q, want main", def)
	}

	wtDir := WorktreeDir(mainRoot, "feat/login")
	if err := os.MkdirAll(filepath.Dir(wtDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(mainRoot, "worktree", "add", "-b", "feat/login", wtDir, "main"); err != nil {
		t.Fatalf("worktree add: %v", err)
	}

	// Make linked worktree dirty
	if err := os.WriteFile(filepath.Join(wtDir, "untracked.txt"), []byte("dirty"), 0o644); err != nil {
		t.Fatal(err)
	}

	wts, err := List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(wts) != 2 {
		t.Fatalf("len(List) = %d, want 2", len(wts))
	}

	var foundDirty bool
	for _, wt := range wts {
		if wt.Branch == "feat/login" {
			foundDirty = wt.Dirty
		}
	}
	if !foundDirty {
		t.Fatalf("expected feat/login worktree to be marked dirty")
	}

	merged, err := MergedBranches(mainRoot, "main")
	if err != nil {
		t.Fatalf("MergedBranches: %v", err)
	}
	if !merged["feat/login"] {
		t.Fatalf("expected feat/login to be in MergedBranches(main)")
	}

	if err := RemoveWorktree(mainRoot, wtDir, true); err != nil {
		t.Fatalf("RemoveWorktree: %v", err)
	}
}

func TestRunIncludesMergeConflictStdout(t *testing.T) {
	dir := t.TempDir()
	initTestRepo(t, dir)

	if _, err := Run(dir, "checkout", "-b", "feat/conflict"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(dir, "commit", "-am", "feature change"); err != nil {
		t.Fatal(err)
	}

	if _, err := Run(dir, "checkout", "main"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(dir, "commit", "-am", "main change"); err != nil {
		t.Fatal(err)
	}

	_, err := Run(dir, "merge", "feat/conflict")
	if err == nil {
		t.Fatalf("expected merge conflict error, got nil")
	}
	if !strings.Contains(err.Error(), "CONFLICT") {
		t.Fatalf("expected error to contain CONFLICT from stdout, got: %v", err)
	}
}

func TestFormatTrackBadge(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"[gone]", "[gone]"},
		{"[ahead 2]", "↑2"},
		{"[behind 3]", "↓3"},
		{"[ahead 2, behind 1]", "↑2 ↓1"},
	}
	for _, tc := range cases {
		if got := FormatTrackBadge(tc.in); got != tc.want {
			t.Errorf("FormatTrackBadge(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestStatusShortAndWorktreeDir(t *testing.T) {
	dir := t.TempDir()
	initTestRepo(t, dir)

	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err := StatusShort(dir, false); err != nil || s == "" {
		t.Fatalf("expected untracked file in StatusShort(false), got %q, err=%v", s, err)
	}
	if s, err := StatusShort(dir, true); err != nil || s != "" {
		t.Fatalf("expected empty StatusShort(true) for untracked-only, got %q, err=%v", s, err)
	}

	if common, err := CommonDir(dir); err != nil || !strings.HasSuffix(common, ".git") {
		t.Fatalf("CommonDir = %q, err=%v", common, err)
	}

	t.Setenv("WT_WORKTREE_DIR", "/tmp/custom-wts")
	if got, want := WorktreeDir("/Users/amo/app", "feat/x"), "/tmp/custom-wts/app/feat-x"; got != want {
		t.Fatalf("WorktreeDir with WT_WORKTREE_DIR = %q, want %q", got, want)
	}
}
