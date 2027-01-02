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

Add to `~/.zshrc` (for Bash, use `~/.bashrc` and `wt init bash`):

```zsh
export PATH="$HOME/go/bin:$PATH"
eval "$(command wt init zsh)"
```

Then reload your shell:

```zsh
source ~/.zshrc
```

*(Optional: install [`fzf`](https://github.com/junegunn/fzf) for interactive branch/worktree picking when running `wt sw` or `wt rm` without arguments.)*

## Usage

### 1. Create or switch to a worktree

From anywhere inside a Git repository:

```bash
# Create a new branch + worktree (branched from your default branch) and cd into it
wt sw feat/login

# Branch from a specific ref instead of the default branch
wt sw feat/login --from develop

# Pick an existing worktree or branch interactively with fzf
wt sw

# Toggle back to the previous worktree (like `cd -`)
wt sw -
```

When creating a new worktree, `wt` automatically:
- Checks out the branch in a sibling `.worktrees/<repo>/<branch>` directory (leaving your main checkout untouched).
- Copies `.env*` files (skipping `.env.example` / `.env.template`).
- Clones `node_modules` via macOS APFS copy-on-write (`cp -cR`) when present.
- Runs any `postCreate` commands defined in `.wt.json`.
- `cd`s your shell directly into the new worktree.

### 2. Inspect active worktrees

```bash
wt
```

Example output:

```text
WORKTREES (my-app)
----------------------------------------------------------------------------
   a1b2c3d [main]             /Users/you/Projects/my-app
> *e785100 [feat/login] ↑1    /Users/you/Projects/.worktrees/my-app/feat-login
```

- `>` — your current worktree
- `*` — uncommitted changes
- `↑N` / `↓M` / `[gone]` — upstream tracking status

### 3. Finish work & clean up

**PR workflow (recommended for protected `main`):**

```bash
git add -A && git commit -m "feat: add login"
git push -u origin feat/login
# Open and merge your PR on GitHub, then clean up merged/[gone] worktrees:
wt prune --fetch --dry-run   # preview what will be removed
wt prune --fetch             # remove merged / [gone] worktrees and local branches
```

**Local merge workflow:**

```bash
# From inside your feature worktree (after committing):
wt merge              # merge into default branch, remove worktree, cd to main
wt merge --squash     # squash-merge into a single commit
wt merge develop      # merge into a specific target branch
```

**Remove a single worktree manually:**

```bash
wt rm feat/login      # remove worktree + local branch (auto-cds to main if inside it)
wt rm                 # pick with fzf
```

> **`.env*` safety:** `wt rm`, `wt prune`, and `wt merge` refuse to delete a worktree if its copied `.env*` files were edited after creation. Copy your changes back or pass `-f` to discard them.

### Directory layout

By default, linked worktrees live beside your main repo (override with `WT_WORKTREE_DIR`):

```text
Projects/
├── my-app/                       # main worktree (your original clone)
└── .worktrees/
    └── my-app/
        ├── feat-login/           # linked worktree for feat/login
        └── fix-header/           # linked worktree for fix/header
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
- `WT_DEFAULT_BRANCH`: default base/target branch override (overrides `.wt.json` and Git auto-detection)

Optional per-repo `.wt.json` in the main worktree root:

```json
{
  "defaultBranch": "develop",
  "envMode": "copy",
  "nodeModulesMode": "clone",
  "copy": ["apps/*/.env.local"],
  "postCreate": ["direnv allow"]
}
```

## Troubleshooting

**`wt sw` prints a path instead of `cd`-ing into the worktree:**
The shell wrapper isn't active in your current session. Run `type wt` — it should report `wt is a shell function`, not a binary path. Make sure `eval "$(command wt init zsh)"` (or `bash`) is in your shell config and run `source ~/.zshrc`.
