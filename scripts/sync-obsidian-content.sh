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
#   ./scripts/sync-obsidian-content.sh

VAULT="${OBSIDIAN_VAULT:-}"
BLOGS_SRC="${BLOGS_SRC:-${VAULT:+$VAULT/PersonalSite/Blogs}}"
PROJECTS_SRC="${PROJECTS_SRC:-${VAULT:+$VAULT/PersonalSite/Projects}}"

if [[ -z "${BLOGS_SRC}" || -z "${PROJECTS_SRC}" ]]; then
  echo "Set OBSIDIAN_VAULT or both BLOGS_SRC and PROJECTS_SRC" >&2
  exit 1
fi

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BLOGS_DST="$ROOT/content/blogs"
PROJECTS_DST="$ROOT/content/projects"

mkdir -p "$BLOGS_DST" "$PROJECTS_DST"

echo "Syncing blogs:    $BLOGS_SRC -> $BLOGS_DST"
rsync -av --delete --include='*/' --include='*.md' --exclude='*' "$BLOGS_SRC/" "$BLOGS_DST/"

echo "Syncing projects: $PROJECTS_SRC -> $PROJECTS_DST"
rsync -av --delete --include='*/' --include='*.md' --exclude='*' "$PROJECTS_SRC/" "$PROJECTS_DST/"

echo "Done. Review with: git status -- content"
