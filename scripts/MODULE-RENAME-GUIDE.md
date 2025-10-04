# Module Rename Guide: deployment-handlers → deployment-operator-handlers

## What Gets Updated

The rename process updates:

1. **go.mod**: Module declaration line
2. **All .go files**: Import statements referencing the module
3. **go.sum**: Automatically via `go mod tidy`

### Files affected in deployment-handlers:
- `go.mod` - Module declaration
- `cmd/main.go` - Import statements for controllers
- `test/e2e/helm_e2e_test.go` - Import statements
- `test/e2e/rds_e2e_test.go` - Import statements

### Files affected in deployment-operator-tests:
- `go.mod` - Replace directive

## Quick Start

### Option 1: Update Current Branch Only

```bash
cd /home/tobo/develop/golang-terraform/deployment-handlers
./scripts/rename-module.sh --current

# Review changes
git diff

# Commit
git add -A
git commit -m "Rename module to deployment-operator-handlers"
git push
```

### Option 2: Update All Local Branches (Recommended)

```bash
cd /home/tobo/develop/golang-terraform/deployment-handlers
./scripts/rename-module.sh --all-branches

# This will:
# - Update each local branch
# - Commit changes automatically
# - Return to your original branch

# Push all branches
git push --all
```

### Step 3: Update deployment-operator-tests

```bash
cd /home/tobo/develop/golang-terraform/deployment-operator-tests
./scripts/update-handlers-module.sh

# Review and commit
git add go.mod go.sum
git commit -m "Update deployment-handlers module reference"
git push
```

## Detailed Process

### What the script does:

1. **Updates go.mod**:
   ```diff
   -module github.com/rinswind/deployment-handlers
   +module github.com/rinswind/deployment-operator-handlers
   ```

2. **Updates import statements** in all .go files:
   ```diff
   -import "github.com/rinswind/deployment-handlers/internal/controller/helm"
   +import "github.com/rinswind/deployment-operator-handlers/internal/controller/helm"
   ```

3. **Runs go mod tidy** to update dependencies

4. **Commits changes** (when using `--all-branches`)

## Manual Update (if needed)

If you prefer to update manually:

```bash
# In deployment-handlers
cd /home/tobo/develop/golang-terraform/deployment-handlers

# Update go.mod
sed -i 's|github.com/rinswind/deployment-handlers|github.com/rinswind/deployment-operator-handlers|g' go.mod

# Update all .go files
find . -name "*.go" -type f ! -path "*/bin/*" -exec sed -i 's|github.com/rinswind/deployment-handlers|github.com/rinswind/deployment-operator-handlers|g' {} +

# Clean up
go mod tidy
```

## Verification

After running the script, verify:

```bash
# Check go.mod
head -1 go.mod
# Should show: module github.com/rinswind/deployment-operator-handlers

# Check import statements
grep -r "github.com/rinswind/deployment-" --include="*.go" | grep -v "/bin/"
# Should show only deployment-operator-handlers

# Verify build
go build ./...
```

## Handling Remote Branches

If you want to update branches that exist on remote:

```bash
# Fetch all remote branches
git fetch --all

# For each remote branch you want to update:
git checkout -b <branch-name> origin/<branch-name>
./scripts/rename-module.sh --current
git add -A
git commit -m "Rename module to deployment-operator-handlers"
git push -u origin <branch-name>
```

Or use a loop:

```bash
# Update all remote branches (be careful!)
for branch in $(git branch -r | grep -v '\->' | grep 'origin/' | sed 's/origin\///'); do
    echo "Processing $branch..."
    git checkout -B "$branch" "origin/$branch"
    ./scripts/rename-module.sh --current
    if ! git diff --quiet; then
        git add -A
        git commit -m "Rename module to deployment-operator-handlers"
        git push origin "$branch"
    fi
done

# Return to main
git checkout main
```

## Rollback

If something goes wrong:

```bash
# For current branch
git reset --hard HEAD

# For all branches (if you used --all-branches)
git reflog  # Find the commit before the rename
git reset --hard <commit-hash>

# For remote branches
git push --force  # Use with caution!
```

## Troubleshooting

### "go: inconsistent vendoring" error
```bash
go mod vendor
go mod tidy
```

### Import cycle errors
Usually just need to rebuild:
```bash
go clean -cache
go build ./...
```

### Merge conflicts after updating
If you get conflicts when merging branches:
```bash
# Keep the new module name
git checkout --ours go.mod
git checkout --ours <conflicting-file.go>

# Re-run the rename on imports just to be sure
sed -i 's|github.com/rinswind/deployment-handlers|github.com/rinswind/deployment-operator-handlers|g' <conflicting-file.go>

go mod tidy
git add -A
git commit
```

## FAQ

**Q: Do I need to update the deployment-operator project?**  
A: No, deployment-operator doesn't import deployment-handlers, so it doesn't need updates.

**Q: What about go.sum?**  
A: It's automatically updated by `go mod tidy`.

**Q: Should I update remote branches?**  
A: Only if you're actively working on them. Old branches can be updated when you need them.

**Q: What about Docker images or CI/CD?**  
A: Check your Dockerfile and CI configuration files for any hardcoded module references.

**Q: Can I do this incrementally?**  
A: Yes! Start with main, push it, and update other branches as you work on them.
