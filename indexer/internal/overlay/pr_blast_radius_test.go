package overlay

import (
	"reflect"
	"testing"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

func TestComputeEphemeralOverlayMultiHopAndPeerLocks(t *testing.T) {
	edges := []model.Edge{
		{
			SourceID:     "sym_core_auth",
			TargetID:     "sym_proto_auth",
			SourceRepo:   "core-microservices",
			TargetRepo:   "shared-contracts",
			SourceFile:   "services/auth/server.go",
			TargetFile:   "proto/canonical/v1/auth_bridge.proto",
			RelationType: "implements_or_calls_proto",
			Tier:         1,
			Confidence:   0.95,
		},
		{
			SourceID:     "sym_mcp_verify",
			TargetID:     "sym_core_auth",
			SourceRepo:   "ai-mcp-server",
			TargetRepo:   "core-microservices",
			SourceFile:   "src/middleware/auth.ts",
			TargetFile:   "services/auth/server.go",
			RelationType: "calls_service",
			Tier:         3,
			Confidence:   0.9,
		},
	}

	report := ComputeEphemeralOverlayWithPeers(
		"shared-contracts",
		[]string{"proto/canonical/v1/auth_bridge.proto"},
		edges,
		[]string{"shared-sdk", "world-3d-server"},
		3,
	)

	wantRepos := []string{"ai-mcp-server", "core-microservices", "shared-sdk", "world-3d-server"}
	if !reflect.DeepEqual(report.ImpactedRepos, wantRepos) {
		t.Fatalf("ImpactedRepos mismatch: got %v, want %v", report.ImpactedRepos, wantRepos)
	}
	if !report.RequiresPeerLocks || len(report.BreakingChanges) != 1 {
		t.Fatalf("expected breaking change peer lock, got %+v", report)
	}
}
