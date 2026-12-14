import { describe, it, expect } from "vitest";
import { enforceContextLimits } from "../src/graph/contextGovernor.js";

describe("Context Governance", () => {
  it("defaults to 2 hops and caps at 4 hops with max 40 nodes", () => {
    expect(enforceContextLimits(undefined)).toEqual({ hops: 2, maxNodes: 40 });
    expect(enforceContextLimits(99)).toEqual({ hops: 4, maxNodes: 40 });
    expect(enforceContextLimits(0)).toEqual({ hops: 1, maxNodes: 40 });
  });
});
