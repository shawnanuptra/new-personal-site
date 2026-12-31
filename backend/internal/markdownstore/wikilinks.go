package markdownstore

import (
	"path/filepath"
	"regexp"
	"strings"
)

var wikiLinkRE = regexp.MustCompile(`!?\[\[([^\]]+)\]\]`)

// normalizeWikiLinks converts Obsidian wikilinks to standard markdown links.
// Supported:
// - [[slug]] -> [slug](/blogs/slug) (or projects)
// - [[slug|Label]] -> [Label](/blogs/slug)
// - [[slug#Heading|Label]] -> [Label](/blogs/slug#heading)
// - ![[image.png]] -> ![](/images/image.png) (basic embed support)
// Unknown note links become plain text label/target.
func normalizeWikiLinks(md string, currentCollection string, idx linkIndex) string {
	return wikiLinkRE.ReplaceAllStringFunc(md, func(match string) string {
		embed := strings.HasPrefix(match, "!")
		inner := match
		inner = strings.TrimPrefix(inner, "!")
		inner = strings.TrimPrefix(inner, "[[")
		inner = strings.TrimSuffix(inner, "]]")
		if strings.TrimSpace(inner) == "" {
			return match
		}

		// alias: target|label
		target := inner
		label := ""
		if pipe := strings.Index(inner, "|"); pipe >= 0 {
			target = inner[:pipe]
			label = inner[pipe+1:]
		}

		target = strings.TrimSpace(target)
		label = strings.TrimSpace(label)

		// heading anchor: note#Heading
		anchor := ""
		if hash := strings.Index(target, "#"); hash >= 0 {
			anchor = target[hash+1:]
			target = target[:hash]
		}
		target = strings.TrimSpace(target)
		anchor = slugifyAnchor(anchor)

		// If it's an embed and looks like a file/image, convert to markdown image.
		if embed && looksLikeAsset(target) {
			asset := normalizeAssetRef(target)
			alt := label
			if alt == "" {
				alt = ""
			}
			return "![" + alt + "](" + asset + ")"
		}

		// If no note target but there is an anchor (rare), leave as-is.
		if target == "" {
			return match
		}

		if label == "" {
			label = target
			if anchor != "" {
				label = target
			}
		}

		href, ok := resolveNoteHref(target, currentCollection, idx)
		if !ok {
			// Unresolved link: render label as plain text to avoid broken markdown route.
			if label != "" {
				return label
			}
			return target
		}
		if anchor != "" {
			href += "#" + anchor
		}
		return "[" + label + "](" + href + ")"
	})
}

func resolveNoteHref(target, currentCollection string, idx linkIndex) (string, bool) {
	key := normalizeWikiTarget(target)

	// Prefer same collection for ambiguous names, then fall back to the rest.
	order := []string{currentCollection, "blogs", "projects", "today-i-learned"}
	for _, collection := range order {
		switch collection {
		case "blogs":
			if slug, ok := idx.blogSlugs[key]; ok {
				return "/blogs/" + slug, true
			}
		case "projects":
			if slug, ok := idx.projectSlugs[key]; ok {
				return "/projects/" + slug, true
			}
		case "today-i-learned":
			if slug, ok := idx.entrySlugs[key]; ok {
				return "/today-i-learned/" + slug, true
			}
		}
	}
	return "", false
}

func normalizeWikiTarget(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".md")
	// Obsidian links may include folder path; use basename.
	if strings.Contains(s, "/") {
		s = filepath.Base(s)
	}
	if strings.Contains(s, "\\") {
		parts := strings.Split(s, "\\")
		s = parts[len(parts)-1]
	}
	return normalizeKey(s)
}

func looksLikeAsset(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".avif", ".pdf"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func slugifyAnchor(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return ""
	}
	// simple anchor slug; good enough for common headings
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		isLetter := r >= 'a' && r <= 'z'
		isDigit := r >= '0' && r <= '9'
		if isLetter || isDigit {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if r == ' ' || r == '-' || r == '_' {
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
