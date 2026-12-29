package scanner

import (
	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/safefs"
	"os"
	"path/filepath"
	"testing"
)

func TestScanRepositoryConcurrentExtractsGoAndProto(t *testing.T) {
	tmp := t.TempDir()
	goSrc := "package demo\n// VerifyToken validates citizen JWT\nfunc VerifyToken() {}\ntype Session struct{}\n"
	protoSrc := "syntax = \"proto3\";\nservice DemoService {\n  rpc Ping(Req) returns (Res);\n}\n"

	if err := os.WriteFile(filepath.Join(tmp, "demo.go"), []byte(goSrc), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "demo.proto"), []byte(protoSrc), 0600); err != nil {
		t.Fatal(err)
	}

	syms, err := ScanRepositoryConcurrent("demo-repo", tmp, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(syms) < 4 {
		t.Fatalf("expected >=4 symbols (func, type, grpc_service, grpc_rpc), got %d", len(syms))
	}
}

func TestScannerRejectsSymlinkRootAndOutsideFile(t *testing.T) {
	repoDir := t.TempDir()
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "outside.go")
	if err := os.WriteFile(outsideFile, []byte("package outside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	symFile := filepath.Join(repoDir, "sym.go")
	if err := os.Symlink(outsideFile, symFile); err != nil {
		t.Fatal(err)
	}
	canon, err := safefs.CanonicalRoot(repoDir)
	if err != nil {
		t.Fatalf("CanonicalRoot failed: %v", err)
	}
	if _, err := safefs.ValidateWithinRoot(canon, symFile); err == nil {
		t.Fatal("expected symlink inside repo root to be rejected")
	}
}
