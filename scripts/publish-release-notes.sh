#!/usr/bin/env bash
# publish-release-notes.sh — Publishes release notes in all supported languages
# to the GitHub Release body.
#
# Usage: ./scripts/publish-release-notes.sh <tag>
# Example: ./scripts/publish-release-notes.sh v0.2.0
#
# Requires: gh CLI authenticated, docs/release-notes/<tag>/{en,ru,zh}.md files.

set -euo pipefail

TAG="${1:?Usage: $0 <tag>}"

# Extract version without 'v' prefix
VERSION="${TAG#v}"
NOTES_DIR="docs/release-notes/${TAG}"

echo "Publishing release notes for ${TAG}..."

# Check if release notes exist
if [ ! -d "$NOTES_DIR" ]; then
  echo "⚠️  No release notes directory found: ${NOTES_DIR}"
  echo "Creating placeholder release notes..."
  mkdir -p "$NOTES_DIR"

  cat > "$NOTES_DIR/en.md" <<EOF
## ${TAG}

Release ${VERSION}.

### Added
- Initial release.

### Changed
- Nothing.

### Fixed
- Nothing.
EOF

  cp "$NOTES_DIR/en.md" "$NOTES_DIR/ru.md"
  cp "$NOTES_DIR/en.md" "$NOTES_DIR/zh.md"
fi

# Build multi-language body
BODY=""
FIRST=true

for lang in en ru zh; do
  FILE="${NOTES_DIR}/${lang}.md"
  if [ ! -f "$FILE" ]; then
    continue
  fi

  # Get language name
  case "$lang" in
    en) LANG_NAME="English" ;;
    ru) LANG_NAME="Русский" ;;
    zh) LANG_NAME="简体中文" ;;
  esac

  if [ "$FIRST" = true ]; then
    FIRST=false
  else
    BODY="${BODY}

---

"
  fi

  CONTENT=$(cat "$FILE")
  BODY="${BODY}## 🌐 ${LANG_NAME}

${CONTENT}"
done

echo "Release body length: $(echo "$BODY" | wc -c) bytes"

# Update the release body
gh release edit "$TAG" --notes "$BODY"

echo "✅ Release notes published for ${TAG}"
