package env

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSetupEnvAndConfig(t *testing.T) {
	mainRoot := t.TempDir()
	targetDir := t.TempDir()

	// Create .env files and examples
	for _, name := range []string{".env", ".env.local", ".env.example", ".env.template"} {
		if err := os.WriteFile(filepath.Join(mainRoot, name), []byte("KEY="+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Create nested file and .wt.json
	nestedDir := filepath.Join(mainRoot, "apps", "web")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, ".env.local"), []byte("WEB=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainRoot, ".wt.json"), []byte(`{"copy":["apps/*/.env.local"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create node_modules
	nmDir := filepath.Join(mainRoot, "node_modules")
	if err := os.MkdirAll(nmDir, 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("WT_ENV_MODE", "copy")
	t.Setenv("WT_NODE_MODULES_MODE", "none")

	var log bytes.Buffer
	Setup(mainRoot, targetDir, &log)

	if _, err := os.Stat(filepath.Join(targetDir, ".env")); err != nil {
		t.Fatalf("expected .env to be copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(targetDir, ".env.local")); err != nil {
		t.Fatalf("expected .env.local to be copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(targetDir, ".env.example")); err == nil {
		t.Fatalf("expected .env.example to be skipped")
	}
	if _, err := os.Stat(filepath.Join(targetDir, ".env.template")); err == nil {
		t.Fatalf("expected .env.template to be skipped")
	}
	if _, err := os.Stat(filepath.Join(targetDir, "apps", "web", ".env.local")); err != nil {
		t.Fatalf("expected nested apps/web/.env.local to be copied: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(targetDir, "node_modules")); err == nil {
		t.Fatalf("expected node_modules to be skipped when mode=none")
	}
}

func TestSetupSymlinkMode(t *testing.T) {
	mainRoot := t.TempDir()
	targetDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(mainRoot, ".env"), []byte("A=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(mainRoot, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("WT_ENV_MODE", "symlink")
	t.Setenv("WT_NODE_MODULES_MODE", "symlink")

	var log bytes.Buffer
	Setup(mainRoot, targetDir, &log)

	info, err := os.Lstat(filepath.Join(targetDir, ".env"))
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("expected .env to be a symlink")
	}
	if _, err := os.Lstat(filepath.Join(targetDir, "node_modules")); err == nil {
		t.Fatalf("expected node_modules symlink mode to be disabled")
	}
}

func TestModifiedEnvFiles(t *testing.T) {
	mainRoot := t.TempDir()
	targetDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(mainRoot, ".env"), []byte("A=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainRoot, ".env.local"), []byte("B=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainRoot, ".env.sym"), []byte("C=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(mainRoot, "apps", "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainRoot, "apps", "web", ".env.local"), []byte("W=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainRoot, ".wt.json"), []byte(`{"copy":["apps/*/.env.local"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("WT_ENV_MODE", "copy")
	t.Setenv("WT_NODE_MODULES_MODE", "none")

	var log bytes.Buffer
	Setup(mainRoot, targetDir, &log)

	// Unchanged copy: not reported
	if mod := ModifiedEnvFiles(mainRoot, targetDir); len(mod) != 0 {
		t.Fatalf("expected no modified env files initially, got %v", mod)
	}

	// Edit .env and nested apps/web/.env.local, and replace .env.sym with a symlink
	if err := os.WriteFile(filepath.Join(targetDir, ".env"), []byte("A=2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(targetDir, "apps", "web", ".env.local"), []byte("W=2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(targetDir, ".env.sym"))
	if err := os.Symlink(filepath.Join(mainRoot, ".env.sym"), filepath.Join(targetDir, ".env.sym")); err != nil {
		t.Fatal(err)
	}

	mod := ModifiedEnvFiles(mainRoot, targetDir)
	want := []string{".env", filepath.Join("apps", "web", ".env.local")}
	if len(mod) != len(want) || mod[0] != want[0] || mod[1] != want[1] {
		t.Fatalf("ModifiedEnvFiles = %v, want %v", mod, want)
	}
}

func TestPostCreateHook(t *testing.T) {
	mainRoot := t.TempDir()
	targetDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(mainRoot, ".wt.json"), []byte(`{"postCreate":["touch .hook-ran"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WT_ENV_MODE", "none")
	t.Setenv("WT_NODE_MODULES_MODE", "none")

	var log bytes.Buffer
	Setup(mainRoot, targetDir, &log)

	if _, err := os.Stat(filepath.Join(targetDir, ".hook-ran")); err != nil {
		t.Fatalf("expected postCreate hook to create .hook-ran: %v", err)
	}
}

func TestLoadConfigDefaultBranch(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("WT_DEFAULT_BRANCH", "")

	if got := LoadConfig(dir).DefaultBranch; got != "" {
		t.Fatalf("expected empty DefaultBranch, got %q", got)
	}

	if err := os.WriteFile(filepath.Join(dir, ".wt.json"), []byte(`{"defaultBranch": " develop "}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LoadConfig(dir).DefaultBranch; got != "develop" {
		t.Fatalf("expected DefaultBranch = develop, got %q", got)
	}

	t.Setenv("WT_DEFAULT_BRANCH", "release")
	if got := LoadConfig(dir).DefaultBranch; got != "release" {
		t.Fatalf("expected DefaultBranch = release, got %q", got)
	}
}
