#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SKILLS_ROOT="$ROOT_DIR/skills"
DEFAULT_CLIP_SKILL="khmer-video"

usage() {
  cat <<'EOF'
Usage: ./install-skill.sh [option]

Options:
  (no args)          Link all skills in skills/*/ to detected agents
  --link             Same as no arguments
  --check            Verify symlinks, broken markdown links, and SKILL.md sizes
  --clip [skill]     Copy a skill's SKILL.md to clipboard (default: khmer-video)
  --copy [skill]     Alias for --clip
  -h, --help         Show this help
EOF
}

copy_to_clipboard() {
  local skill_name="${1:-$DEFAULT_CLIP_SKILL}"
  local skill_md="$SKILLS_ROOT/$skill_name/SKILL.md"
  if [[ ! -f "$skill_md" ]]; then
    echo "Error: $skill_md not found." >&2
    exit 1
  fi
  if command -v pbcopy >/dev/null 2>&1; then
    pbcopy < "$skill_md"
    echo "Copied $skill_name/SKILL.md to clipboard (pbcopy)."
  elif command -v wl-copy >/dev/null 2>&1; then
    wl-copy < "$skill_md"
    echo "Copied $skill_name/SKILL.md to clipboard (wl-copy)."
  elif command -v xclip >/dev/null 2>&1; then
    xclip -selection clipboard < "$skill_md"
    echo "Copied $skill_name/SKILL.md to clipboard (xclip)."
  elif command -v xsel >/dev/null 2>&1; then
    xsel --clipboard --input < "$skill_md"
    echo "Copied $skill_name/SKILL.md to clipboard (xsel)."
  else
    echo "No clipboard tool found (install pbcopy, wl-copy, xclip, or xsel)." >&2
    echo "Skill file path: $skill_md" >&2
    exit 1
  fi
}

check_skills() {
  local status=0
  echo "=== Skill Symlink Status ==="
  local candidates=(
    "$HOME/.agents/skills"
    "$HOME/.gemini/config/skills"
    "$HOME/.claude/skills"
    "$HOME/.codex/skills"
  )
  for d in "$SKILLS_ROOT"/*; do
    [[ -d "$d" && -f "$d/SKILL.md" ]] || continue
    local sname
    sname="$(basename "$d")"
    local sz
    sz="$(wc -c < "$d/SKILL.md" | tr -d ' ')"
    echo "  $sname/SKILL.md (${sz} bytes)"
    for target_root in "${candidates[@]}"; do
      [[ -d "$target_root" ]] || continue
      local dest="$target_root/$sname"
      if [[ -L "$dest" && "$dest" -ef "$d" ]]; then
        echo "    [OK] $dest"
      elif [[ -e "$dest" || -L "$dest" ]]; then
        echo "    [STALE] $dest (run ./install-skill.sh to relink)"
        status=1
      else
        echo "    [MISSING] $dest (run ./install-skill.sh to link)"
        status=1
      fi
    done
  done

  echo "=== Markdown Link & Script Health ==="
  python3 - "$SKILLS_ROOT" <<'PYEOF' || status=1
import os, re, sys
root = sys.argv[1]
link_re = re.compile(r'\[[^\]]+\]\(([^)#]+)(?:#[^)]*)?\)')
broken = []
for dirpath, _, filenames in os.walk(root):
    if "__pycache__" in dirpath:
        continue
    for fn in filenames:
        if not fn.endswith(".md"):
            continue
        full = os.path.join(dirpath, fn)
        text = open(full, encoding="utf-8", errors="ignore").read()
        for m in link_re.finditer(text):
            target = m.group(1).strip()
            if target.startswith(("http://", "https://", "mailto:", "file://")):
                continue
            resolved = os.path.normpath(os.path.join(os.path.dirname(full), target))
            if not os.path.exists(resolved):
                broken.append((os.path.relpath(full, root), target))
if broken:
    for rel, tgt in broken:
        print(f"  [BROKEN LINK] {rel} -> {tgt}")
    sys.exit(1)
print("  [OK] Zero broken internal markdown links across skills/")
PYEOF
  exit "$status"
}

case "${1:-}" in
  ""|--link) ;;
  --check) check_skills ;;
  --clip|--copy) copy_to_clipboard "${2:-$DEFAULT_CLIP_SKILL}"; exit 0 ;;
  -h|--help) usage; exit 0 ;;
  *) echo "Unknown option: $1" >&2; usage >&2; exit 1 ;;
esac

SKILL_DIRS=()
for d in "$SKILLS_ROOT"/*; do
  if [[ -d "$d" && -f "$d/SKILL.md" ]]; then
    SKILL_DIRS+=("$d")
  fi
done

if [[ ${#SKILL_DIRS[@]} -eq 0 ]]; then
  echo "Error: no skills found in $SKILLS_ROOT" >&2
  exit 1
fi

CANDIDATES=(
  "$HOME/.agents/skills"
  "$HOME/.gemini/config/skills"
  "$HOME/.claude/skills"
  "$HOME/.codex/skills"
)

TARGETS=()
for dir in "${CANDIDATES[@]}"; do
  parent="$(dirname "$dir")"
  if [[ -d "$dir" || -d "$parent" ]]; then
    TARGETS+=("$dir")
  fi
done

if [[ ${#TARGETS[@]} -eq 0 ]]; then
  TARGETS=("$HOME/.agents/skills")
fi

for skill_src in "${SKILL_DIRS[@]}"; do
  skill_name="$(basename "$skill_src")"
  for target_root in "${TARGETS[@]}"; do
    mkdir -p "$target_root"
    dest="$target_root/$skill_name"
    if [[ -L "$dest" && "$dest" -ef "$skill_src" ]]; then
      continue
    elif [[ -L "$dest" ]]; then
      unlink "$dest"
    elif [[ -e "$dest" ]]; then
      if [[ ! -f "$dest/SKILL.md" || "$dest" -ef "$skill_src" ]]; then
        echo "Refusing to replace $dest" >&2
        exit 1
      fi
      archive="$ROOT_DIR/.video-template/archive/agents"
      mkdir -p "$archive"
      backup="$(mktemp -d "$archive/installation.XXXXXXXX")"
      mv "$dest" "$backup/$skill_name"
      echo "Saved previous skill in $backup"
    fi
    ln -s "$skill_src" "$dest"
    echo "Linked: $dest -> $skill_src"
  done
done

echo "Done! Linked ${#SKILL_DIRS[@]} skills. Run './install-skill.sh --check' to verify health."
