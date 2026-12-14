package linker

import (
	"strings"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

// RunCrossRepoPipeline resolves cross-repository contract & symbol dependencies in strict priority order:
// Tier 1: gRPC / Protobuf contracts (shared-contracts <-> Go/C# implementations)
// Tier 2: Solidity ABIs (contracts-* / shared-contracts <-> TypeScript shared-sdk / frontends)
// Tier 3: REST / OpenAPI service handlers
// Tier 4: Cross-repo SDK & package exports
func RunCrossRepoPipeline(symbols []model.Symbol) []model.Edge {
	var edges []model.Edge
	protoServices := make(map[string][]model.Symbol)
	solContracts := make(map[string][]model.Symbol)
	sdkExports := make(map[string][]model.Symbol)

	for _, s := range symbols {
		switch s.Kind {
		case "grpc_service":
			protoServices[s.Name] = append(protoServices[s.Name], s)
		case "solidity_contract":
			solContracts[s.Name] = append(solContracts[s.Name], s)
		case "ts_export":
			if s.RepoID == "shared-sdk" || s.RepoID == "code-graph" {
				sdkExports[s.Name] = append(sdkExports[s.Name], s)
			}
		}
	}

	seen := make(map[string]bool)
	addEdge := func(src, dst model.Symbol, rel string, tier int, conf float64) {
		if src.RepoID == dst.RepoID && src.ID == dst.ID {
			return
		}
		key := src.ID + "->" + dst.ID + ":" + rel
		if seen[key] {
			return
		}
		seen[key] = true
		edges = append(edges, model.Edge{
			SourceID:     src.ID,
			TargetID:     dst.ID,
			SourceRepo:   src.RepoID,
			TargetRepo:   dst.RepoID,
			SourceFile:   src.FilePath,
			TargetFile:   dst.FilePath,
			RelationType: rel,
			Tier:         tier,
			Confidence:   conf,
		})
	}

	for _, sym := range symbols {
		// Tier 1: Go server/client symbols matching canonical gRPC service contracts
		if sym.Language == "go" {
			for svcName, defs := range protoServices {
				if sym.Name == svcName || strings.HasPrefix(sym.Name, svcName+"Server") || strings.HasPrefix(sym.Name, "Register"+svcName) || strings.HasPrefix(sym.Name, "New"+svcName+"Client") {
					for _, def := range defs {
						if sym.RepoID != def.RepoID {
							addEdge(sym, def, "implements_or_calls_proto", 1, 0.95)
						}
					}
				}
			}
		}

		// Tier 2: TypeScript ABI bindings (e.g. PSCTokenAbi) matching Solidity contracts (e.g. PSCToken)
		if sym.Language == "typescript" && strings.HasSuffix(sym.Name, "Abi") {
			contractBase := strings.TrimSuffix(sym.Name, "Abi")
			if defs, ok := solContracts[contractBase]; ok {
				for _, def := range defs {
					addEdge(sym, def, "consumes_abi", 2, 0.98)
				}
			}
		}

		// Tier 3 & 4: Cross-repo RPC / SDK symbol bridges
		if sym.Language == "typescript" && sym.RepoID != "shared-sdk" {
			if defs, ok := sdkExports[sym.Name]; ok {
				for _, def := range defs {
					if sym.RepoID != def.RepoID {
						addEdge(sym, def, "imports_shared_symbol", 4, 0.85)
					}
				}
			}
		}
	}

	return edges
}
