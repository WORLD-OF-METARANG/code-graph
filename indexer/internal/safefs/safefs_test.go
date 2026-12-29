package safefs_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/safefs"
)

func TestReadFileInRootRejectsSymlinkAndEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	safeFile := filepath.Join(root, "pkg", "ok.go")
	if err := os.MkdirAll(filepath.Dir(safeFile), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(safeFile, []byte("package pkg\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := safefs.ReadFileInRoot(root, safeFile)
	if err != nil || string(got) != "package pkg\n" {
		t.Fatalf("expected clean confined read, got err=%v body=%q", err, string(got))
	}

	secretFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secretFile, []byte("TOP_SECRET"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(root, "escape_link.go")
	if err := os.Symlink(secretFile, linkPath); err != nil {
		t.Fatal(err)
	}
	if _, err := safefs.ReadFileInRoot(root, linkPath); !errors.Is(err, safefs.ErrSymlinkRejected) {
		t.Fatalf("expected ErrSymlinkRejected for symlink escape, got %v", err)
	}
	if _, err := safefs.ReadFileInRoot(root, secretFile); !errors.Is(err, safefs.ErrRootEscape) {
		t.Fatalf("expected ErrRootEscape for outside file, got %v", err)
	}
}
