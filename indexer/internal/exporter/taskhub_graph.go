package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

type topologyRepoEntry struct {
	Name            string `json:"name"`
	Layer           string `json:"layer"`
	ScienceBranch   string `json:"science_branch"`
	Description     string `json:"description"`
	MigrationStatus string `json:"migration_status"`
}

type topologyReposWrapper struct {
	Repositories []topologyRepoEntry `json:"repositories"`
}

type topologyEdgeEntry struct {
	Source           string `json:"source"`
	Target           string `json:"target"`
	RelationType     string `json:"relation_type"`
	ProtocolOrMedium string `json:"protocol_or_medium"`
}

type topologyEdgesDoc struct {
	Edges []topologyEdgeEntry `json:"edges"`
}

// MapDomainLayerToGraphLayer maps domain layers into ArchitectureGraphV2 canonical layers.
func MapDomainLayerToGraphLayer(repoName, domainLayer string) string {
	switch repoName {
	case ".github", "task-hub", "repo-topology", "ci-actions", "executive-specs", "shared-contracts", "shared-sdk":
		return "core"
	case "ai-mcp-server", "code-graph", "github-bale-router", "i18n-engine", "security-http3-api":
		return "edge"
	}
	dl := strings.ToLower(strings.TrimSpace(domainLayer))
	if dl == "core" || dl == "governance" {
		return "core"
	}
	if dl == "edge" {
		return "edge"
	}
	if dl == "external" {
		return "external"
	}
	return "repos"
}

// MapRelationToCycle maps repo-topology relation_type values into ArchitectureGraphV2 cycles.
func MapRelationToCycle(source, target, relationType string) string {
	if source == "i18n-engine" || target == "i18n-engine" {
		return "i18n"
	}
	if source == "ci-actions" || target == "ci-actions" || relationType == "uses_ci_workflow" {
		return "ci"
	}
	if source == "code-graph" || target == "code-graph" || source == "ai-mcp-server" || target == "ai-mcp-server" {
		return "ai-qa"
	}
	if source == "task-hub" || target == "task-hub" || relationType == "governs_or_tracks" {
		return "task"
	}
	return "runtime"
}

func formatLabel(slug string) string {
	if slug == ".github" {
		return ".github Governance"
	}
	parts := strings.Split(slug, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

// BuildGraphFromTopologyDir loads repos.json and edges.json from a repo-topology directory.
func BuildGraphFromTopologyDir(topologyDir string) ([]model.RepoNode, []model.RepoEdge, error) {
	reposBytes, err := os.ReadFile(filepath.Join(topologyDir, "repos.json")) // #nosec G304 -- trusted local repository path within CLI indexer root
	if err != nil {
		return nil, nil, fmt.Errorf("read repos.json: %w", err)
	}

	var entries []topologyRepoEntry
	if err := json.Unmarshal(reposBytes, &entries); err != nil {
		var wrapped topologyReposWrapper
		if wErr := json.Unmarshal(reposBytes, &wrapped); wErr != nil {
			return nil, nil, fmt.Errorf("parse repos.json: %w", err)
		}
		entries = wrapped.Repositories
	}

	validRepos := make(map[string]bool, len(entries))
	nodes := make([]model.RepoNode, 0, len(entries))
	for _, r := range entries {
		if r.Name == "" {
			continue
		}
		validRepos[r.Name] = true
		group := r.ScienceBranch
		if group == "" {
			group = r.Layer
		}
		role := r.Description
		if role == "" {
			role = fmt.Sprintf("WORLD-OF-METARANG/%s active repository", r.Name)
		}
		nodes = append(nodes, model.RepoNode{
			ID:    r.Name,
			Label: formatLabel(r.Name),
			Layer: MapDomainLayerToGraphLayer(r.Name, r.Layer),
			Group: group,
			Role:  role,
		})
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })

	edgesBytes, err := os.ReadFile(filepath.Join(topologyDir, "edges.json")) // #nosec G304 -- trusted local repository path within CLI indexer root
	if err != nil {
		return nil, nil, fmt.Errorf("read edges.json: %w", err)
	}
	var edgesDoc topologyEdgesDoc
	if err := json.Unmarshal(edgesBytes, &edgesDoc); err != nil {
		return nil, nil, fmt.Errorf("parse edges.json: %w", err)
	}

	seen := make(map[string]bool)
	edges := make([]model.RepoEdge, 0, len(edgesDoc.Edges))
	for _, e := range edgesDoc.Edges {
		if !validRepos[e.Source] || !validRepos[e.Target] || e.Source == e.Target {
			continue
		}
		cycle := MapRelationToCycle(e.Source, e.Target, e.RelationType)
		proto := e.ProtocolOrMedium
		if proto == "" {
			proto = e.RelationType
		}
		dedupKey := e.Source + "->" + e.Target + ":" + cycle + ":" + proto
		if seen[dedupKey] {
			continue
		}
		seen[dedupKey] = true
		edges = append(edges, model.RepoEdge{
			From:     e.Source,
			To:       e.Target,
			Cycle:    cycle,
			Protocol: proto,
		})
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		return edges[i].To < edges[j].To
	})

	return nodes, edges, nil
}

// WriteArchitectureGraphV2 emits JSON strictly matching task-hub/schema/architecture-graph.json.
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
	return os.WriteFile(outPath, raw, 0o600) // #nosec G304 -- trusted local repository path within CLI indexer root
}
