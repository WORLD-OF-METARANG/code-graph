package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/exporter"
	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/linker"
	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/overlay"
	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/scanner"
)

type dnaGuardDoc struct {
	PreMergeGuards struct {
		AtomicLockPeers []string `json:"atomic_lock_peers"`
	} `json:"pre_merge_refactor_guards"`
}

func defaultSeedGraph() ([]model.RepoNode, []model.RepoEdge) {
	nodes := []model.RepoNode{
		{ID: "core-microservices", Label: "Core Microservices", Layer: "repos", Group: "Backend & GIS", Role: "Go + gRPC core backend services"},
		{ID: "shared-contracts", Label: "Shared Contracts", Layer: "core", Group: "Core Cortex", Role: "Unified Protobuf, OpenAPI 3.1 & Arbitrum ABIs"},
		{ID: "shared-sdk", Label: "Shared SDK", Layer: "core", Group: "Core Cortex", Role: "Typed Web3 (viem + wagmi v2) & Time-Tunnel OAuth 2.1 SDK"},
		{ID: "app-reactjs", Label: "App ReactJS", Layer: "repos", Group: "Frontend", Role: "TypeScript frontend consuming shared-sdk"},
		{ID: "code-graph", Label: "Code Graph", Layer: "edge", Group: "AI & MCP", Role: "Serverless AST knowledge graph & D1 FTS5 CodeGraphRPC"},
		{ID: "ai-mcp-server", Label: "AI MCP Server", Layer: "edge", Group: "AI & MCP", Role: "Dual-endpoint (/mcp & /mcp/dev) Cloudflare Edge Gateway"},
	}
	edges := []model.RepoEdge{
		{From: "core-microservices", To: "shared-contracts", Cycle: "runtime", Protocol: "gRPC/Protobuf"},
		{From: "shared-sdk", To: "shared-contracts", Cycle: "runtime", Protocol: "Typed ABI & Auth Bridge"},
		{From: "app-reactjs", To: "shared-sdk", Cycle: "runtime", Protocol: "viem + wagmi v2"},
		{From: "ai-mcp-server", To: "code-graph", Cycle: "ai-qa", Protocol: "CodeGraphRPC"},
	}
	return nodes, edges
}

func main() {
	mode := flag.String("mode", "export", "Execution mode: incremental | full | pr-overlay | export")
	repo := flag.String("repo", "code-graph", "Target repository slug")
	root := flag.String("root", ".", "Repository filesystem root to scan")
	changed := flag.String("changed-files", "", "Comma-separated changed file paths for pr-overlay mode")
	dnaPath := flag.String("dna", "metarang.dna.json", "Optional path to metarang.dna.json for atomic peer locks")
	topologyDir := flag.String("topology-dir", "", "Optional path to repo-topology/topology directory for 39-repo graph export")
	out := flag.String("out", "architecture-graph.json", "Output file path")
	flag.Parse()

	switch *mode {
	case "export":
		var (
			nodes []model.RepoNode
			edges []model.RepoEdge
			err   error
		)
		if strings.TrimSpace(*topologyDir) != "" {
			nodes, edges, err = exporter.BuildGraphFromTopologyDir(*topologyDir)
			if err != nil {
				fmt.Fprintf(os.Stderr, "topology load failed: %v\n", err)
				os.Exit(1)
			}
		} else {
			nodes, edges = defaultSeedGraph()
		}
		if err := exporter.WriteArchitectureGraphV2(*out, nodes, edges); err != nil {
			fmt.Fprintf(os.Stderr, "export failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[code-graph] Exported ArchitectureGraphV2 (%d nodes, %d edges) -> %s\n", len(nodes), len(edges), *out)

	case "incremental", "full":
		syms, err := scanner.ScanRepositoryConcurrent(*repo, *root, 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "scan failed: %v\n", err)
			os.Exit(1)
		}
		edges := linker.RunCrossRepoPipeline(syms)
		payload := map[string]any{
			"mode":          *mode,
			"repo":          *repo,
			"symbols_count": len(syms),
			"edges_count":   len(edges),
			"symbols":       syms,
			"edges":         edges,
		}
		raw, _ := json.MarshalIndent(payload, "", "  ")
		if *out != "" && *out != "-" {
			if err := os.WriteFile(*out, raw, 0600); err != nil { // #nosec G304 -- trusted local repository path within CLI indexer root
				fmt.Fprintf(os.Stderr, "write failed: %v\n", err)
				os.Exit(1)
			}
		}
		fmt.Printf("[code-graph] %s index complete for %s: %d symbols, %d cross-edges\n", *mode, *repo, len(syms), len(edges))

	case "pr-overlay":
		var files []string
		for _, item := range strings.Split(*changed, ",") {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				files = append(files, trimmed)
			}
		}
		var peers []string
		if rawDNA, err := os.ReadFile(*dnaPath); err == nil { // #nosec G304 -- trusted local repository path within CLI indexer root
			var doc dnaGuardDoc
			if json.Unmarshal(rawDNA, &doc) == nil {
				peers = doc.PreMergeGuards.AtomicLockPeers
			}
		}
		syms, _ := scanner.ScanRepositoryConcurrent(*repo, *root, 0)
		edges := linker.RunCrossRepoPipeline(syms)
		report := overlay.ComputeEphemeralOverlayWithPeers(*repo, files, edges, peers, 3)
		raw, _ := json.MarshalIndent(report, "", "  ")
		if *out != "" && *out != "-" && *out != "architecture-graph.json" {
			_ = os.WriteFile(*out, raw, 0600) // #nosec G304 -- trusted local repository path within CLI indexer root
		}
		fmt.Println(string(raw))

	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", *mode)
		os.Exit(1)
	}
}
