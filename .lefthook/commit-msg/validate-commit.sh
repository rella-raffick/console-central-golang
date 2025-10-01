#!/bin/bash

commit_msg_file=$1
commit_msg=$(cat "$commit_msg_file")

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

if echo "$commit_msg" | grep -qE "^Merge"; then
  exit 0
fi

pattern="^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\(.+\))?: .{1,}"

if ! echo "$commit_msg" | grep -qE "$pattern"; then
  echo -e "${RED}╔════════════════════════════════════════════════════════════╗${NC}"
  echo -e "${RED}║  ❌  INVALID COMMIT MESSAGE FORMAT                         ║${NC}"
  echo -e "${RED}╚════════════════════════════════════════════════════════════╝${NC}"
  echo ""
  echo -e "${YELLOW}Format: ${GREEN}<type>${BLUE}[scope]${NC}: ${GREEN}<description>${NC}"
  echo ""
  echo -e "${YELLOW}Types:${NC} feat, fix, docs, style, refactor, perf, test, build, ci, chore, revert"
  echo ""
  echo -e "${YELLOW}Examples:${NC}"
  echo "  feat: add user authentication"
  echo "  fix(db): resolve connection timeout"
  echo ""
  echo -e "${RED}Your message: $commit_msg${NC}"
  echo ""
  exit 1
fi

echo -e "${GREEN}✅ Commit message valid${NC}"
exit 0
