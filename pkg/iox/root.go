package iox

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/berquerant/ndql/pkg/capabilities"
)

const maxGitignoreFileSize int64 = 1 << 20 // 1 MiB cap per .gitignore file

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

// validateRootPathComponents inspects every path prefix of rel inside root via Lstat,
// enforcing symlink policy, ancestor directory policy, and leaf policy.
// It returns (resolvedInfo, leafLstatInfo, ok).
func validateRootPathComponents(root *os.Root, absBaseDir, rel string, matcher *capabilities.PathMatcher) (fs.FileInfo, fs.FileInfo, bool) {
	if matcher == nil {
		return nil, nil, false
	}
	canonical := capabilities.CanonicalRelPath(rel)
	if canonical == "." {
		info, err := root.Stat(".")
		if err != nil {
			return nil, nil, false
		}
		return info, info, true
	}
	parts := strings.Split(canonical, "/")
	var (
		hadSymlink bool
		leafLstat  fs.FileInfo
	)
	for i := range parts {
		pref := strings.Join(parts[:i+1], "/")
		nativePref := filepath.FromSlash(pref)
		st, err := root.Lstat(nativePref)
		if err != nil {
			return nil, nil, false
		}
		if st.Mode()&fs.ModeSymlink != 0 {
			if !matcher.FollowSymlinks() {
				return nil, nil, false
			}
			hadSymlink = true
		}
		if i < len(parts)-1 {
			if !matcher.AllowDir(pref) {
				return nil, nil, false
			}
			continue
		}
		leafLstat = st
	}
	if hadSymlink {
		resolved, ok := checkSymlinkTarget(root, absBaseDir, rel, matcher)
		if !ok {
			return nil, nil, false
		}
		if !allowByKind(matcher, canonical, resolved.IsDir()) {
			return nil, nil, false
		}
		return resolved, leafLstat, true
	}
	if !allowByKind(matcher, canonical, leafLstat.IsDir()) {
		return nil, nil, false
	}
	return leafLstat, leafLstat, true
}

func allowByKind(matcher *capabilities.PathMatcher, canonical string, isDir bool) bool {
	if isDir {
		return matcher.AllowDir(canonical)
	}
	return matcher.AllowFile(canonical)
}

func checkSymlinkTarget(root *os.Root, absBaseDir, rel string, matcher *capabilities.PathMatcher) (fs.FileInfo, bool) {
	info, _, ok := resolveSymlinkTarget(root, absBaseDir, rel, matcher)
	return info, ok
}

func resolveSymlinkTarget(root *os.Root, absBaseDir, rel string, matcher *capabilities.PathMatcher) (fs.FileInfo, string, bool) {
	if !matcher.FollowSymlinks() || absBaseDir == "" {
		return nil, "", false
	}
	info, err := root.Stat(rel)
	if err != nil {
		return nil, "", false
	}
	realBase, err := filepath.EvalSymlinks(absBaseDir)
	if err != nil {
		return nil, "", false
	}
	realTarget, err := filepath.EvalSymlinks(filepath.Join(absBaseDir, rel))
	if err != nil {
		return nil, "", false
	}
	targetRel, err := filepath.Rel(realBase, realTarget)
	if err != nil || !filepath.IsLocal(targetRel) {
		return nil, "", false
	}
	if !allowByKind(matcher, capabilities.CanonicalRelPath(targetRel), info.IsDir()) {
		return nil, "", false
	}
	return info, targetRel, true
}

// canonicalRootTarget resolves rel to its real root-relative target when any path
// component is a symlink (assuming validateRootPathComponents already succeeded).
func canonicalRootTarget(root *os.Root, absBaseDir, rel string, matcher *capabilities.PathMatcher) string {
	if !matcher.FollowSymlinks() || absBaseDir == "" {
		return rel
	}
	if _, targetRel, ok := resolveSymlinkTarget(root, absBaseDir, rel, matcher); ok {
		return targetRel
	}
	return rel
}

func formatRootPath(baseDir, nativeRel string, emitRelative bool) string {
	if emitRelative {
		return capabilities.CanonicalRelPath(nativeRel)
	}
	return filepath.Join(baseDir, nativeRel)
}

func relDepth(start, rel string) int {
	if rel == start || rel == "." {
		return 0
	}
	trimmed := rel
	if start != "." && strings.HasPrefix(rel, start+"/") {
		trimmed = strings.TrimPrefix(rel, start+"/")
	}
	if trimmed == "" || trimmed == "." {
		return 0
	}
	return strings.Count(trimmed, "/") + 1
}

func readRootGitignore(root *os.Root) capabilities.GitignoreReader {
	if root == nil {
		return nil
	}
	return func(dir string) ([]byte, bool) {
		rel := ".gitignore"
		if dir != "" && dir != "." {
			rel = filepath.Join(filepath.FromSlash(dir), ".gitignore")
		}
		st, err := root.Lstat(rel)
		if err != nil || !st.Mode().IsRegular() || st.Size() > maxGitignoreFileSize {
			return nil, false
		}
		f, err := root.Open(rel)
		if err != nil {
			return nil, false
		}
		defer func() {
			_ = f.Close()
		}()
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() || !os.SameFile(st, info) {
			return nil, false
		}
		data, err := io.ReadAll(io.LimitReader(f, maxGitignoreFileSize+1))
		if err != nil || int64(len(data)) > maxGitignoreFileSize {
			return nil, false
		}
		return data, true
	}
}

func attachRootGitignore(matcher *capabilities.PathMatcher, root *os.Root, policy capabilities.Policy) {
	if matcher == nil || root == nil || policy.AllowIgnored() {
		return
	}
	matcher.SetIgnoreMatcher(capabilities.NewGitignoreMatcher(readRootGitignore(root)))
}

func compileRootPathMatcher(root *os.Root, policy capabilities.Policy) (*capabilities.PathMatcher, error) {
	matcher, err := capabilities.CompilePathMatcher(policy)
	if err != nil {
		return nil, err
	}
	attachRootGitignore(matcher, root, policy)
	return matcher, nil
}

// rootlessRelPath converts an arbitrary path into a slash-normalized relative form
// for PathMatcher checks in rootless walkers/caches while preserving ".." rejection.
func rootlessRelPath(rawPath string) string {
	cleaned := filepath.ToSlash(filepath.Clean(rawPath))
	if strings.HasPrefix(cleaned, "/") {
		return strings.TrimLeft(cleaned, "/")
	}
	return cleaned
}
