#!/bin/bash
#
# Script to rename the Go module from deployment-handlers to deployment-operator-handlers
# This script updates:
# 1. go.mod module declaration
# 2. All import statements in .go files
# 3. Can optionally update all local branches
#

set -e

OLD_MODULE="github.com/rinswind/deployment-handlers"
NEW_MODULE="github.com/rinswind/deployment-operator-handlers"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to update module name in current branch
update_current_branch() {
    echo -e "${GREEN}Updating module name in current branch...${NC}"
    
    # Update go.mod
    if [ -f "go.mod" ]; then
        echo "  - Updating go.mod"
        sed -i "s|module ${OLD_MODULE}|module ${NEW_MODULE}|g" go.mod
    fi
    
    # Update all .go files
    echo "  - Updating import statements in .go files"
    find . -name "*.go" -type f ! -path "*/bin/*" ! -path "*/.git/*" -exec sed -i "s|${OLD_MODULE}|${NEW_MODULE}|g" {} +
    
    # Run go mod tidy to clean up
    echo "  - Running go mod tidy"
    go mod tidy
    
    echo -e "${GREEN}✓ Current branch updated${NC}"
}

# Function to update a specific branch
update_branch() {
    local branch=$1
    echo -e "${YELLOW}Processing branch: ${branch}${NC}"
    
    # Checkout the branch
    git checkout "$branch" 2>/dev/null || {
        echo -e "${RED}  ✗ Failed to checkout branch${NC}"
        return 1
    }
    
    # Check if already updated
    if grep -q "module ${NEW_MODULE}" go.mod 2>/dev/null; then
        echo -e "${GREEN}  ✓ Already updated, skipping${NC}"
        return 0
    fi
    
    # Update the branch
    update_current_branch
    
    # Commit the changes
    if git diff --quiet && git diff --cached --quiet; then
        echo -e "${GREEN}  ✓ No changes needed${NC}"
    else
        git add -A
        git commit -m "Rename module to deployment-operator-handlers

- Update go.mod module declaration
- Update all import statements
- Run go mod tidy"
        echo -e "${GREEN}  ✓ Changes committed${NC}"
    fi
}

# Main script logic
case "${1:-}" in
    --all-branches)
        echo -e "${YELLOW}=== Renaming module in all local branches ===${NC}\n"
        
        # Save current branch
        CURRENT_BRANCH=$(git branch --show-current)
        echo "Current branch: $CURRENT_BRANCH"
        echo ""
        
        # Get all local branches
        BRANCHES=$(git branch --format='%(refname:short)')
        
        # Update each branch
        while IFS= read -r branch; do
            update_branch "$branch"
            echo ""
        done <<< "$BRANCHES"
        
        # Return to original branch
        echo -e "${YELLOW}Returning to original branch: ${CURRENT_BRANCH}${NC}"
        git checkout "$CURRENT_BRANCH"
        
        echo -e "${GREEN}=== All branches updated ===${NC}"
        echo ""
        echo "Next steps:"
        echo "1. Review the changes: git log --oneline --all --graph -10"
        echo "2. Push all branches: git push --all"
        echo "3. Update deployment-operator-tests/go.mod replace directive"
        ;;
        
    --current)
        echo -e "${YELLOW}=== Renaming module in current branch ===${NC}\n"
        CURRENT_BRANCH=$(git branch --show-current)
        echo "Updating branch: $CURRENT_BRANCH"
        echo ""
        
        update_current_branch
        
        echo ""
        echo -e "${GREEN}=== Update complete ===${NC}"
        echo ""
        echo "Next steps:"
        echo "1. Review changes: git diff"
        echo "2. Commit: git add -A && git commit -m 'Rename module to deployment-operator-handlers'"
        echo "3. Push: git push"
        echo "4. Update deployment-operator-tests/go.mod replace directive"
        ;;
        
    --help|*)
        echo "Usage: $0 [OPTION]"
        echo ""
        echo "Rename the Go module from deployment-handlers to deployment-operator-handlers"
        echo ""
        echo "Options:"
        echo "  --current        Update only the current branch (no commit)"
        echo "  --all-branches   Update all local branches (commits changes)"
        echo "  --help           Show this help message"
        echo ""
        echo "Example:"
        echo "  $0 --current           # Update current branch"
        echo "  $0 --all-branches      # Update all local branches"
        exit 0
        ;;
esac
