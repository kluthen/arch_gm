// make quality's report and ratchet (docs/quality.md), Node alone, no
// package:
//   node tools/quality/report.mjs report <raw dir> <golangci-lint> <deadcode> [<base> <merge base>]
//     prints quality-report.json from the raw outputs quality.sh wrote, or
//     with a base the chunk report, whose tests cover the chunk's scope only;
//   node tools/quality/report.mjs compare <baseline> <report>
//     fails, naming each one, when a figure is worse than the baseline's.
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

function tracked(pattern) {
  return execFileSync("git", ["ls-files", "-z", "--", ...pattern], { encoding: "utf8" })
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
  const go = tracked(["*.go"]).filter((f) => !f.startsWith("web/") && !/(^|\/)testdata\//.test(f) && !generated(f));
  const webSrc = tracked(["web/src/*.ts", "web/src/*.vue"]).filter((f) => f !== "web/src/api/types.gen.ts");
  const webTests = tracked(["web/tests/*.ts"]);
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
  const { types: _types, ...figures } = readJSON(join(dir, "shape.json"));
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

const [mode, ...args] = process.argv.slice(2);
if (mode === "report" && (args.length === 3 || args.length === 5)) {
  process.stdout.write(report(...args));
} else if (mode === "baseline" && args.length === 2) {
  process.stdout.write(baseline(...args));
} else if (mode === "compare" && args.length === 2) {
  process.exit(compare(...args));
} else {
  console.error("usage: report.mjs report <raw dir> <golangci-lint> <deadcode> [<base> <merge base>] | compare <baseline> <report> | baseline <baseline> <report>");
  process.exit(2);
}
