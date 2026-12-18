package exporter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

func TestBuildGraphFromTopologyDirAndExport(t *testing.T) {
	tmp := t.TempDir()

	reposJSON := `[
  {"name": ".github", "layer": "governance", "science_branch": "governance-task-ledger", "description": "Org governance", "migration_status": "active"},
  {"name": "code-graph", "layer": "edge", "science_branch": "ai-data-intelligence", "description": "AST knowledge graph", "migration_status": "active"},
  {"name": "app-reactjs", "layer": "frontend", "science_branch": "frontend-engineering", "description": "React frontend", "migration_status": "active"},
  {"name": "shared-sdk", "layer": "core", "science_branch": "frontend-engineering", "description": "Typed SDK", "migration_status": "active"}
]`
	edgesJSON := `{
  "version": "2.2.0",
  "updated_at": "2026-12-15T00:00:00Z",
  "edges": [
    {"id": "edge_1", "source": "app-reactjs", "target": "shared-sdk", "relation_type": "embeds_or_integrates", "protocol_or_medium": "TypeScript SDK", "evidence": ["package.json"], "updated_at": "2026-12-15T00:00:00Z"},
    {"id": "edge_2", "source": ".github", "target": "code-graph", "relation_type": "governs_or_tracks", "protocol_or_medium": "Governance", "evidence": ["AGENTS.md"], "updated_at": "2026-12-15T00:00:00Z"}
  ]
}`

	if err := os.WriteFile(filepath.Join(tmp, "repos.json"), []byte(reposJSON), 0600); err != nil { // #nosec G304 -- trusted local repository path within CLI indexer root
		t.Fatalf("write repos.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "edges.json"), []byte(edgesJSON), 0600); err != nil { // #nosec G304 -- trusted local repository path within CLI indexer root
		t.Fatalf("write edges.json: %v", err)
	}

	nodes, edges, err := BuildGraphFromTopologyDir(tmp)
	if err != nil {
		t.Fatalf("BuildGraphFromTopologyDir failed: %v", err)
	}
	if len(nodes) != 4 {
		t.Fatalf("expected 4 nodes, got %d", len(nodes))
	}
	if len(edges) != 2 {
		t.Fatalf("expected 2 edges, got %d", len(edges))
	}

	layerByID := make(map[string]string)
	for _, n := range nodes {
		layerByID[n.ID] = n.Layer
	}
	if layerByID[".github"] != "core" || layerByID["code-graph"] != "edge" || layerByID["app-reactjs"] != "repos" {
		t.Fatalf("unexpected layer mapping: %+v", layerByID)
	}

	outFile := filepath.Join(tmp, "arch.json")
	if err := WriteArchitectureGraphV2(outFile, nodes, edges); err != nil {
		t.Fatalf("WriteArchitectureGraphV2 failed: %v", err)
	}
	raw, err := os.ReadFile(outFile) // #nosec G304 -- trusted local repository path within CLI indexer root
	if err != nil {
		t.Fatalf("read exported file: %v", err)
	}
	var parsed model.ArchitectureGraphV2
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal exported JSON: %v", err)
	}
	if parsed.SchemaVersion != "2.0.0" || parsed.Organization != "WORLD-OF-METARANG" {
		t.Fatalf("unexpected header metadata: %+v", parsed)
	}
}
