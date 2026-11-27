#!/usr/bin/env bash
# Synchronously bumps or sets the project version across:
# - frontend/package.json
# - frontend/package-lock.json
# - backend/main.go
# - backend/main_test.go
#
# Usage:
#   ./scripts/bump-version.sh patch|minor|major|<x.y.z>

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PKG_JSON="$ROOT_DIR/frontend/package.json"
PKG_LOCK="$ROOT_DIR/frontend/package-lock.json"
MAIN_GO="$ROOT_DIR/backend/main.go"
MAIN_TEST_GO="$ROOT_DIR/backend/main_test.go"

TARGET="${1:-patch}"

CURRENT_VERSION="$(python3 -c "import json; print(json.load(open('$PKG_JSON'))['version'])")"

if [[ "$TARGET" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  NEW_VERSION="$TARGET"
else
  IFS='.' read -r MAJOR MINOR PATCH <<< "$CURRENT_VERSION"
  case "$TARGET" in
    patch)
      PATCH=$((PATCH + 1))
      ;;
    minor)
      MINOR=$((MINOR + 1))
      PATCH=0
      ;;
    major)
      MAJOR=$((MAJOR + 1))
      MINOR=0
      PATCH=0
      ;;
    *)
      echo "Usage: $0 {patch|minor|major|<x.y.z>}" >&2
      exit 1
      ;;
  esac
  NEW_VERSION="${MAJOR}.${MINOR}.${PATCH}"
fi

python3 - "$NEW_VERSION" "$PKG_JSON" "$PKG_LOCK" "$MAIN_GO" "$MAIN_TEST_GO" <<'PY'
import pathlib
import re
import sys

version, pkg_json, pkg_lock, main_go, main_test_go = sys.argv[1:]

# 1. Update frontend/package.json (top-level version only, preserving formatting)
p_pkg = pathlib.Path(pkg_json)
text = p_pkg.read_text(encoding="utf-8")
text, n1 = re.subn(r'("version"\s*:\s*")[0-9]+\.[0-9]+\.[0-9]+(")', rf'\g<1>{version}\2', text, count=1)
assert n1 == 1, "Failed to update version in frontend/package.json"
p_pkg.write_text(text, encoding="utf-8")

# 2. Update frontend/package-lock.json (root version + packages[""] version)
p_lock = pathlib.Path(pkg_lock)
if p_lock.exists():
    lock_text = p_lock.read_text(encoding="utf-8")
    lock_text = re.sub(
        r'^(\{\s*"name"\s*:\s*"frontend",\s*"version"\s*:\s*")[0-9]+\.[0-9]+\.[0-9]+(")',
        rf'\g<1>{version}\2',
        lock_text,
        count=1,
    )
    lock_text = re.sub(
        r'(""\s*:\s*\{\s*"name"\s*:\s*"frontend",\s*"version"\s*:\s*")[0-9]+\.[0-9]+\.[0-9]+(")',
        rf'\g<1>{version}\2',
        lock_text,
        count=1,
    )
    p_lock.write_text(lock_text, encoding="utf-8")

# 3. Update backend/main.go
p_main = pathlib.Path(main_go)
main_text = p_main.read_text(encoding="utf-8")
main_text, n2 = re.subn(r'const AppVersion = "[^"]+"', f'const AppVersion = "{version}"', main_text, count=1)
assert n2 == 1, "Failed to update AppVersion in backend/main.go"
p_main.write_text(main_text, encoding="utf-8")

# 4. Update backend/main_test.go
p_test = pathlib.Path(main_test_go)
test_text = p_test.read_text(encoding="utf-8")
test_text, n3 = re.subn(r'expected := "[^"]+"', f'expected := "{version}"', test_text, count=1)
assert n3 == 1, "Failed to update expected version in backend/main_test.go"
p_test.write_text(test_text, encoding="utf-8")
PY

echo "Version bumped: ${CURRENT_VERSION} -> ${NEW_VERSION}"

