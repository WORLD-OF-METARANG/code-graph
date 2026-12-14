package linker

import (
	"testing"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

func TestRunCrossRepoPipelineTiers(t *testing.T) {
	symbols := []model.Symbol{
		{ID: "s1", RepoID: "shared-contracts", FilePath: "proto/auth.proto", Name: "CanonicalAuthBridgeService", Kind: "grpc_service", Language: "protobuf"},
		{ID: "s2", RepoID: "core-microservices", FilePath: "auth/server.go", Name: "RegisterCanonicalAuthBridgeServiceServer", Kind: "func", Language: "go"},
		{ID: "s3", RepoID: "token-psc", FilePath: "src/PSCToken.sol", Name: "PSCToken", Kind: "solidity_contract", Language: "solidity"},
		{ID: "s4", RepoID: "shared-sdk", FilePath: "src/contracts/abis.ts", Name: "PSCTokenAbi", Kind: "ts_export", Language: "typescript"},
	}

	edges := RunCrossRepoPipeline(symbols)
	if len(edges) != 2 {
		t.Fatalf("expected 2 cross-repo edges (Tier 1 gRPC + Tier 2 ABI), got %d: %+v", len(edges), edges)
	}
}
