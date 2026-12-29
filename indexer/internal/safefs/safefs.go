package safefs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrSymlinkRejected = errors.New("safefs: symlink rejected")
	ErrRootEscape      = errors.New("safefs: path escapes canonical root")
)

func CanonicalRoot(rootDir string) (string, error) {
	if strings.TrimSpace(rootDir) == "" {
		return "", errors.New("safefs: empty root directory")
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(absRoot)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%w: %s", ErrSymlinkRejected, absRoot)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("safefs: root is not a directory: %s", absRoot)
	}
	return filepath.EvalSymlinks(absRoot)
}

func ValidateWithinRoot(canonicalRoot, targetPath string) (string, error) {
	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(absTarget)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%w: %s", ErrSymlinkRejected, absTarget)
	}
	resolved, err := filepath.EvalSymlinks(absTarget)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(canonicalRoot, resolved)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%w: %s", ErrRootEscape, targetPath)
	}
	return rel, nil
}

func ReadFileInRoot(rootDir, targetPath string) ([]byte, error) {
	canonicalRoot, err := CanonicalRoot(rootDir)
	if err != nil {
		return nil, err
	}
	rel, err := ValidateWithinRoot(canonicalRoot, targetPath)
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(os.DirFS(canonicalRoot), filepath.ToSlash(rel))
}

func ReadRegularFile(targetPath string) ([]byte, error) {
	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(absTarget)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s", ErrSymlinkRejected, absTarget)
	}
	parentDir, err := filepath.EvalSymlinks(filepath.Dir(absTarget))
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(os.DirFS(parentDir), filepath.Base(absTarget))
}
