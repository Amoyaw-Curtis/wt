# wt

A fast Git worktree CLI wrapper (`wt` binary + shell `wt()` function) with `fzf` switching, automatic `.env*` / `node_modules` hydration, and PR-friendly cleanup.

## Install

```bash
go install github.com/Amoyaw-Curtis/wt@latest
```

Or build from source:

```bash
go build -o ~/.local/bin/wt .
```

Add to `~/.zshrc` (or `~/.bashrc`):

```zsh
export PATH="$HOME/go/bin:$PATH"
eval "$(command wt init zsh)"
```

Then reload your shell:

```zsh
source ~/.zshrc
```

## Commands

- `wt` / `wt list` (`ls`) — List active worktrees (`>` = current, `*` = dirty, plus `↑`/`↓`/`[gone]` status badges).
- `wt switch [branch]` (`sw`) — Switch to or create a worktree (uses `fzf` if omitted, or `-` for previous worktree).
  - `--from <ref>` — Base branch/ref for new branches (defaults to repo default branch).
  - `--no-env` — Skip `.env*` and `node_modules` setup.
- `wt rm [branch]` (`remove`) — Remove a worktree and delete its local branch (auto-`cd`s to main if inside it).
  - `-f, --force`, `-D`, `--keep-branch`.
- `wt prune` (`clean`) — Remove worktrees whose branches are merged or `[gone]` on remote.
  - `--dry-run`, `--fetch`, `-f, --force`.
- `wt merge [target]` — Merge current worktree branch into `target` (defaults to default branch) and clean up.
  - `--squash` — Squash-merge into a single commit.
  - `-f, --force` — Discard modified `.env*` files in the feature worktree.

## Configuration

Environment variables:
- `WT_ENV_MODE`: `copy` (default), `symlink`, or `none`
- `WT_NODE_MODULES_MODE`: `clone` (default on macOS, APFS CoW), `pnpm`, or `none`
- `WT_WORKTREE_DIR`: custom base directory for worktrees (defaults to `../.worktrees` beside the main repo)

Optional per-repo `.wt.json` in the main worktree root:

```json
{
  "envMode": "copy",
  "nodeModulesMode": "clone",
  "copy": ["apps/*/.env.local"],
  "postCreate": ["direnv allow"]
}
```
