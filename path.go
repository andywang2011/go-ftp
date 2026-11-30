package ftp

import "strings"

// validateRemotePath rejects empty paths and any path containing ".." segments
// (path traversal). Callers must pass remote paths already normalized by policy.
func validateRemotePath(remotePath string) error {
	if strings.TrimSpace(remotePath) == "" {
		return ErrInvalidRemotePath
	}
	for _, part := range strings.Split(remotePath, "/") {
		if part == ".." {
			return ErrInvalidRemotePath
		}
	}
	// Also reject Windows-style or embedded ".." without separators.
	if strings.Contains(remotePath, "..") {
		return ErrInvalidRemotePath
	}
	return nil
}
