package env

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type Config struct {
	DefaultBranch   string   `json:"defaultBranch"`
	EnvMode         string   `json:"envMode"`
	NodeModulesMode string   `json:"nodeModulesMode"`
	Copy            []string `json:"copy"`
	PostCreate      []string `json:"postCreate"`
}

func LoadConfig(mainRoot string) Config {
	nmDefault := "none"
	if runtime.GOOS == "darwin" {
		nmDefault = "clone"
	}
	cfg := Config{
		EnvMode:         "copy",
		NodeModulesMode: nmDefault,
	}

	if data, err := os.ReadFile(filepath.Join(mainRoot, ".wt.json")); err == nil {
		var fileCfg Config
		if err := json.Unmarshal(data, &fileCfg); err == nil {
			if b := strings.TrimSpace(fileCfg.DefaultBranch); b != "" {
				cfg.DefaultBranch = b
			}
			if fileCfg.EnvMode != "" {
				cfg.EnvMode = fileCfg.EnvMode
			}
			if fileCfg.NodeModulesMode != "" {
				cfg.NodeModulesMode = fileCfg.NodeModulesMode
			}
			if len(fileCfg.Copy) > 0 {
				cfg.Copy = fileCfg.Copy
			}
			if len(fileCfg.PostCreate) > 0 {
				cfg.PostCreate = fileCfg.PostCreate
			}
		}
	}

	if v := os.Getenv("WT_ENV_MODE"); v != "" {
		cfg.EnvMode = v
	}
	if v := os.Getenv("WT_NODE_MODULES_MODE"); v != "" {
		cfg.NodeModulesMode = v
	}
	if v := strings.TrimSpace(os.Getenv("WT_DEFAULT_BRANCH")); v != "" {
		cfg.DefaultBranch = v
	}
	return cfg
}

func Setup(mainRoot, targetDir string, log io.Writer) {
	cfg := LoadConfig(mainRoot)

	if cfg.EnvMode != "none" {
		matches, _ := filepath.Glob(filepath.Join(mainRoot, ".env*"))
		for _, src := range matches {
			info, err := os.Stat(src)
			if err != nil || info.IsDir() {
				continue
			}
			base := filepath.Base(src)
			if strings.HasSuffix(base, ".example") || strings.HasSuffix(base, ".template") || strings.HasSuffix(base, ".sample") {
				continue
			}
			placeFile(src, filepath.Join(targetDir, base), base, cfg.EnvMode, log)
		}
	}

	for _, pattern := range cfg.Copy {
		matches, _ := filepath.Glob(filepath.Join(mainRoot, pattern))
		for _, src := range matches {
			info, err := os.Stat(src)
			if err != nil || info.IsDir() {
				continue
			}
			rel, err := filepath.Rel(mainRoot, src)
			if err != nil {
				continue
			}
			dst := filepath.Join(targetDir, rel)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				continue
			}
			placeFile(src, dst, rel, cfg.EnvMode, log)
		}
	}

	setupNodeModules(mainRoot, targetDir, cfg.NodeModulesMode, log)

	for _, hook := range cfg.PostCreate {
		hook = strings.TrimSpace(hook)
		if hook == "" {
			continue
		}
		fmt.Fprintf(log, "  → Running postCreate: %s\n", hook)
		cmd := exec.Command("sh", "-c", hook)
		cmd.Dir = targetDir
		cmd.Stdout = log
		cmd.Stderr = log
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(log, "  ! postCreate %q failed: %v\n", hook, err)
		}
	}
}

func placeFile(src, dst, label, mode string, log io.Writer) {
	if _, err := os.Lstat(dst); err == nil {
		return
	}
	if mode == "symlink" {
		if err := os.Symlink(src, dst); err == nil {
			fmt.Fprintf(log, "  → Symlinked %s\n", label)
		}
		return
	}
	if err := copyFile(src, dst); err == nil {
		fmt.Fprintf(log, "  → Copied %s\n", label)
	}
}

func setupNodeModules(mainRoot, targetDir, mode string, log io.Writer) {
	if mode == "none" || mode == "" {
		return
	}
	srcNM := filepath.Join(mainRoot, "node_modules")
	dstNM := filepath.Join(targetDir, "node_modules")
	info, err := os.Stat(srcNM)
	if err != nil || !info.IsDir() {
		return
	}
	if _, err := os.Lstat(dstNM); err == nil {
		return
	}

	switch mode {
	case "clone":
		if err := exec.Command("cp", "-cR", srcNM, dstNM).Run(); err != nil {
			fmt.Fprintf(log, "  ! APFS clone of node_modules failed: %v\n", err)
			return
		}
		fmt.Fprintln(log, "  → Cloned node_modules (APFS CoW)")
	case "pnpm":
		if _, err := exec.LookPath("pnpm"); err != nil {
			fmt.Fprintln(log, "  ! pnpm not found on PATH; skipping node_modules")
			return
		}
		cmd := exec.Command("pnpm", "install", "--prefer-offline")
		cmd.Dir = targetDir
		cmd.Stdout = log
		cmd.Stderr = log
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(log, "  ! pnpm install failed: %v\n", err)
			return
		}
		fmt.Fprintln(log, "  → Installed node_modules via pnpm")
	default:
		fmt.Fprintf(log, "  ! unknown nodeModulesMode %q; skipping node_modules\n", mode)
	}
}

func ModifiedEnvFiles(mainRoot, targetDir string) []string {
	cfg := LoadConfig(mainRoot)
	seen := make(map[string]bool)
	var modified []string

	check := func(dst, rel string) {
		if seen[rel] {
			return
		}
		seen[rel] = true
		info, err := os.Lstat(dst)
		if err != nil || info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return
		}
		dstBytes, err := os.ReadFile(dst)
		if err != nil {
			return
		}
		srcBytes, err := os.ReadFile(filepath.Join(mainRoot, rel))
		if err != nil || !bytes.Equal(dstBytes, srcBytes) {
			modified = append(modified, rel)
		}
	}

	if cfg.EnvMode != "none" {
		matches, _ := filepath.Glob(filepath.Join(targetDir, ".env*"))
		for _, dst := range matches {
			base := filepath.Base(dst)
			if strings.HasSuffix(base, ".example") || strings.HasSuffix(base, ".template") || strings.HasSuffix(base, ".sample") {
				continue
			}
			check(dst, base)
		}
	}

	for _, pattern := range cfg.Copy {
		matches, _ := filepath.Glob(filepath.Join(targetDir, pattern))
		for _, dst := range matches {
			rel, err := filepath.Rel(targetDir, dst)
			if err != nil {
				continue
			}
			check(dst, rel)
		}
	}

	sort.Strings(modified)
	return modified
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
