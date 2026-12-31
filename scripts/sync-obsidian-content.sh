#!/usr/bin/env bash
set -euo pipefail

# Hybrid content sync: copy selected Obsidian notes into repo content folders.
#
# Usage:
#   OBSIDIAN_VAULT="$HOME/Documents/MyVault" ./scripts/sync-obsidian-content.sh
#
# Optional overrides:
#   BLOGS_SRC="$HOME/Documents/MyVault/PersonalSite/Blogs" \
#   PROJECTS_SRC="$HOME/Documents/MyVault/PersonalSite/Projects" \
#   TIL_SRC="$HOME/Documents/MyVault/PersonalSite/Today I Learned" \
#   ./scripts/sync-obsidian-content.sh

VAULT="${OBSIDIAN_VAULT:-}"
BLOGS_SRC="${BLOGS_SRC:-${VAULT:+$VAULT/PersonalSite/Blogs}}"
PROJECTS_SRC="${PROJECTS_SRC:-${VAULT:+$VAULT/PersonalSite/Projects}}"
TIL_SRC="${TIL_SRC:-${VAULT:+$VAULT/PersonalSite/Today I Learned}}"

if [[ -z "${BLOGS_SRC}" || -z "${PROJECTS_SRC}" ]]; then
  echo "Set OBSIDIAN_VAULT or both BLOGS_SRC and PROJECTS_SRC" >&2
  exit 1
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BLOGS_DST="$ROOT/content/blogs"
PROJECTS_DST="$ROOT/content/projects"
TIL_DST="$ROOT/content/today-i-learned"

mkdir -p "$BLOGS_DST" "$PROJECTS_DST" "$TIL_DST"

echo "Syncing blogs:    $BLOGS_SRC -> $BLOGS_DST"
rsync -av --delete --include='*/' --include='*.md' --exclude='*' "$BLOGS_SRC/" "$BLOGS_DST/"

echo "Syncing projects: $PROJECTS_SRC -> $PROJECTS_DST"
rsync -av --delete --include='*/' --include='*.md' --exclude='*' "$PROJECTS_SRC/" "$PROJECTS_DST/"

if [[ -n "${TIL_SRC}" ]]; then
  echo "Syncing today-i-learned: $TIL_SRC -> $TIL_DST"
  rsync -av --delete --include='*/' --include='*.md' --exclude='*' "$TIL_SRC/" "$TIL_DST/"
fi

echo "Done. Review with: git status -- content"
