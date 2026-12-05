package iox

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrInvalidRoot = errors.New("InvalidRoot")

// OpenRootDir validates that dir is an existing directory and opens an os.Root on it.
func OpenRootDir(dir string) (*os.Root, string, error) {
	if dir == "" {
		return nil, "", fmt.Errorf("%w: empty root directory", ErrInvalidRoot)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrInvalidRoot, err)
	}
	if !info.IsDir() {
		return nil, "", fmt.Errorf("%w: %s is not a directory", ErrInvalidRoot, dir)
	}
	cleanDir := filepath.Clean(dir)
	root, err := os.OpenRoot(cleanDir)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrInvalidRoot, err)
	}
	return root, cleanDir, nil
}

// resolveRootRel converts rawPath into a root-relative local path under baseDir.
// It accepts absolute paths inside absBaseDir, paths prefixed with baseDir, and
// root-relative paths (e.g. from git ls-files). Escaping paths return ok == false.
func resolveRootRel(baseDir, absBaseDir, rawPath string) (string, bool) {
	if rawPath == "" {
		return "", false
	}
	cleanRaw := filepath.Clean(rawPath)
	if filepath.IsAbs(cleanRaw) {
		if absBaseDir == "" {
			return "", false
		}
		rel, err := filepath.Rel(absBaseDir, cleanRaw)
		if err != nil || !filepath.IsLocal(rel) {
			return "", false
		}
		return rel, true
	}
	cleanBase := filepath.Clean(baseDir)
	if !filepath.IsAbs(cleanBase) {
		if cleanBase == "." {
			if !filepath.IsLocal(cleanRaw) {
				return "", false
			}
			return cleanRaw, true
		}
		if rel, err := filepath.Rel(cleanBase, cleanRaw); err == nil && filepath.IsLocal(rel) {
			return rel, true
		}
	}
	if filepath.IsLocal(cleanRaw) {
		return cleanRaw, true
	}
	return "", false
}
