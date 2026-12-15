import { describe, expect, it } from "vitest";
import { exportArchitectureGraph, getRepoTopologyImpact } from "../src/graph/d1Queries.js";

function createMockD1(handler: (sql: string, args: unknown[]) => Record<string, unknown>[]) {
  return {
    prepare(sql: string) {
      let boundArgs: unknown[] = [];
      const stmt = {
        bind(...args: unknown[]) {
          boundArgs = args;
          return stmt;
        },
        async all<T>() {
          return { results: handler(sql, boundArgs) as T[] };
        },
      };
      return stmt;
    },
  } as unknown as D1Database;
}

describe("39-Repository D1 Topology Federation", () => {
  it("merges symbol edges and repo_topology_edges via UNION in exportArchitectureGraph", async () => {
    const db = createMockD1((sql) => {
      if (sql.includes("FROM repos")) {
        return [
          { id: "shared-contracts", label: "Shared Contracts", layer: "core", group_name: "Core Cortex", role: "Canonical contracts" },
          { id: "shared-sdk", label: "Shared SDK", layer: "core", group_name: "Core Cortex", role: "Typed SDK" },
        ];
      }
      if (sql.includes("repo_topology_edges")) {
        return [
          { from_id: "shared-sdk", to_id: "shared-contracts", cycle: "runtime", protocol: "Protobuf/OpenAPI/ABI" },
        ];
      }
      return [];
    });

    const graph = await exportArchitectureGraph(db);
    expect(graph.schema_version).toBe("2.0.0");
    expect(graph.organization).toBe("WORLD-OF-METARANG");
    expect(graph.nodes).toHaveLength(2);
    expect(graph.edges).toEqual([
      { from: "shared-sdk", to: "shared-contracts", cycle: "runtime", protocol: "Protobuf/OpenAPI/ABI" },
    ]);
  });

  it("computes bounded repo-level blast radius from repo_topology_edges", async () => {
    const db = createMockD1((_sql, args) => {
      expect(args[0]).toBe("shared-contracts");
      expect(args[1]).toBe(3);
      return [
        { repo_id: "shared-sdk", min_depth: 1, relation_type: "shares_types", cycle: "runtime" },
        { repo_id: "app-reactjs", min_depth: 2, relation_type: "embeds_or_integrates", cycle: "runtime" },
      ];
    });

    const impact = await getRepoTopologyImpact(db, "shared-contracts", 3);
    expect(impact.seed_repo).toBe("shared-contracts");
    expect(impact.hops).toBe(3);
    expect(impact.impacted_repos).toHaveLength(2);
    expect(impact.impacted_repos[0].repo).toBe("shared-sdk");
  });
});
