// The ratchet on the size figures (docs/quality.md): node --test tools/quality
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(new URL("./report.mjs", import.meta.url));

function reportWith(excess, offenders) {
  const shape = { function_lines: { limit: 200, total_excess: excess, offenders } };
  return {
    figures: { "go.shape.function_lines": { value: excess, better: "lower" } },
    go: { shape },
    web: { shape: {} },
  };
}

function compare(base, cur) {
  const dir = mkdtempSync(join(tmpdir(), "quality-"));
  writeFileSync(join(dir, "base.json"), JSON.stringify(base));
  writeFileSync(join(dir, "cur.json"), JSON.stringify(cur));
  return spawnSync("node", [script, "compare", join(dir, "base.json"), join(dir, "cur.json")], { encoding: "utf8" });
}

const offender = { file: "internal/a/a.go", line: 3, name: "long", value: 250, excess: 50 };

test("a size figure worse than the baseline fails the gate and names the new offender", () => {
  const r = compare(reportWith(50, [offender]), reportWith(80, [offender, { ...offender, name: "longer", excess: 30 }]));
  assert.equal(r.status, 1);
  assert.match(r.stderr, /go\.shape\.function_lines: 80, baseline 50/);
  assert.match(r.stderr, /go\.shape\.function_lines\.offenders: internal\/a\/a\.go longer/);
});

test("splitting an offender lowers its figure and passes", () => {
  const r = compare(reportWith(50, [offender]), reportWith(0, []));
  assert.equal(r.status, 0);
});

test("a figure equal to the baseline passes", () => {
  assert.equal(compare(reportWith(50, [offender]), reportWith(50, [offender])).status, 0);
});
