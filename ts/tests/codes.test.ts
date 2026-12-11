import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { codeLevel, codes } from "../src/codes.js";

// The single source of the codes is the Go package's codes.yaml; this checker
// keeps only the constants it reports, and this test holds them to it.
const yamlPath = fileURLToPath(new URL("../../go/pkg/custom/codes.yaml", import.meta.url));

interface Entry {
  code: string;
  name: string;
  retired: boolean;
}

/** readCodes line-scans codes.yaml: every "- code:" item with its name and retired flag. */
function readCodes(): Entry[] {
  const out: Entry[] = [];
  for (const line of readFileSync(yamlPath, "utf8").split("\n")) {
    let m = /^- code: (\S+)/.exec(line);
    if (m) {
      out.push({ code: m[1], name: "", retired: false });
      continue;
    }
    const cur = out[out.length - 1];
    if (!cur) continue;
    m = /^  name: (\S+)/.exec(line);
    if (m) cur.name = m[1];
    if (/^  retired: true/.test(line)) cur.retired = true;
  }
  return out;
}

describe("codes", () => {
  const entries = readCodes();

  it("reads codes.yaml", () => {
    expect(entries.length).toBeGreaterThan(10);
  });

  for (const [name, code] of Object.entries(codes)) {
    it(`${code} is ${name} in codes.yaml and not retired`, () => {
      const e = entries.find((x) => x.code === code);
      expect(e, code).toBeDefined();
      expect(e!.name).toBe(name);
      expect(e!.retired).toBe(false);
    });
  }

  it("emits no code the brief excludes", () => {
    const values = Object.values(codes);
    for (const c of ["TSP-003", "TSP-004", "TSV-002", "TSV-004", "TSV-005"]) {
      expect(values).not.toContain(c);
    }
  });

  it("gives the level of the kind letter", () => {
    expect(codeLevel("TSP-001")).toBe("check");
    expect(codeLevel("TSV-010")).toBe("check");
    expect(codeLevel("TSL-001")).toBe("lint");
  });
});
