package exporter

import (
	"encoding/json"
	"os"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

// WriteArchitectureGraphV2 emits JSON strictly matching task-hub/schema/architecture-graph.json
func WriteArchitectureGraphV2(outPath string, nodes []model.RepoNode, edges []model.RepoEdge) error {
	payload := model.ArchitectureGraphV2{
		SchemaVersion: "2.0.0",
		Organization:  "WORLD-OF-METARANG",
		Nodes:         nodes,
		Edges:         edges,
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, raw, 0644)
}
