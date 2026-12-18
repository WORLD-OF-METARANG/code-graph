package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanRepositoryConcurrentExtractsGoAndProto(t *testing.T) {
	tmp := t.TempDir()
	goSrc := "package demo\n// VerifyToken validates citizen JWT\nfunc VerifyToken() {}\ntype Session struct{}\n"
	protoSrc := "syntax = \"proto3\";\nservice DemoService {\n  rpc Ping(Req) returns (Res);\n}\n"

	if err := os.WriteFile(filepath.Join(tmp, "demo.go"), []byte(goSrc), 0600); err != nil { // #nosec G304 -- trusted local repository path within CLI indexer root
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "demo.proto"), []byte(protoSrc), 0600); err != nil { // #nosec G304 -- trusted local repository path within CLI indexer root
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
