import { describe, it, expect } from "vitest";
import fs from "node:fs";
import path from "node:path";

const ROOT = path.resolve(import.meta.dirname, "..", "..");

describe("SEC-CG-02: Workflow Security & Syntax Invariants", () => {
  it("metarang-core.yml fixes secret expression syntax, queues ai-spec-gate after security-gate, and wires arbitration-gate", () => {
    const content = fs.readFileSync(
      path.join(ROOT, ".github", "workflows", "metarang-core.yml"),
      "utf8"
    );
    expect(content).not.toMatch(/(?<!\{)\$\{\s*secrets\./);
    expect(content).not.toContain("\r\n");
    expect(content).toContain("needs: [governance, security-gate]");
    expect(content).toContain("reusable-arbitration-gate.yml@v2");
    expect(content.match(/\$\{\{\s*secrets\.GEMINI_API_KEY\s*\}\}/g)?.length).toBe(2);
  });

  it("deploy-worker.yml declares least-privilege permissions and avoids invalid secrets.* in step if:", () => {
    const content = fs.readFileSync(
      path.join(ROOT, ".github", "workflows", "deploy-worker.yml"),
      "utf8"
    );
    expect(content).not.toContain("\r\n");
    expect(content).toMatch(/^permissions:\s*\{\s*\}/m);
    expect(content).toMatch(/^\s+permissions:\s*\n\s+contents:\s*read/m);
    expect(content).not.toMatch(/^\s*if:.*secrets\./m);
    expect(content).toContain('if [ -z "${CF_API_TOKEN:-}" ]');
    expect(content).toContain('grep -q "REPLACE_WITH_" wrangler.toml');
  });
});
