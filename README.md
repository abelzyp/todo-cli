# todo-cli

A command-line tool that helps developers track TODO comments in their codebase — with a **time dimension**.

Unlike `grep TODO` or IDE highlighting, todo-cli tells you *how long* a TODO has been sitting there, and *whether your technical debt is growing*.

## How it works

Install a git hook once. After every commit, a snapshot banner appears automatically:

```
┌─ TODO Snapshot ──────────────────────────────┐
│  +2 new   47 total   FIXME:12   oldest: 83d  │
└──────────────────────────────────────────────┘
```

No need to remember to run anything. The tool parasitizes your existing `git commit` habit.

## Installation

Download a pre-built binary from [Releases](https://github.com/abelzyp/todo-cli/releases), or build from source:

```bash
git clone https://github.com/abelzyp/todo-cli.git
cd todo-cli
go build -o todo .
mv todo /usr/local/bin/
```

## Quick start

```bash
# Scan your codebase right now
todo scan

# Install the git hook (one time)
todo install-hooks

# From now on, every git commit shows a snapshot automatically

# See how debt has changed over recent commits
todo trend
```

## Commands

### `todo scan [dir]`

Scan for TODO comments. Defaults to the current directory.

```bash
todo scan                        # scan current directory
todo scan ./src                  # scan a specific directory
todo scan --type FIXME           # filter by type
todo scan --age 30               # only show items older than 30 days
todo scan --format json          # machine-readable JSON output
```

**Supported types:** `TODO`, `FIXME`, `HACK`, `XXX`

**Supported languages:** Go, JavaScript, TypeScript, Python, Ruby, Java, C, C++, Rust, Shell, YAML, SQL, and more.

**Example output:**

```
main.go
  12   TODO [5d]   refactor this before release
  34   FIXME       broken on windows

internal/parser/parser.go
  89   HACK [83d]  unicode edge case workaround

3 item(s) found
```

### `todo trend [dir]`

Show how your TODO count has changed over recent commits.

```bash
todo trend                       # last 30 commits
todo trend --last 10             # last 10 commits
todo trend --reset               # clear snapshot history
```

**Example output:**

```
  47 │█ █ █ █ █ █ █ █ █ █
     │█ █ █ █ █ █ █ █ █ █
     │█ █ █ █ █ █ █ █ █ █
   0 │
     └────────────────────
      a b c d e f g h i j
      45 45 46 46 47 47 47 47 47 47
```

### `todo install-hooks`

Install a `post-commit` git hook that automatically runs `todo _snapshot` after every commit.

```bash
todo install-hooks               # install
todo uninstall-hooks             # remove
```

If a `post-commit` hook already exists, todo-cli appends to it rather than replacing it.

## CI integration

Use `--format json` with `--type FIXME` to fail CI when new FIXMEs are introduced:

```bash
# In your CI script
count=$(todo scan --type FIXME --format json | jq 'length')
if [ "$count" -gt 0 ]; then
  echo "Found $count FIXME(s). Please resolve before merging."
  exit 1
fi
```

## Design philosophy

- **Zero configuration** — works out of the box, config is optional enhancement
- **Parasite, not manager** — embeds into your git workflow; you don't have to remember to run it
- **Visibility, not enforcement** — shows you the debt is growing; doesn't force you to fix it
- **Time dimension is the differentiator** — `rg TODO` tells you what exists; todo-cli tells you what has been sitting for 83 days

## Building from source

Requires Go 1.22+.

```bash
go build -o todo .
```

Cross-compile:

```bash
GOOS=linux GOARCH=amd64 go build -o todo-linux .
GOOS=darwin GOARCH=arm64 go build -o todo-darwin-arm64 .
```

## License

MIT
