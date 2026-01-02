#!/bin/bash
# jj-stack Test Script
# Creates a fake jj colocated repo, makes stacked changes, and tests jj-stack

set -e

# Configuration - UPDATE THESE
BITBUCKET_URL="https://your-bitbucket.example.com"
PROJECT_KEY="YOUR_PROJECT"
REPO_SLUG="jj-stack-test"
TEST_DIR="/tmp/jj-stack-test-$(date +%s)"

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

pause() {
    echo ""
    echo -e "${YELLOW}>>> Press ENTER to continue to the next step...${NC}"
    read -r
}

step() {
    echo ""
    echo -e "${GREEN}═══════════════════════════════════════════════════════════════${NC}"
    echo -e "${GREEN}STEP $1: $2${NC}"
    echo -e "${GREEN}═══════════════════════════════════════════════════════════════${NC}"
    echo ""
}

run() {
    echo -e "${CYAN}$ $*${NC}"
    "$@"
}

# ============================================================================
step 1 "Create test directory and initialize git repo"
# ============================================================================

echo "Creating test directory: $TEST_DIR"
mkdir -p "$TEST_DIR"
cd "$TEST_DIR"

run git init
run git config user.email "test@example.com"
run git config user.name "Test User"

# Create initial commit
echo "# jj-stack Test Repository" > README.md
run git add README.md
run git commit -m "Initial commit"

echo ""
echo "✓ Git repository initialized at $TEST_DIR"
pause

# ============================================================================
step 2 "Initialize jj colocated mode"
# ============================================================================

run jj git init --colocate

echo ""
echo "✓ Jujutsu initialized in colocated mode"
echo ""
echo "Current jj log:"
run jj log --limit 5
pause

# ============================================================================
step 3 "Configure jj-stack"
# ============================================================================

cat > .jj-stack.toml << EOF
[bitbucket]
base_url = "$BITBUCKET_URL"
project = "$PROJECT_KEY"
repository = "$REPO_SLUG"

[defaults]
trunk_branch = "main"
max_stack_size = 10
EOF

echo "Created .jj-stack.toml:"
cat .jj-stack.toml
echo ""
echo "NOTE: Make sure BITBUCKET_TOKEN environment variable is set!"
echo "      export BITBUCKET_TOKEN='your-personal-access-token'"
pause

# ============================================================================
step 4 "Create first change in the stack (base feature)"
# ============================================================================

# Create a new change
run jj new -m "feat: Add user authentication module"

# Add some files
mkdir -p src/auth
cat > src/auth/login.go << 'EOF'
package auth

func Login(username, password string) (string, error) {
    // TODO: Implement login logic
    return "token123", nil
}
EOF

run jj describe -m "feat: Add user authentication module

This change introduces the base authentication module with login functionality."

echo ""
echo "Created first change with auth module"
run jj log --limit 5

# Create a bookmark for this change
run jj bookmark create feature/auth-login

echo ""
echo "✓ First change created with bookmark: feature/auth-login"
pause

# ============================================================================
step 5 "Create second change in the stack (depends on first)"
# ============================================================================

run jj new -m "feat: Add logout functionality"

cat > src/auth/logout.go << 'EOF'
package auth

func Logout(token string) error {
    // TODO: Implement logout logic
    return nil
}
EOF

run jj describe -m "feat: Add logout functionality

Adds the ability for users to log out and invalidate their session tokens."

run jj bookmark create feature/auth-logout

echo ""
echo "Created second change that depends on login"
run jj log --limit 5
echo ""
echo "✓ Second change created with bookmark: feature/auth-logout"
pause

# ============================================================================
step 6 "Create third change in the stack (depends on second)"
# ============================================================================

run jj new -m "feat: Add password reset"

cat > src/auth/reset.go << 'EOF'
package auth

func ResetPassword(email string) error {
    // TODO: Send password reset email
    return nil
}
EOF

run jj describe -m "feat: Add password reset functionality

Allows users to request a password reset via email."

run jj bookmark create feature/auth-reset

echo ""
echo "Created third change in the stack"
run jj log --limit 10
echo ""
echo "✓ Third change created with bookmark: feature/auth-reset"
pause

# ============================================================================
step 7 "View the current stack with jj-stack status"
# ============================================================================

echo "Running: jj-stack status"
echo ""

# Find jj-stack executable
if command -v jj-stack &> /dev/null; then
    run jj-stack status
elif [ -f "../jj-stack/jj-stack.exe" ]; then
    run ../jj-stack/jj-stack.exe status
elif [ -f "../jj-stack/jj-stack" ]; then
    run ../jj-stack/jj-stack status
else
    echo "ERROR: jj-stack executable not found!"
    echo "Please build it first: cd jj-stack && go build -o jj-stack ./cmd/jj-stack"
fi

pause

# ============================================================================
step 8 "Push branches to remote (preparing for PR creation)"  
# ============================================================================

echo "First, you need to add a Bitbucket remote."
echo ""
echo "If your Bitbucket repo exists, run:"
echo "  git remote add origin https://your-bitbucket.example.com/scm/$PROJECT_KEY/$REPO_SLUG.git"
echo ""
echo "Then push all branches:"
echo "  jj git push --all"
echo ""
echo "Or use jj-stack push to create PRs:"
echo "  jj-stack push"
echo ""
echo "(Skipping actual push since remote may not be configured)"
pause

# ============================================================================
step 9 "Test jj-stack push with --dry-run"
# ============================================================================

echo "Running: jj-stack push --dry-run"
echo ""

if command -v jj-stack &> /dev/null; then
    run jj-stack push --dry-run || true
elif [ -f "../jj-stack/jj-stack.exe" ]; then
    run ../jj-stack/jj-stack.exe push --dry-run || true
elif [ -f "../jj-stack/jj-stack" ]; then
    run ../jj-stack/jj-stack push --dry-run || true
else
    echo "ERROR: jj-stack executable not found!"
fi

pause

# ============================================================================
step 10 "Summary"
# ============================================================================

echo "Test repository created at: $TEST_DIR"
echo ""
echo "Stack structure:"
jj log --limit 10
echo ""
echo "Bookmarks:"
jj bookmark list
echo ""
echo "To actually create PRs on Bitbucket:"
echo "  1. Ensure BITBUCKET_TOKEN is set"
echo "  2. Add git remote: git remote add origin <bitbucket-url>"
echo "  3. Run: jj-stack push"
echo ""
echo "To clean up:"
echo "  rm -rf $TEST_DIR"
echo ""
echo -e "${GREEN}✓ Test complete!${NC}"
