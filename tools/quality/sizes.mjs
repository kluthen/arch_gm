// make quality's size budget (v0.6 design §5.1; docs/quality.md), Node
// alone, no package:
//   node tools/quality/sizes.mjs <package-sizes.txt> <shape.json> <eslint.json>
// prints the size table and what the plan changed since the merge base with
// main, and fails, naming each fault, when a package, a folder of web/ or
// sim.Game is over its plan, or code goes round the measures.
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { cmp, generated, readJSON, rel, tracked } from "./files.mjs";

// The size budget (v0.6 design §5.1): each Go package and each folder of
// web/ is held to its planned functions and lines at the current cut, plus a
// margin, and sim.Game to its planned figures without one. shape and ESLint
// (size/measure) measure; tools/quality/package-sizes.txt holds the plan.
// Outside the ratchet: no baseline holds these figures and QUALITY_ALLOW
// does not reach them.
const GAME_FIGURES = ["own_methods", "fields", "fields_opened", "view_methods", "handed_the_game", "holder_methods"];
const margin = { functions: (n) => Math.max(2, Math.floor((n * 2) / 100)), lines: (n) => Math.max(60, Math.floor((n * 3) / 100)) };
// What under web/ is not code. Any other committed file there, tests apart,
// must be measured, whatever its extension.
const WEB_NOT_CODE = /\.json$|^web\/(\.npmrc|\.prettierignore|\.prettierrc|go\.mod|index\.html|src\/styles\.css)$/;
const WEB_GENERATED = "web/src/api/types.gen.ts";
// The generated Go files the measures may skip, by path: none is committed.
const GENERATED_GO = [];

// The limits file: the two current cuts, then a table per section, one row a
// name and one cell a cut: a value, "." for unchanged, "-" for none yet.
// Each row is resolved to its value at every cut (cells) and at its side's
// current cut (planned), null for none.
function readLimits(text) {
  const current = {};
  const tables = { game: new Map(), go: new Map(), web: new Map() };
  let section, cuts;
  text.split("\n").forEach((line, i) => {
    const fail = (why) => {
      throw new Error(`package-sizes line ${i + 1}: ${why}`);
    };
    const f = line.replace(/#.*/, "").trim().split(/\s+/);
    if (f[0] === "") return;
    if (f[0] === "current") {
      if (!["go", "web"].includes(f[1]) || f.length !== 3 || f[1] in current) fail("want one `current go|web <cut>` each");
      current[f[1]] = f[2];
    } else if (/^\[\w+\]$/.test(f[0])) {
      section = f[0].slice(1, -1);
      if (!(section in tables)) fail(`unknown table ${f[0]}`);
      cuts = undefined;
    } else if (f[0] === "cut") {
      cuts = f.slice(1);
    } else {
      if (!section || !cuts) fail("a row before its table and its `cut` line");
      const [name, ...cells] = f;
      if (cells.length !== cuts.length) fail(`${name}: ${cells.length} cells for ${cuts.length} cuts`);
      if (tables[section].has(name)) fail(`${name} has two rows`);
      const side = section === "web" ? "web" : "go";
      const at = cuts.indexOf(current[side]);
      if (at < 0) fail(`the current ${side} cut ${current[side]} is not a column`);
      let value = null;
      const values = cells.map((c) => {
        const shape = section === "game" ? /^\d+$/ : /^\d+\/\d+$/;
        if (c === "-" && value === null) return value;
        if (c === "." && value !== null) return value;
        if (!shape.test(c)) fail(`${name}: cell ${c}`);
        const [functions, lines] = c.split("/").map(Number);
        value = section === "game" ? functions : { functions, lines };
        return value;
      });
      tables[section].set(name, { planned: values[at], cells: new Map(cuts.map((c, n) => [c, values[n]])) });
    }
  });
  return { current, tables };
}

// A cell's figures by name.
const figuresOf = (v) => (v === null ? {} : typeof v === "number" ? { figure: v } : v);

// A row's figures raised, each with the cuts it is raised at; a cut the old
// row lacks is held to its last.
function raised(label, old, now) {
  const last = [...old.cells.values()].at(-1);
  const changes = new Map();
  for (const [cut, value] of now.cells) {
    const was = figuresOf(old.cells.has(cut) ? old.cells.get(cut) : last);
    for (const [k, n] of Object.entries(figuresOf(value))) {
      if (n <= was[k]) continue;
      const change = `raised: ${label} ${k} ${was[k] ?? "none"} -> ${n}`;
      changes.set(change, [...(changes.get(change) ?? []), cut]);
    }
  }
  return [...changes].map(([change, cuts]) => `${change} at cut ${cuts.join(", ")}`);
}

// What a plan changed that the owner is to hear of (spec D701): a figure
// raised, a row added or removed, a current line moved. Lowering is not one.
function planChanges(before, after) {
  const changes = [];
  for (const side of ["go", "web"])
    if (before.current[side] !== after.current[side])
      changes.push(`current ${side} moved: ${before.current[side]} -> ${after.current[side]}`);
  for (const [section, now] of Object.entries(after.tables)) {
    const old = before.tables[section];
    for (const name of old.keys()) if (!now.has(name)) changes.push(`row removed: [${section}] ${name}`);
    for (const [name, row] of now)
      if (!old.has(name)) changes.push(`row added: [${section}] ${name}`);
      else changes.push(...raised(`[${section}] ${name}`, old.get(name), row));
  }
  return changes;
}

const git = (...args) => execFileSync("git", args, { encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] }).trim();

// Prints the plan's changes since the merge base with main. It never fails
// the gate: it cannot know who approved.
function announce(limitsPath, plan) {
  let base, before;
  try {
    base = git("merge-base", "main", "HEAD");
  } catch {
    console.log("quality: no main to compare the plan with: what it raises is not announced");
    return;
  }
  const since = `since the merge base with main (${base.slice(0, 8)})`;
  try {
    before = readLimits(git("show", `${base}:./${rel(resolve(limitsPath))}`));
  } catch (e) {
    console.log(`quality: no plan to compare with ${since}: ${e.message.split("\n")[0]}`);
    return;
  }
  const changes = planChanges(before, plan);
  if (changes.length === 0) {
    console.log(`quality: the plan has nothing raised, no row added or removed and no current line moved ${since}`);
    return;
  }
  console.log(`quality: the plan changed ${since}; a raised figure or an added row is the owner's decision:`);
  for (const c of changes) console.log(`  ${c}`);
}

// Every committed file, and every one not yet added nor ignored.
const committed = (pattern) => tracked(["--cached", "--others", "--exclude-standard", "--", pattern]);

// The Go packages measured, and a failure for each Go file no measure saw
// or marked as generated without being listed.
function goSizes(shape, failures) {
  const { roots, files, packages } = shape.sizes;
  const seen = new Set(files);
  for (const f of committed("*.go")) {
    if (generated(f) && !GENERATED_GO.includes(f))
      failures.push(`${f}: marked "Code generated", so not counted, and not in GENERATED_GO (tools/quality/sizes.mjs)`);
    if (!roots.some((r) => f.startsWith(`${r}/`))) failures.push(`${f}: a Go file outside ${roots.join(", ")}`);
    else if (!f.endsWith("_test.go") && !/(^|\/)testdata\//.test(f) && !seen.has(f))
      failures.push(`${f}: a Go file shape did not measure`);
  }
  return new Map(packages.map((p) => [p.dir.replace(/^internal\//, ""), p]));
}

// The folders of web/, from what ESLint measured, and a failure for each
// code file it did not, each import it reports and each of its reports an
// ESLint comment suppressed.
function webSizes(eslint, failures) {
  const measured = new Map();
  for (const f of eslint) {
    const file = rel(f.filePath);
    for (const m of (f.suppressedMessages ?? []).filter((m) => m.ruleId === "size/measure"))
      failures.push(`${file}:${m.line}: size/measure suppressed by an ESLint comment: ${m.message}`);
    for (const m of f.messages.filter((m) => m.ruleId === "size/measure")) {
      const c = /^functions (\d+), lines (\d+)$/.exec(m.message);
      if (c) measured.set(file, { functions: Number(c[1]), lines: Number(c[2]) });
      else failures.push(`${file}:${m.line}: ${m.message}`);
    }
  }
  const folders = new Map();
  for (const file of committed("web")) {
    if (file.startsWith("web/tests/") || file === WEB_GENERATED || WEB_NOT_CODE.test(file)) continue;
    const size = measured.get(file);
    if (!size) {
      failures.push(`${file}: a code file ESLint did not measure (size/measure)`);
      continue;
    }
    const slash = file.lastIndexOf("/");
    const name = file.slice("web/".length, slash) || ".";
    const d = folders.get(name) ?? { functions: 0, lines: 0, most: 0 };
    d.functions += size.functions;
    d.lines += size.lines;
    if (size.lines > d.most) {
      d.most = size.lines;
      d.largest = `${file.slice(slash + 1)}, ${size.lines} lines`;
    }
    folders.set(name, d);
  }
  return folders;
}

// sim.Game's figures against their plan, without margin.
function gameRows(plan, game, failures) {
  for (const k of plan.keys()) if (!GAME_FIGURES.includes(k)) failures.push(`sim.Game: unknown figure ${k} in the file`);
  const rows = GAME_FIGURES.map((k) => {
    const [value, planned] = [game[k], plan.get(k)?.planned ?? null];
    if (planned === null) failures.push(`sim.Game ${k}: ${value}, and no planned figure`);
    else if (value > planned) failures.push(`sim.Game ${k}: ${value}, over its plan ${planned} (no margin)`);
    return { name: `sim.Game ${k}`, value, planned };
  });
  const others = game.other_embedded;
  for (const m of others) failures.push(`sim.Game gets ${m} by embedding something other than a read-only view`);
  rows.push({ name: "sim.Game other embedded methods", value: others.length, planned: 0 });
  return rows;
}

// The packages or folders against their rows: over the margin, a package
// without a row and a row without a package all fail.
function sizeRows(side, plan, measured, failures) {
  const rows = [];
  for (const [name, m] of measured) {
    const planned = plan.get(name)?.planned ?? null;
    if (!planned) failures.push(`${side} ${name}: ${m.functions} functions, ${m.lines} lines, and no row in the file`);
    let status = "";
    for (const k of ["functions", "lines"]) {
      if (!planned || m[k] <= planned[k]) continue;
      status = status || "over";
      const most = planned[k] + margin[k](planned[k]);
      if (m[k] > most) {
        status = "FAIL";
        failures.push(`${side} ${name}: ${m[k]} ${k}, over its plan ${planned[k]} and its margin (at most ${most})`);
      }
    }
    rows.push({ name, m, planned, status: planned ? status : "FAIL" });
  }
  for (const [name, { planned }] of plan)
    if (planned && !measured.has(name)) failures.push(`${side} ${name}: a row in the file and no such ${side === "go" ? "package" : "folder"}`);
  const excess = (r) => (r.planned ? Math.max(r.m.functions - r.planned.functions, 0) + Math.max(r.m.lines - r.planned.lines, 0) : 0);
  const rank = (r) => ["FAIL", "over", ""].indexOf(r.status);
  return rows.sort((a, b) => rank(a) - rank(b) || excess(b) - excess(a) || cmp(a.name, b.name));
}

const signed = (n) => (n > 0 ? `+${n}` : `${n}`);
const printLine = (name, cells, note) =>
  console.log(`  ${name.padEnd(36)}${cells.map((c) => String(c).padStart(7)).join("")}  ${note}`.trimEnd());

function printSizes(side, rows) {
  printLine(side, ["funcs", "plan", "diff", "lines", "plan", "diff"], "largest type or file");
  const cells = (v, p) => [v, p ?? "-", p === undefined ? "-" : signed(v - p)];
  const total = { m: { functions: 0, lines: 0 }, planned: { functions: 0, lines: 0 } };
  for (const r of rows) {
    printLine(r.name, [...cells(r.m.functions, r.planned?.functions), ...cells(r.m.lines, r.planned?.lines)],
      `${r.status && `[${r.status}] `}${r.m.largest ?? ""}`);
    for (const k of ["functions", "lines"]) {
      total.m[k] += r.m[k];
      total.planned[k] += r.planned?.[k] ?? 0;
    }
  }
  printLine("all", [...cells(total.m.functions, total.planned.functions), ...cells(total.m.lines, total.planned.lines)], "");
}

// Prints the table, sim.Game first, then those over plan at the top of each
// side, and fails naming each fault.
function sizes(limitsPath, shapePath, eslintPath) {
  const limits = readLimits(readFileSync(limitsPath, "utf8"));
  const plan = limits.tables;
  const shape = readJSON(shapePath);
  if (!shape.sizes?.packages?.length || !shape.sizes.game) throw new Error("shape.json holds no sizes (shape -game)");
  const failures = [];
  const game = gameRows(plan.game, shape.sizes.game, failures);
  const go = sizeRows("go", plan.go, goSizes(shape, failures), failures);
  const web = sizeRows("web", plan.web, webSizes(readJSON(eslintPath), failures), failures);
  console.log("quality: sizes against tools/quality/package-sizes.txt");
  printLine("sim.Game", ["figure", "plan", "diff"], "");
  for (const r of game) {
    const diff = r.planned === null ? "-" : signed(r.value - r.planned);
    printLine(r.name, [r.value, r.planned ?? "-", diff], r.planned === null || r.value > r.planned ? "[FAIL]" : "");
  }
  printSizes("go", go);
  printSizes("web", web);
  announce(limitsPath, limits);
  if (failures.length === 0) {
    console.log("quality: every package and folder is within its planned size");
    return 0;
  }
  console.error("quality: over the size budget:");
  for (const f of failures) console.error(`  ${f}`);
  console.error("quality: split or shrink the code; only the owner raises a figure (tools/quality/package-sizes.txt)");
  return 1;
}

const args = process.argv.slice(2);
if (args.length !== 3) {
  console.error("usage: sizes.mjs <package-sizes.txt> <shape.json> <eslint.json>");
  process.exit(2);
}
process.exit(sizes(...args));
