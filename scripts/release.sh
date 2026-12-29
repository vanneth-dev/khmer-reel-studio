#!/usr/bin/env bash
set -euo pipefail

# One-command release helper for Khmer Reel Studio.
# Usage:
#   ./scripts/release.sh 1.0.0
#   ./scripts/release.sh v1.0.1
#   ./scripts/release.sh patch|minor|major
# Options:
#   --no-push   Commit and tag locally without pushing to origin
#   --dry-run   Print planned changes without editing, committing, or pushing

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

INPUT=""
NO_PUSH=0
DRY_RUN=0

for arg in "$@"; do
  case "$arg" in
    --no-push) NO_PUSH=1 ;;
    --dry-run) DRY_RUN=1 ;;
    -h|--help)
      sed -n '3,11p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      if [ -z "$INPUT" ]; then
        INPUT="$arg"
      else
        echo "Error: unexpected argument '$arg'" >&2
        exit 1
      fi
      ;;
  esac
done

if [ -z "$INPUT" ]; then
  echo "Usage: ./scripts/release.sh <version|patch|minor|major> [--no-push] [--dry-run]" >&2
  exit 1
fi

CURRENT="1.0.0"
if [ -f "$ROOT_DIR/VERSION" ]; then
  CURRENT="$(tr -d '[:space:]' < "$ROOT_DIR/VERSION")"
fi
CURRENT="${CURRENT#v}"

IFS='.' read -r CUR_MAJOR CUR_MINOR CUR_PATCH <<< "$CURRENT"
CUR_MAJOR="${CUR_MAJOR:-1}"
CUR_MINOR="${CUR_MINOR:-0}"
CUR_PATCH="${CUR_PATCH:-0}"

case "$INPUT" in
  patch) NEW_VER="${CUR_MAJOR}.${CUR_MINOR}.$((CUR_PATCH + 1))" ;;
  minor) NEW_VER="${CUR_MAJOR}.$((CUR_MINOR + 1)).0" ;;
  major) NEW_VER="$((CUR_MAJOR + 1)).0.0" ;;
  *)     NEW_VER="${INPUT#v}" ;;
esac

if ! [[ "$NEW_VER" =~ ^[0-9]+\.[0-9]+\.[0-9]+([+-][A-Za-z0-9.-]+)?$ ]]; then
  echo "Error: invalid semantic version '$NEW_VER' (expected e.g. 1.0.0 or v1.2.3)" >&2
  exit 1
fi

TAG="v${NEW_VER}"

if git rev-parse "$TAG" >/dev/null 2>&1; then
  echo "Error: tag '$TAG' already exists locally." >&2
  exit 1
fi

echo "=== Khmer Reel Studio Release ==="
echo "  Current : v${CURRENT}"
echo "  Target  : ${TAG}"
echo "  Files   : VERSION, internal/updater/updater.go, desktop/wails.json, frontend/package.json, scripts/install-windows-app.ps1"

if [ "$DRY_RUN" -eq 1 ]; then
  echo "  Mode    : dry-run (no files modified)"
  exit 0
fi

# Require clean working tree (ignore untracked scratch files only if user wants? safer to check tracked changes)
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
  echo "Error: uncommitted changes detected. Commit or stash them before releasing." >&2
  git status --short
  exit 1
fi

python3 - "$NEW_VER" "$TAG" <<'PY'
import pathlib, re, sys

ver, tag = sys.argv[1], sys.argv[2]

def update_file(path_str, pattern, repl):
    p = pathlib.Path(path_str)
    if not p.exists():
        print(f"  [skip] {path_str} (not found)")
        return
    old = p.read_text(encoding="utf-8")
    new, count = re.subn(pattern, repl, old, count=1, flags=re.MULTILINE)
    if count == 0:
        print(f"  [warn] {path_str}: pattern not matched")
        return
    if new != old:
        p.write_text(new, encoding="utf-8")
        print(f"  [updated] {path_str}")
    else:
        print(f"  [ok] {path_str} (already {ver})")

pathlib.Path("VERSION").write_text(ver + "\n", encoding="utf-8")
print("  [updated] VERSION")

update_file(
    "internal/updater/updater.go",
    r'(Version\s*=\s*")v?[^"]+(")',
    rf'\g<1>{tag}\g<2>',
)
update_file(
    "desktop/wails.json",
    r'("productVersion"\s*:\s*")[^"]+(")',
    rf'\g<1>{ver}\g<2>',
)
update_file(
    "frontend/package.json",
    r'("version"\s*:\s*")[^"]+(")',
    rf'\g<1>{ver}\g<2>',
)
update_file(
    "scripts/install-windows-app.ps1",
    r'("DisplayVersion"\s+-Value\s+")[^"]+(")',
    rf'\g<1>{ver}\g<2>',
)
PY

git add VERSION internal/updater/updater.go desktop/wails.json frontend/package.json scripts/install-windows-app.ps1

if [ -n "$(git diff --cached --name-only)" ]; then
  git commit -m "chore(release): ${TAG}"
fi

git tag -a "$TAG" -m "Release ${TAG}"

if [ "$NO_PUSH" -eq 1 ]; then
  echo ""
  echo "Created tag ${TAG} locally (--no-push)."
  echo "Push when ready: git push origin HEAD ${TAG}"
else
  BRANCH="$(git rev-parse --abbrev-ref HEAD)"
  git push origin "$BRANCH" "$TAG"
  echo ""
  echo "Released ${TAG}! GitHub Actions is now building macOS, Windows, and Linux binaries."
fi
