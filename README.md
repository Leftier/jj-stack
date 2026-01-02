# jj-stack

Stacked PRs for Jujutsu + Bitbucket Data Center

## Installation

```bash
# Build from source
go build -o jj-stack ./cmd/jj-stack

# Move to PATH
mv jj-stack /usr/local/bin/
```

## Setup

1. **Initialize in your repository:**
   ```bash
   jj-stack init
   ```

2. **Set your Bitbucket token:**
   ```bash
   export BITBUCKET_TOKEN=your_personal_access_token
   ```

3. **Add jj alias** (optional, for `jj stack` syntax):
   
   Add to `~/.config/jj/config.toml`:
   ```toml
   [aliases]
   stack = ["util", "exec", "--", "jj-stack"]
   ```

## Usage

### View stack status
```bash
jj stack status
```

### Push and create/update PRs
```bash
jj stack push
```

### Sync with trunk
```bash
jj stack sync
```

## How It Works

1. **Stack Detection**: Reads `jj log` to find commits between `@` and trunk
2. **Bookmark Management**: Prompts for missing bookmarks (branch names)
3. **PR Creation**: Creates PRs with correct base branches (first → trunk, rest → previous)
4. **Stack Comments**: Adds/updates a status table on each PR showing the full stack

## Example Workflow

```bash
# Create some commits
jj new -m "feat: add user model"
# ... make changes ...
jj commit

jj new -m "feat: add API endpoint"
# ... make changes ...
jj commit

# Push stack and create PRs
jj stack push
# Creates PR #1: feature/PROJ-1_model → master
# Creates PR #2: feature/PROJ-1_api → feature/PROJ-1_model

# After making changes
jj stack push  # Updates PRs

# After trunk updates
jj stack sync  # Rebases stack
jj stack push  # Updates PRs
```

## License

MIT
