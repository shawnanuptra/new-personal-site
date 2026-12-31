package markdownstore

import (
	"bufio"
	"strings"
)

func parseFrontmatter(raw string) (map[string]string, string, error) {
	meta := map[string]string{}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	if !strings.HasPrefix(normalized, "---\n") && normalized != "---" {
		return meta, raw, nil
	}

	rest := strings.TrimPrefix(normalized, "---\n")
	if rest == normalized {
		// file was just "---"
		return meta, "", nil
	}

	scanner := bufio.NewScanner(strings.NewReader(rest))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	lines := []string{}
	foundEnd := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			foundEnd = true
			break
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, "", err
	}
	if !foundEnd {
		// no closing delimiter; treat as normal markdown
		return map[string]string{}, raw, nil
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		// simple key: value parser (YAML subset)
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		value := strings.TrimSpace(line[idx+1:])
		value = trimQuotes(value)
		meta[key] = value
	}

	// Remaining body after frontmatter.
	consumed := strings.Join(lines, "\n")
	var body string
	if consumed == "" {
		body = strings.TrimPrefix(rest, "---\n")
	} else {
		body = strings.TrimPrefix(rest, consumed+"\n---\n")
		if body == rest { // closing delimiter may be at EOF without trailing newline
			body = strings.TrimPrefix(rest, consumed+"\n---")
		}
	}
	body = strings.TrimPrefix(body, "\n")
	return meta, body, nil
}

func trimQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
