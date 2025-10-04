# Module Rename Scripts - Quick Reference

## Overview

I've created two scripts to help you rename the Go module from `deployment-handlers` to `deployment-operator-handlers`:

### 1. deployment-handlers/scripts/rename-module.sh
**Purpose**: Updates the module name in the deployment-handlers repository  
**Updates**:
- `go.mod` module declaration
- All import statements in `.go` files (`cmd/main.go`, `test/e2e/*.go`)
- Runs `go mod tidy`

### 2. deployment-operator-tests/scripts/update-handlers-module.sh
**Purpose**: Updates the replace directive in deployment-operator-tests  
**Updates**:
- `go.mod` replace directive
- Runs `go mod tidy`

## Usage Examples

### Quickest Path (Update current branch only):

```bash
# Step 1: Update deployment-handlers (current branch)
cd /home/tobo/develop/golang-terraform/deployment-handlers
./scripts/rename-module.sh --current
git add -A && git commit -m "Rename module to deployment-operator-handlers"
git push

# Step 2: Update deployment-operator-tests
cd /home/tobo/develop/golang-terraform/deployment-operator-tests
./scripts/update-handlers-module.sh
git add go.mod go.sum && git commit -m "Update deployment-handlers module reference"
git push
```

### Comprehensive Path (Update all branches):

```bash
# Update ALL local branches in deployment-handlers
cd /home/tobo/develop/golang-terraform/deployment-handlers
./scripts/rename-module.sh --all-branches

# Push all branches
git push --all

# Then update deployment-operator-tests
cd /home/tobo/develop/golang-terraform/deployment-operator-tests
./scripts/update-handlers-module.sh
git add go.mod go.sum && git commit -m "Update deployment-handlers module reference"
git push
```

## What Changes

### Before:
```go
// go.mod
module github.com/rinswind/deployment-handlers

// cmd/main.go
import "github.com/rinswind/deployment-handlers/internal/controller/helm"
```

### After:
```go
// go.mod
module github.com/rinswind/deployment-operator-handlers

// cmd/main.go
import "github.com/rinswind/deployment-operator-handlers/internal/controller/helm"
```

## Script Options

### rename-module.sh (deployment-handlers)
- `--current`: Update only current branch (no auto-commit)
- `--all-branches`: Update all local branches (auto-commits)
- `--help`: Show help

### update-handlers-module.sh (deployment-operator-tests)
- No options, just run it

## Files That Get Modified

**deployment-handlers:**
- go.mod
- go.sum
- cmd/main.go
- test/e2e/helm_e2e_test.go
- test/e2e/rds_e2e_test.go

**deployment-operator-tests:**
- go.mod
- go.sum

## Safety

Both scripts:
- Use `set -e` to stop on errors
- Don't modify files in bin/ or .git/
- Run `go mod tidy` to ensure consistency
- Show colored output for easy tracking

## Next Steps

1. Read: `scripts/MODULE-RENAME-GUIDE.md` for detailed documentation
2. Run: Scripts with your preferred approach
3. Verify: `go build ./...` in both repos
4. Test: Run your test suites to ensure everything works

## Troubleshooting

If something goes wrong:
```bash
# Undo uncommitted changes
git reset --hard HEAD

# Undo committed changes (current branch)
git reset --hard HEAD~1

# See detailed guide
cat scripts/MODULE-RENAME-GUIDE.md
```
