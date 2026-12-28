package main

import "strings"

func normalizePathEntry(p string) string {
	s := strings.TrimSpace(p)
	s = strings.Trim(s, `"`)
	s = strings.TrimRight(s, `\/`)
	return strings.ToLower(s)
}

// mergePathEntries appends missing directories to a semicolon-separated PATH string
// using case-insensitive deduplication that ignores trailing slashes.
func mergePathEntries(current string, toAdd []string) (string, bool) {
	existing := []string{}
	seen := map[string]bool{}

	for _, part := range strings.Split(current, ";") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		norm := normalizePathEntry(p)
		if !seen[norm] {
			seen[norm] = true
			existing = append(existing, p)
		}
	}

	changed := false
	for _, add := range toAdd {
		p := strings.TrimSpace(add)
		if p == "" {
			continue
		}
		norm := normalizePathEntry(p)
		if !seen[norm] {
			seen[norm] = true
			existing = append(existing, p)
			changed = true
		}
	}
	return strings.Join(existing, ";"), changed
}

// removePathEntries strips matching directories from a semicolon-separated PATH string
// using case-insensitive comparison that ignores trailing slashes.
func removePathEntries(current string, toRemove []string) (string, bool) {
	rm := map[string]bool{}
	for _, r := range toRemove {
		norm := normalizePathEntry(r)
		if norm != "" {
			rm[norm] = true
		}
	}

	kept := []string{}
	changed := false
	for _, part := range strings.Split(current, ";") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if rm[normalizePathEntry(p)] {
			changed = true
			continue
		}
		kept = append(kept, p)
	}
	return strings.Join(kept, ";"), changed
}
