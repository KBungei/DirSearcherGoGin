package search

import (
	"regexp"
	"sort"
	"strings"
)

// normalizeString converts to lowercase, and removes unwanted characters
func normalizeString(s string) string {
	// Convert to lowercase
	normalized := strings.ToLower(s)

	// Remove unwanted characters except letters, numbers, spaces, underscore, and '>'
	re := regexp.MustCompile(`[^a-z0-9_ >]+`)
	normalized = re.ReplaceAllString(normalized, "")

	// Reduce multiple spaces to one
	spaceRe := regexp.MustCompile(`\s+`)
	normalized = spaceRe.ReplaceAllString(normalized, " ")

	return strings.TrimSpace(normalized)
}

// parseQuery parses the search query into include and exclude parts and order flag
func parseQuery(query string) (includeParts []string, excludeParts []string, order bool) {
	order = false
	// Check for order checkbox indicated by trailing " order:true" or similar (for now, passed as param)
	// The order param is passed separately, so ignore here

	// Split by '!' for exclusion
	parts := strings.SplitN(query, "!", 2)
	includeStr := parts[0]
	excludeStr := ""
	if len(parts) > 1 {
		excludeStr = parts[1]
	}

	// Split include by '>'
	includeParts = make([]string, 0)
	for _, part := range strings.Split(includeStr, ">") {
		part = strings.TrimSpace(part)
		if part != "" {
			includeParts = append(includeParts, part)
		}
	}

	// Split exclude by spaces
	excludeParts = make([]string, 0)
	for _, part := range strings.Fields(excludeStr) {
		part = strings.TrimSpace(part)
		if part != "" {
			excludeParts = append(excludeParts, part)
		}
	}

	return
}

// containsAll checks if s contains all substrings in subs (case insensitive)
func containsAll(s string, subs []string) bool {
	s = strings.ToLower(s)
	for _, sub := range subs {
		if !strings.Contains(s, strings.ToLower(sub)) {
			return false
		}
	}
	return true
}

// containsAny checks if s contains any substring in subs (case insensitive)
func containsAny(s string, subs []string) bool {
	s = strings.ToLower(s)
	for _, sub := range subs {
		if strings.Contains(s, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

// matchTreeOrder checks if path matches the includeParts in order
func matchTreeOrder(pathParts []string, includeParts []string) bool {
	idx := 0
	for _, p := range pathParts {
		if idx >= len(includeParts) {
			break
		}
		if strings.Contains(strings.ToLower(p), strings.ToLower(includeParts[idx])) {
			idx++
		}
	}
	return idx == len(includeParts)
}

// matchTreeAnyOrder checks if path matches includeParts in any order
func matchTreeAnyOrder(pathParts []string, includeParts []string) bool {
	matched := make(map[int]bool)
	for _, p := range pathParts {
		for i, inc := range includeParts {
			if matched[i] {
				continue
			}
			if strings.Contains(strings.ToLower(p), strings.ToLower(inc)) {
				matched[i] = true
			}
		}
	}
	return len(matched) == len(includeParts)
}

// SearchPaths performs the search on paths with given query and order flag
func SearchPaths(paths []string, query string, order bool) []string {
	includeParts, excludeParts, _ := parseQuery(normalizeString(query))

	results := make([]string, 0)

	for _, path := range paths {
		normPath := normalizeString(path)
		pathParts := strings.Split(normPath, string(osPathSeparator()))

		// Exclude if any excludeParts found
		if containsAny(normPath, excludeParts) {
			continue
		}

		// Check include parts in order or any order
		match := false
		if order {
			match = matchTreeOrder(pathParts, includeParts)
		} else {
			match = matchTreeAnyOrder(pathParts, includeParts)
		}

		if match {
			results = append(results, path)
		}
	}

	// Sort results from roots to subfolders (by path length and lex order)
	sort.Slice(results, func(i, j int) bool {
		if len(results[i]) == len(results[j]) {
			return results[i] < results[j]
		}
		return len(results[i]) < len(results[j])
	})

	return results
}

// osPathSeparator returns the OS path separator as string
func osPathSeparator() rune {
	return '\\' // Assuming Windows as per example paths
}
