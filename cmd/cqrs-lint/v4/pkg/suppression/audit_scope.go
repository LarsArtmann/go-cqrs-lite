package suppression

import (
	"path/filepath"
	"sort"
	"strings"
)

// AuditScopeFiles builds the file list for the stale-suppression audit.
// analyzed holds the files the analyzer attributed (packages importing
// go-cqrs-lite); packageFiles holds the raw per-package file lists go/packages
// loaded (every package under the module, build constraints and vendor
// already resolved by the go tool). A directive in a package without a cqrs
// import is invisible to findings, so it can never match one: the audit must
// still see the file or the stale gate silently passes it. Duplicate paths
// collapse; root filters out files outside the analyzed tree (empty root
// keeps everything). The result is sorted for deterministic reports.
func AuditScopeFiles(analyzed []string, packageFiles [][]string, root string) []string {
	seen := make(map[string]bool, len(analyzed)+len(packageFiles))
	paths := make([]string, 0, len(analyzed)+len(packageFiles))

	for _, path := range analyzed {
		paths = appendAuditScopePath(paths, seen, path, root)
	}

	for _, files := range packageFiles {
		for _, path := range files {
			paths = appendAuditScopePath(paths, seen, path, root)
		}
	}

	sort.Strings(paths)

	return paths
}

// appendAuditScopePath appends path when it is new and inside root.
func appendAuditScopePath(
	paths []string,
	seen map[string]bool,
	path string,
	root string,
) []string {
	if path == "" || seen[path] {
		return paths
	}

	if root != "" && !underRoot(path, root) {
		return paths
	}

	seen[path] = true

	return append(paths, path)
}

// underRoot reports whether path equals root or lives underneath it.
func underRoot(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}

	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
