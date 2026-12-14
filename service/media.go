package service

import "strings"

// PublicURL turns a stored avatar or image into a browser URL.
//
// This replaces helpers/storage.URL from the Goravel app. TESTIMONIALS_PUBLIC_URL
// is the prefix (the R2 public URL in the original app). Absolute http(s) and
// data URLs, and paths already under /storage, are returned unchanged.
func PublicURL(base, stored string) string {
	stored = strings.TrimSpace(stored)
	if stored == "" || strings.HasPrefix(stored, "http") || strings.HasPrefix(stored, "data:") {
		return stored
	}
	if strings.HasPrefix(stored, "/storage/") {
		return stored
	}
	if strings.HasPrefix(stored, "storage/") {
		return "/" + stored
	}
	key := strings.TrimPrefix(stored, "/")
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" || key == "" {
		return key
	}
	return base + "/" + key
}

// StoredPath is the value to persist.
//
// A URL under base is reduced to its key. Other absolute URLs stay as written.
// This replaces helpers/storage.StoredPath, which stripped the R2 public URL.
func StoredPath(base, value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base != "" && strings.HasPrefix(trimmed, base+"/") {
		return strings.TrimPrefix(trimmed, base+"/")
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "data:") {
		return trimmed
	}
	return strings.TrimPrefix(trimmed, "/")
}
