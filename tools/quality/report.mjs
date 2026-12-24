// make quality's report and ratchet (docs/quality.md), Node alone, no
// package:
//   node tools/quality/report.mjs report <raw dir> <golangci-lint> <deadcode> [<base> <merge base>]
//     prints quality-report.json from the raw outputs quality.sh wrote, or
//     with a base the chunk report, whose tests cover the chunk's scope only;
//   node tools/quality/report.mjs compare <baseline> <report>
//     fails, naming each one, when a figure is worse than the baseline's;
//   node tools/quality/report.mjs sizes <package-sizes.txt> <shape.json> <eslint.json>
//     prints the size table and fails, naming each fault, when a package, a
//     folder of web/ or sim.Game is over its plan (the size budget, below).
// Every list is sorted and every path relative to the root: the same
// commit gives the same report, byte for byte.
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";

const root = process.cwd();
const rel = (p) => relative(root, p).split("\\").join("/");
const readJSON = (p) => JSON.parse(readFileSync(p, "utf8"));
const round = (x) => Math.round(x * 100) / 100;
const byKey = (o) => Object.fromEntries(Object.entries(o).sort(([a], [b]) => (a < b ? -1 : 1)));
const cmp = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
const COMPLEXITY = 15;

// git ls-files with the given options and patterns, less what is deleted.
function tracked(args) {
  return execFileSync("git", ["ls-files", "-z", ...args], { encoding: "utf8" })
    .split("\0")
    .filter((f) => f !== "" && existsSync(f));
}

function lines(files) {
  let n = 0;
  for (const f of files) n += readFileSync(f, "utf8").split("\n").filter((l) => l.trim() !== "").length;
  return n;
}

function loc() {
  const generated = (f) => /^\/\/ Code generated .* DO NOT EDIT\.$/m.test(readFileSync(f, "utf8").slice(0, 2000));
  const go = tracked(["--", "*.go"]).filter((f) => !f.startsWith("web/") && !/(^|\/)testdata\//.test(f) && !generated(f));
  const webSrc = tracked(["--", "web/src/*.ts", "web/src/*.vue"]).filter((f) => f !== "web/src/api/types.gen.ts");
  const webTests = tracked(["--", "web/tests/*.ts"]);
  const goCode = lines(go.filter((f) => !f.endsWith("_test.go")));
  const goTest = lines(go.filter((f) => f.endsWith("_test.go")));
  const webCode = lines(webSrc);
  const webUnit = lines(webTests.filter((f) => f.endsWith(".test.ts")));
  const webE2e = lines(webTests.filter((f) => !f.endsWith(".test.ts")));
  return {
    go_code: goCode,
    go_test: goTest,
    web_code: webCode,
    web_unit_test: webUnit,
    web_e2e_test: webE2e,
    code: goCode + webCode,
    test: goTest + webUnit + webE2e,
  };
}

function golang(dir) {
  const issues = readJSON(join(dir, "golangci.json")).Issues ?? [];
  const lint = {};
  const complex = [];
  for (const i of issues) {
    if (i.FromLinter === "gocyclo") {
      const m = /cyclomatic complexity (\d+) of func `(.+)` is high/.exec(i.Text);
      complex.push({ file: i.Pos.Filename, line: i.Pos.Line, name: m[2], complexity: Number(m[1]) });
    } else {
      lint[i.FromLinter] = (lint[i.FromLinter] ?? 0) + 1;
    }
  }
  for (const l of ["errcheck", "govet", "ineffassign", "staticcheck", "unused", "dupl"]) lint[l] ??= 0;

  const dead = readFileSync(join(dir, "deadcode.txt"), "utf8")
    .split("\n")
    .filter(Boolean)
    .map((l) => {
      const m = /^(.+?):(\d+):\d+: unreachable func: (.+)$/.exec(l);
      return { file: m[1], line: Number(m[2]), name: m[3] };
    });

  const coverage = {};
  const failed = new Set();
  let tests = 0;
  const goTest = join(dir, "go-test.json");
  for (const l of existsSync(goTest) ? readFileSync(goTest, "utf8").split("\n") : []) {
    if (!l.startsWith("{")) continue;
    const e = JSON.parse(l);
    const pkg = e.Package?.replace(/^github\.com\/kluthen\/arch_gm\//, "");
    if (e.Test && e.Action === "pass") tests++;
    if (e.Action === "fail") failed.add(e.Test ? `${pkg} ${e.Test}` : pkg);
  }
  // Each package's figure, from the merged profile quality.sh wrote.
  const coverPkg = join(dir, "go-cover-pkg.txt");
  for (const l of existsSync(coverPkg) ? readFileSync(coverPkg, "utf8").split("\n").filter(Boolean) : []) {
    const [p, pct] = l.split(" ");
    coverage[p.replace(/^github\.com\/kluthen\/arch_gm\//, "")] = Number(pct);
  }
  const coverFunc = join(dir, "go-cover-func.txt");
  const total = existsSync(coverFunc) && /^total:\s+\(statements\)\s+([\d.]+)%/m.exec(readFileSync(coverFunc, "utf8"));
  return {
    lint: byKey(lint),
    complexity_over_15: complex.sort((a, b) => cmp(a.file, b.file) || a.line - b.line),
    shape: goShape(dir),
    types: goTypes(dir),
    dead_functions: dead.sort((a, b) => cmp(a.file, b.file) || a.line - b.line),
    tests_passed: tests,
    tests_failed: [...failed].sort(),
    coverage: byKey(coverage),
    coverage_total: total ? Number(total[1]) : null,
  };
}

// The coding rules' size figures (CLAUDE.md): per limit, the offenders and
// the total excess over it, the same shape for Go (tools/quality/shape) and
// the UI (ESLint's max-lines-per-function, max-depth and max-lines).
const SHAPE_RULES = {
  "max-lines-per-function": ["function_lines", /^(.*?) has too many lines \((\d+)\)\. Maximum allowed is (\d+)\./],
  "max-depth": ["nesting", /^(Blocks) are nested too deeply \((\d+)\)\. Maximum allowed is (\d+)\./],
  "max-lines": ["file_lines", /^(File) has too many lines \((\d+)\)\. Maximum allowed is (\d+)\./],
};

// The three Go size figures; the per-type limits have no total and are not
// figures: shape fails the run on a type outside its list (goTypes).
function goShape(dir) {
  // The sizes are held to their plan (sizes), never ratcheted.
  const { types: _types, sizes: _sizes, ...figures } = readJSON(join(dir, "shape.json"));
  return figures;
}

// The Go types over a per-type limit, each with its ceiling (the report only
// lists them: tools/quality/shape has already failed the run on a fault).
function goTypes(dir) {
  return readJSON(join(dir, "shape.json")).types;
}

function webShape(messages) {
  const shape = Object.fromEntries(
    Object.values(SHAPE_RULES).map(([k]) => [k, { limit: null, total_excess: 0, offenders: [] }]),
  );
  for (const { file, m } of messages) {
    const [key, re] = SHAPE_RULES[m.ruleId];
    const c = re.exec(m.message);
    const value = Number(c[2]);
    const limit = Number(c[3]);
    shape[key].limit = limit;
    shape[key].total_excess += value - limit;
    shape[key].offenders.push({
      file,
      line: m.line,
      name: m.ruleId === "max-lines" ? file : c[1],
      value,
      excess: value - limit,
    });
  }
  for (const v of Object.values(shape)) v.offenders.sort((a, b) => cmp(a.file, b.file) || a.line - b.line);
  return shape;
}

function web(dir) {
  const lint = {};
  const complex = [];
  const shaped = [];
  for (const f of readJSON(join(dir, "eslint.json"))) {
    for (const m of f.messages) {
      const rule = m.ruleId ?? "parse-error";
      // The size budget's measures, held by sizes: not an issue to count.
      if (rule === "size/measure") continue;
      if (rule in SHAPE_RULES) {
        shaped.push({ file: rel(f.filePath), m });
      } else if (rule === "complexity") {
        const c = /^(.*?) has a complexity of (\d+)/.exec(m.message);
        complex.push({ file: rel(f.filePath), line: m.line, name: c[1], complexity: Number(c[2]) });
      } else {
        lint[rule] = (lint[rule] ?? 0) + 1;
      }
    }
  }

  const dead = { files: [], exports: [], types: [], dependencies: [] };
  for (const it of readJSON(join(dir, "knip.json")).issues) {
    const file = `web/${it.file}`;
    if (it.files === true || (Array.isArray(it.files) && it.files.length)) dead.files.push(file);
    for (const k of ["exports", "nsExports", "classMembers", "enumMembers"])
      for (const x of it[k] ?? []) dead.exports.push(`${file}:${x.name}`);
    for (const k of ["types", "nsTypes"]) for (const x of it[k] ?? []) dead.types.push(`${file}:${x.name}`);
    for (const k of ["dependencies", "devDependencies", "optionalPeerDependencies", "unlisted", "unresolved", "binaries"])
      for (const x of it[k] ?? []) dead.dependencies.push(`${k}:${x.name}`);
  }
  for (const k of Object.keys(dead)) dead[k].sort();

  const vitestPath = join(dir, "vitest.json");
  const vitest = existsSync(vitestPath) ? readJSON(vitestPath) : { numPassedTests: 0, numFailedTests: 0 };
  const summaryPath = join(dir, "web-coverage", "coverage-summary.json");
  const summary = existsSync(summaryPath) ? readJSON(summaryPath) : {};
  const { total, ...files } = summary;
  // Each file's line coverage, which the chunk check holds a changed file to.
  const coverageFiles = byKey(Object.fromEntries(Object.entries(files).map(([f, c]) => [rel(f), c.lines.pct])));
  return {
    lint: byKey(lint),
    complexity_over_15: complex.sort((a, b) => cmp(a.file, b.file) || a.line - b.line),
    shape: webShape(shaped),
    dead,
    tests_passed: vitest.numPassedTests,
    tests_failed: vitest.numFailedTests,
    coverage: total && {
      lines: total.lines.pct,
      statements: total.statements.pct,
      branches: total.branches.pct,
      functions: total.functions.pct,
    },
    coverage_files: coverageFiles,
  };
}

function duplication(dir) {
  const r = readJSON(join(dir, "jscpd", "jscpd-report.json"));
  const t = r.statistics.total;
  const at = (f) => `${rel(f.name)}:${f.start}-${f.end}`;
  return {
    percentage: round(t.percentage),
    clones: t.clones,
    duplicated_lines: t.duplicatedLines,
    lines: t.lines,
    by_format: byKey(
      Object.fromEntries(
        Object.entries(r.statistics.formats).map(([k, v]) => [
          k,
          { percentage: round(v.percentage), clones: v.clones },
        ]),
      ),
    ),
    clone_list: r.duplicates.map((d) => [at(d.firstFile), at(d.secondFile)].sort().join(" = ")).sort(),
  };
}

// The figures the ratchet compares: lower is better unless named higher.
// The Go tests' coverage moves by 0.1 point from run to run on one commit
// (httpapi, live: paths that depend on timing), so it may drop by up to
// GO_COVERAGE_TOLERANCE before it counts as worse.
const GO_COVERAGE_TOLERANCE = 0.5;
function figures(r) {
  const f = {};
  const low = (k, v) => (f[k] = { value: v, better: "lower" });
  const high = (k, v, tolerance) => (f[k] = { value: v, better: "higher", ...(tolerance && { tolerance }) });
  for (const [k, v] of Object.entries(r.go.lint)) low(`go.lint.${k}`, v);
  low("go.complexity_over_15", r.go.complexity_over_15.length);
  for (const [k, v] of Object.entries(r.go.shape)) low(`go.shape.${k}`, v.total_excess);
  low("go.dead_functions", r.go.dead_functions.length);
  low("go.tests_failed", r.go.tests_failed.length);
  for (const [k, v] of Object.entries(r.go.coverage)) high(`go.coverage.${k}`, v, GO_COVERAGE_TOLERANCE);
  if (r.go.coverage_total !== null) high("go.coverage_total", r.go.coverage_total, GO_COVERAGE_TOLERANCE);
  for (const [k, v] of Object.entries(r.web.lint)) low(`web.lint.${k}`, v);
  low("web.complexity_over_15", r.web.complexity_over_15.length);
  for (const [k, v] of Object.entries(r.web.shape)) low(`web.shape.${k}`, v.total_excess);
  for (const [k, v] of Object.entries(r.web.dead)) low(`web.dead_${k}`, v.length);
  low("web.tests_failed", r.web.tests_failed);
  // A chunk report's UI coverage is the changed files' alone: compare() holds
  // each to its own baseline figure instead of the total.
  if (!r.chunk) for (const [k, v] of Object.entries(r.web.coverage)) high(`web.coverage.${k}`, v);
  // The clone count grows with any code added, so the share of duplicated
  // lines is the figure; the count and the list stay in the report.
  low("duplication.percentage", r.duplication.percentage);
  return byKey(f);
}

function report(dir, golangci, deadcode, base, mergeBase) {
  const version = (cmd, args, re) => re.exec(execFileSync(cmd, args, { encoding: "utf8" }))[1];
  const web_ = (p) => readJSON(join("web/node_modules", p, "package.json")).version;
  const r = {
    schema: 1,
    ...(base && {
      chunk: {
        base,
        merge_base: mergeBase,
        changed: readFileSync(join(dir, "changed.txt"), "utf8").split("\n").filter(Boolean),
      },
    }),
    tools: {
      go: execFileSync("go", ["env", "GOVERSION"], { encoding: "utf8" }).trim(),
      "golangci-lint": version(golangci, ["version"], /version (\S+)/),
      deadcode: version("go", ["version", "-m", deadcode], /golang\.org\/x\/tools\s+(\S+)/),
      eslint: web_("eslint"),
      "eslint-plugin-vue": web_("eslint-plugin-vue"),
      jscpd: web_("jscpd"),
      knip: web_("knip"),
      vitest: web_("vitest"),
      "@vitest/coverage-v8": web_("@vitest/coverage-v8"),
    },
    loc: loc(),
    go: golang(dir),
    web: web(dir),
    duplication: duplication(dir),
  };
  r.figures = figures(r);
  return JSON.stringify(r, null, 2) + "\n";
}

// The figures a logged decision lets be worse for a while (QUALITY_ALLOW).
const allowed = () => new Set((process.env.QUALITY_ALLOW ?? "").split(/[\s,]+/).filter(Boolean));

function compare(basePath, curPath) {
  const base = readJSON(basePath).figures;
  const cur = readJSON(curPath).figures;
  const worse = [];
  for (const [k, { value, better, tolerance = 0 }] of Object.entries(cur)) {
    const b = base[k]?.value;
    if (b === undefined) {
      // A count the baseline lacks was zero there; a coverage figure the
      // baseline lacks (a new package) has nothing to hold to.
      if (better === "lower" && value > 0) worse.push(`${k}: ${value} (none in the baseline)`);
      continue;
    }
    if (better === "lower" ? value > b + tolerance : value < b - tolerance) worse.push(`${k}: ${value}, baseline ${b}`);
  }
  const listed = (path, side) =>
    new Set((path.split(".").reduce((o, k) => o?.[k], side) ?? []).map((x) => (typeof x === "string" ? x : `${x.file} ${x.name}`)));
  const baseR = readJSON(basePath);
  const curR = readJSON(curPath);
  const shapeLists = ["go", "web"].flatMap((l) => Object.keys(curR[l].shape).map((k) => `${l}.shape.${k}.offenders`));
  const lists = [
    "go.complexity_over_15",
    "go.dead_functions",
    "web.complexity_over_15",
    "web.dead.files",
    "web.dead.exports",
    "web.dead.types",
    ...shapeLists,
  ];
  const added = [];
  for (const p of lists) {
    const before = listed(p, baseR);
    for (const x of listed(p, curR)) if (!before.has(x)) added.push(`${p}: ${x}`);
  }
  if (curR.chunk) {
    // A changed UI file's line coverage against its own figure in the
    // baseline; a file the baseline lacks has nothing to hold to.
    const before = baseR.web.coverage_files;
    if (!before) console.log("quality: the baseline has no per-file UI coverage; the changed files' coverage is not checked");
    for (const [f, v] of Object.entries(curR.web.coverage_files))
      if (before?.[f] !== undefined && v < before[f]) worse.push(`web.coverage_file ${f}: ${v}, baseline ${before[f]}`);
  }
  for (const l of ["go", "web"])
    for (const [k, v] of Object.entries(curR[l].shape ?? {})) {
      console.log(`quality: ${l}.shape.${k}: total excess ${v.total_excess} over ${v.limit ?? "the limit"}, ${v.offenders.length} offenders`);
      for (const o of v.offenders) console.log(`  ${o.file}:${o.line} ${o.name}: ${o.value} (+${o.excess})`);
    }
  // QUALITY_ALLOW names figures a logged decision lets be worse for a while
  // (a wave gate during a rework): they are printed, they do not fail.
  const allow = allowed();
  const allowedWorse = worse.filter((w) => allow.has(w.split(":")[0]));
  if (allowedWorse.length) {
    console.log("quality: worse, allowed by QUALITY_ALLOW (record them in the wave log):");
    for (const w of allowedWorse) console.log(`  ${w}`);
  }
  worse.splice(0, worse.length, ...worse.filter((w) => !allow.has(w.split(":")[0])));
  if (worse.length === 0) {
    console.log(`quality: no ${allowedWorse.length ? "other " : ""}figure is worse than quality-baseline.json`);
    return 0;
  }
  console.error("quality: worse than quality-baseline.json:");
  for (const w of worse) console.error(`  ${w}`);
  if (added.length) {
    // A chunk is answerable for its own files; an entry elsewhere was
    // already on its base branch, or its change made code elsewhere dead.
    const own = (a) => !curR.chunk || curR.chunk.changed.some((f) => a.includes(` ${f} `) || a.includes(` ${f}:`));
    console.error("quality: new entries in the lists:");
    for (const a of added) console.error(`  ${a}${own(a) ? "" : "  (outside the chunk's files)"}`);
  }
  console.error("quality: fix them, or log the decision that accepts them and run make quality-baseline (docs/quality.md)");
  return 1;
}

// The new baseline from a report, the figures QUALITY_ALLOW names kept at
// their committed values where the report's are worse: a baseline moved at a
// gate that allows them never takes in their regression.
function baseline(basePath, curPath) {
  const base = readJSON(basePath).figures;
  const cur = readJSON(curPath);
  for (const k of allowed()) {
    const f = cur.figures[k];
    const b = base[k]?.value;
    if (!f || b === undefined) continue;
    if (f.better === "lower" ? f.value > b : f.value < b) {
      console.error(`quality: ${k} kept at ${b} in the baseline (QUALITY_ALLOW; the report has ${f.value})`);
      f.value = b;
    }
  }
  return JSON.stringify(cur, null, 2) + "\n";
}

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

// The limits file: the two current cuts, then a table per section, one row a
// name and one cell a cut: a value, "." for unchanged, "-" for none yet.
// Each row is resolved to its value at its side's current cut, null for none.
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
      let planned = null;
      cells.forEach((c, n) => {
        const shape = section === "game" ? /^\d+$/ : /^\d+\/\d+$/;
        if (c === "-" && value === null) return;
        if (c === "." && value !== null) return;
        if (!shape.test(c)) fail(`${name}: cell ${c}`);
        const [functions, lines] = c.split("/").map(Number);
        value = section === "game" ? functions : { functions, lines };
        if (n <= at) planned = value;
      });
      tables[section].set(name, planned);
    }
  });
  return tables;
}

// Every committed file, and every one not yet added nor ignored.
const committed = (pattern) => tracked(["--cached", "--others", "--exclude-standard", "--", pattern]);

// The Go packages measured, and a failure for each Go file no measure saw.
function goSizes(shape, failures) {
  const { roots, files, packages } = shape.sizes;
  const seen = new Set(files);
  for (const f of committed("*.go")) {
    if (!roots.some((r) => f.startsWith(`${r}/`))) failures.push(`${f}: a Go file outside ${roots.join(", ")}`);
    else if (!f.endsWith("_test.go") && !/(^|\/)testdata\//.test(f) && !seen.has(f))
      failures.push(`${f}: a Go file shape did not measure`);
  }
  return new Map(packages.map((p) => [p.dir.replace(/^internal\//, ""), p]));
}

// The folders of web/, from what ESLint measured, and a failure for each
// code file it did not and each import from tests/.
function webSizes(eslint, failures) {
  const measured = new Map();
  for (const f of eslint) {
    const file = rel(f.filePath);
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
    const [value, planned] = [game[k], plan.get(k) ?? null];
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
    const planned = plan.get(name) ?? null;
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
  for (const [name, planned] of plan)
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
  const plan = readLimits(readFileSync(limitsPath, "utf8"));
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
  if (failures.length === 0) {
    console.log("quality: every package and folder is within its planned size");
    return 0;
  }
  console.error("quality: over the size budget:");
  for (const f of failures) console.error(`  ${f}`);
  console.error("quality: split or shrink the code; only the owner raises a figure (tools/quality/package-sizes.txt)");
  return 1;
}

const [mode, ...args] = process.argv.slice(2);
if (mode === "report" && (args.length === 3 || args.length === 5)) {
  process.stdout.write(report(...args));
} else if (mode === "baseline" && args.length === 2) {
  process.stdout.write(baseline(...args));
} else if (mode === "compare" && args.length === 2) {
  process.exit(compare(...args));
} else if (mode === "sizes" && args.length === 3) {
  process.exit(sizes(...args));
} else {
  console.error("usage: report.mjs report <raw dir> <golangci-lint> <deadcode> [<base> <merge base>] | compare <baseline> <report> | baseline <baseline> <report> | sizes <package-sizes.txt> <shape.json> <eslint.json>");
  process.exit(2);
}
