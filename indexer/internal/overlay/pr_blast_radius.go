package overlay

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

type PRImpactReport struct {
	Repo              string   `json:"repo"`
	ChangedFiles      []string `json:"changed_files"`
	ImpactedRepos     []string `json:"impacted_repos"`
	ImpactedSymbols   []string `json:"impacted_symbols"`
	BreakingChanges   []string `json:"breaking_changes"`
	MaxHopsAnalyzed   int      `json:"max_hops_analyzed"`
	RequiresPeerLocks bool     `json:"requires_peer_locks"`
}

var sensitiveContractExts = []string{".proto", ".abi.json", ".abi", ".sol", "wrangler.toml", "openapi.yaml", "openapi.json"}

// ComputeEphemeralOverlay computes PR blast radius strictly in-memory (zero D1 writes, zero external write secrets).
func ComputeEphemeralOverlay(repo string, changedFiles []string, baseEdges []model.Edge) PRImpactReport {
	return ComputeEphemeralOverlayWithPeers(repo, changedFiles, baseEdges, nil, 3)
}

// ComputeEphemeralOverlayWithPeers performs multi-hop reverse BFS over symbol/file edges plus DNA atomic_lock_peers.
func ComputeEphemeralOverlayWithPeers(
	repo string,
	changedFiles []string,
	baseEdges []model.Edge,
	dnaAtomicPeers []string,
	maxHops int,
) PRImpactReport {
	if maxHops <= 0 {
		maxHops = 2
	}
	normFiles := make([]string, 0, len(changedFiles))
	changedSet := make(map[string]bool, len(changedFiles))
	var breaking []string

	for _, f := range changedFiles {
		clean := filepath.ToSlash(strings.TrimSpace(f))
		if clean == "" {
			continue
		}
		normFiles = append(normFiles, clean)
		changedSet[clean] = true
		lower := strings.ToLower(clean)
		for _, ext := range sensitiveContractExts {
			if strings.HasSuffix(lower, ext) || strings.Contains(lower, "/migrations/") {
				breaking = append(breaking, clean)
				break
			}
		}
	}

	// Build reverse adjacency over TargetFile / TargetID
	type hopNode struct {
		repo string
		file string
		id   string
	}
	impactedRepoSet := make(map[string]bool)
	impactedSymSet := make(map[string]bool)

	frontier := make([]hopNode, 0, len(normFiles))
	for _, cf := range normFiles {
		frontier = append(frontier, hopNode{repo: repo, file: cf})
	}

	visitedEdge := make(map[int]bool)
	for hop := 1; hop <= maxHops && len(frontier) > 0; hop++ {
		var next []hopNode
		for _, cur := range frontier {
			for idx, e := range baseEdges {
				if visitedEdge[idx] {
					continue
				}
				targetMatches := (e.TargetRepo == cur.repo && cur.file != "" && e.TargetFile == cur.file) ||
					(cur.id != "" && e.TargetID == cur.id)
				if targetMatches {
					visitedEdge[idx] = true
					if e.SourceRepo != "" && e.SourceRepo != repo {
						impactedRepoSet[e.SourceRepo] = true
					}
					if e.SourceID != "" {
						impactedSymSet[e.SourceID] = true
					}
					next = append(next, hopNode{repo: e.SourceRepo, file: e.SourceFile, id: e.SourceID})
				}
			}
		}
		frontier = next
	}

	// Merge DNA atomic_lock_peers whenever breaking contract paths are touched
	if len(breaking) > 0 {
		for _, p := range dnaAtomicPeers {
			if p != "" && p != repo {
				impactedRepoSet[p] = true
			}
		}
	}

	impactedRepos := make([]string, 0, len(impactedRepoSet))
	for r := range impactedRepoSet {
		impactedRepos = append(impactedRepos, r)
	}
	sort.Strings(impactedRepos)

	impactedSyms := make([]string, 0, len(impactedSymSet))
	for s := range impactedSymSet {
		impactedSyms = append(impactedSyms, s)
	}
	sort.Strings(impactedSyms)
	sort.Strings(breaking)

	return PRImpactReport{
		Repo:              repo,
		ChangedFiles:      normFiles,
		ImpactedRepos:     impactedRepos,
		ImpactedSymbols:   impactedSyms,
		BreakingChanges:   breaking,
		MaxHopsAnalyzed:   maxHops,
		RequiresPeerLocks: len(breaking) > 0 && len(impactedRepos) > 0,
	}
}
