// The size budget (docs/quality.md): node --test tools/quality
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(new URL("./sizes.mjs", import.meta.url));

// The size budget (v0.6 design §5.1): each planted fault fails the gate, and a
// fix inside the margin passes.

const web = fileURLToPath(new URL("../../web/", import.meta.url));
const root = fileURLToPath(new URL("../../", import.meta.url));

const LIMITS = `current go 1
current web 0
[game]
cut 0 1 2
own_methods 2 1 .
fields 3 . .
fields_opened 3 . .
view_methods 1 . .
handed_the_game 2 . 9
holder_methods 1 . .
[go]
cut 0 1 2
a 5/80 10/100 90/900
big 500/8000 . .
later - - 1/10
sim 2/20 . .
[web]
cut 0 1 2
src 3/50 9/900 .
`;

const GAME = { own_methods: 1, fields: 3, fields_opened: 3, view_methods: 1, handed_the_game: 2, holder_methods: 1, other_embedded: [] };

const goPackage = (dir, functions, lines) => ({ dir, functions, lines, largest: "x" });

const measured = (file, functions, lines) => ({
  filePath: file,
  messages: [{ ruleId: "size/measure", line: 1, message: `functions ${functions}, lines ${lines}` }],
});

// A repository holding the files the measures name, and the sizes' run on it.
function sizes({ limits = LIMITS, game = {}, packages, eslint, files = [], env = {}, contents = {}, base } = {}) {
  const dir = mkdtempSync(join(tmpdir(), "sizes-"));
  const goFiles = ["internal/a/a.go", "internal/big/b.go", "internal/sim/s.go"];
  packages ??= [goPackage("internal/a", 10, 100), goPackage("internal/big", 500, 8000), goPackage("internal/sim", 2, 20)];
  eslint ??= [measured("web/src/a.ts", 3, 50)];
  for (const f of [...goFiles, "web/src/a.ts", ...files]) {
    mkdirSync(join(dir, dirname(f)), { recursive: true });
    writeFileSync(join(dir, f), contents[f] ?? "");
  }
  const git = (...args) => spawnSync("git", ["-c", "user.name=t", "-c", "user.email=t@t", ...args], { cwd: dir });
  git("init", "-q", "-b", "main");
  writeFileSync(join(dir, ".git", "info", "exclude"), "/shape.json\n/eslint.json\n");
  // With a base, main holds that plan and the run is on a branch from it.
  if (base !== undefined) {
    writeFileSync(join(dir, "limits"), base);
    git("add", "limits");
    git("commit", "-q", "-m", "plan");
    git("checkout", "-q", "-b", "chunk");
  }
  writeFileSync(join(dir, "limits"), limits);
  const shape = { sizes: { roots: ["internal"], files: goFiles, packages, game: { ...GAME, ...game } } };
  writeFileSync(join(dir, "shape.json"), JSON.stringify(shape));
  const results = eslint.map((r) => ({ ...r, filePath: join(dir, r.filePath) }));
  writeFileSync(join(dir, "eslint.json"), JSON.stringify(results));
  return spawnSync("node", [script, "limits", "shape.json", "eslint.json"], {
    cwd: dir,
    encoding: "utf8",
    env: { ...process.env, ...env },
  });
}

// The plan's changes are printed and fail nothing.
function announces(base, limits, ...lines) {
  const r = sizes({ base, limits });
  for (const line of lines) assert.match(r.stdout, line, r.stdout);
  return r;
}

test("plan: a raised figure, a row added or removed and a current line moved are printed", () => {
  const raise = announces(LIMITS, LIMITS.replace("a 5/80 10/100", "a 5/80 11/100"), /raised: \[go\] a functions 10 -> 11 at cut 1\n/);
  passes(raise);
  assert.doesNotMatch(raise.stdout, /\] a lines/);
  announces(LIMITS, LIMITS.replace("own_methods 2 1 .", "own_methods 2 2 ."), /raised: \[game\] own_methods figure 1 -> 2 at cut 1, 2\n/);
  announces(LIMITS, LIMITS.replace("later - - 1/10", "later - 1/5 1/10"), /raised: \[go\] later functions none -> 1 at cut 1\n/);
  announces(LIMITS, LIMITS.replace("src 3/50 9/900 .", "src 3/50 9/901 ."), /raised: \[web\] src lines 900 -> 901 at cut 1, 2\n/);
  announces(LIMITS, `${LIMITS}src/new 1/1 . .\n`, /row added: \[web\] src\/new/);
  announces(LIMITS, LIMITS.replace("later - - 1/10\n", ""), /row removed: \[go\] later/);
  announces(LIMITS, LIMITS.replace("current go 1", "current go 2"), /current go moved: 1 -> 2/);
  announces(LIMITS, LIMITS.replace("current web 0", "current web 1"), /current web moved: 0 -> 1/);
});

test("plan: nothing raised says so, a lowered figure included", () => {
  const nothing = /nothing raised, no row added or removed and no current line moved since the merge base with main \([0-9a-f]{8}\)/;
  passes(announces(LIMITS, LIMITS, nothing));
  announces(LIMITS, LIMITS.replace("a 5/80 10/100", "a 4/80 10/100"), nothing);
});

test("plan: without a main, or a plan there, it says so", () => {
  const r = sizes();
  passes(r);
  assert.match(r.stdout, /no main to compare the plan with/);
  announces("not a plan\n", LIMITS, /no plan to compare with since the merge base/);
});

test("sizes: a Go file marked as generated fails, a test or testdata too", () => {
  const marked = "// Code generated by hand. DO NOT EDIT.\n\npackage a\n";
  for (const f of ["internal/a/a.go", "internal/a/a_test.go", "internal/a/testdata/x.go"])
    fails(sizes({ files: [f], contents: { [f]: marked } }), new RegExp(`${f}: marked "Code generated"`));
  passes(sizes({ contents: { "internal/a/a.go": 'package a\n\nconst s = "// Code generated by x. DO NOT EDIT."\n' } }));
});

function fails(run, ...messages) {
  assert.equal(run.status, 1, run.stdout + run.stderr);
  for (const m of messages) assert.match(run.stderr, m);
}

const passes = (run) => assert.equal(run.status, 0, run.stdout + run.stderr);

const withA = (functions, lines) => [
  goPackage("internal/a", functions, lines),
  goPackage("internal/big", 500, 8000),
  goPackage("internal/sim", 2, 20),
];

test("sizes: the tree as planned passes and prints sim.Game first", () => {
  const r = sizes();
  passes(r);
  assert.match(r.stdout, /^quality: sizes[^\n]*\n[^\n]*figure[^\n]*\n {2}sim\.Game own_methods/);
});

test("sizes: a fix inside the margin passes and is listed over plan first", () => {
  const r = sizes({ packages: withA(12, 160), eslint: [measured("web/src/a.ts", 5, 110)] });
  passes(r);
  assert.match(r.stdout, /a\s+12\s+10\s+\+2\s+160\s+100\s+\+60\s+\[over\]/);
  assert.ok(r.stdout.indexOf("[over]") < r.stdout.indexOf("  big "));
});

test("sizes: past the margin fails: 2 functions or 60 lines, or 2 % and 3 % when larger", () => {
  fails(sizes({ packages: withA(13, 100) }), /go a: 13 functions, over its plan 10 and its margin \(at most 12\)/);
  fails(sizes({ packages: withA(10, 161) }), /go a: 161 lines, over its plan 100 .*at most 160/);
  const big = (functions, lines) => [goPackage("internal/a", 10, 100), goPackage("internal/big", functions, lines), goPackage("internal/sim", 2, 20)];
  passes(sizes({ packages: big(510, 8240) }));
  fails(sizes({ packages: big(511, 8241) }), /go big: 511 functions/, /go big: 8241 lines/);
  fails(sizes({ eslint: [measured("web/src/a.ts", 6, 111)] }), /web src: 6 functions/, /web src: 111 lines/);
});

test("sizes: the current cut picks the column, each side its own", () => {
  fails(sizes({ limits: LIMITS.replace("current go 1", "current go 0") }), /go a: 10 functions, over its plan 5/);
  fails(sizes({ limits: LIMITS.replace("current go 1", "current go 2") }), /go later: a row in the file and no such package/);
  passes(sizes({ limits: LIMITS.replace("current web 0", "current web 2") }));
});

test("sizes: a package or folder without a row, and a row without one, fail", () => {
  fails(
    sizes({ packages: [...withA(10, 100), goPackage("internal/new", 1, 5)] }),
    /go new: 1 functions, 5 lines, and no row/,
  );
  fails(sizes({ packages: [...withA(10, 100), goPackage("internal/later", 1, 5)] }), /go later: .*no row/);
  fails(sizes({ packages: withA(10, 100).slice(1) }), /go a: a row in the file and no such package/);
  const other = [measured("web/src/a.ts", 3, 50), measured("web/src/new/b.ts", 1, 5)];
  fails(sizes({ eslint: other, files: ["web/src/new/b.ts"] }), /web src\/new: .*no row/);
  fails(sizes({ limits: `${LIMITS}src/gone 1/1 . .\n` }), /web src\/gone: a row in the file and no such folder/);
});

test("sizes: each figure of sim.Game is held without margin, past QUALITY_ALLOW", () => {
  for (const [figure, value] of Object.entries(GAME)) {
    if (figure === "other_embedded") continue;
    const run = sizes({ game: { [figure]: value + 1 }, env: { QUALITY_ALLOW: `sim.Game ${figure}` } });
    fails(run, new RegExp(`sim\\.Game ${figure}: ${value + 1}, over its plan ${value}`));
  }
  fails(sizes({ game: { other_embedded: ["sim.state.S"] } }), /gets sim\.state\.S by embedding/);
  fails(sizes({ limits: LIMITS.replace("fields 3 . .\n", "") }), /sim\.Game fields: 3, and no planned figure/);
  fails(sizes({ limits: LIMITS.replace("fields 3", "feilds 3") }), /unknown figure feilds/);
});

test("sizes: a Go file outside the measured directories, or unmeasured, fails", () => {
  fails(sizes({ files: ["extra/x.go"] }), /extra\/x\.go: a Go file outside internal/);
  fails(sizes({ files: ["x_test.go"] }), /x_test\.go: a Go file outside/);
  fails(sizes({ files: ["internal/a/node_modules/x.go"] }), /a Go file shape did not measure/);
  passes(sizes({ files: ["internal/a/a_test.go", "internal/a/testdata/x.go"] }));
});

test("sizes: every code file under web/ is measured, tests apart", () => {
  fails(sizes({ files: ["web/src/b.tsx"] }), /web\/src\/b\.tsx: a code file ESLint did not measure/);
  fails(sizes({ files: ["web/src/extra.css"] }), /extra\.css: a code file/);
  passes(sizes({ files: ["web/tests/x.py", "web/package.json", "web/src/styles.css", "web/src/api/types.gen.ts"] }));
});

test("sizes: a limits file that cannot be read fails", () => {
  for (const [from, to] of [
    ["a 5/80 10/100 90/900", "a 5/80 10/100"],
    ["a 5/80", "a . "],
    ["a 5/80", "a 5"],
    ["big 500/8000", "a 500/8000"],
    ["current web 0", "current web 7"],
    ["current web 0\n", ""],
  ])
    assert.notEqual(sizes({ limits: LIMITS.replace(from, to) }).status, 0, `${from} -> ${to}`);
});

// The screens' measure, on the real ESLint configuration.
async function lintResult(file, code) {
  const { ESLint } = createRequire(join(web, "package.json"))("eslint");
  const eslint = new ESLint({ cwd: web, overrideConfigFile: "eslint.quality.config.js" });
  const [result] = await eslint.lintText(code, { filePath: join(web, file) });
  return result;
}

async function lint(file, code) {
  const result = await lintResult(file, code);
  return (result?.messages ?? []).filter((m) => m.ruleId === "size/measure").map((m) => m.message);
}

const leaves = (messages) => messages.filter((m) => m.startsWith("imports from outside web: "));

test("sizes: no relative import leaves web/", async () => {
  for (const [file, code] of [
    ["src/x.ts", 'import a from "../../ui_ux/a"; a();'],
    ["src/x.ts", 'export * from "../../a";'],
    ["src/x.ts", "void import(`../../${1}`);"],
    ["src/x.ts", 'import.meta.glob("../../*.ts");'],
    ["src/x.ts", 'import a from "/../a"; a();'],
    ["scripts/x.mjs", 'import a from "../../a.mjs"; a();'],
    ["vite.config.ts", 'import a from "../a"; a();'],
    ["src/X.vue", '<script lang="ts" src="../../x.ts"></script>\n'],
  ])
    assert.equal(leaves(await lint(file, code)).length, 1, `${file}: ${code}`);
  assert.deepEqual(leaves(await lint("src/x.ts", 'import a from "../a"; import b from "vue"; a(b);')), []);
  assert.deepEqual(leaves(await lint("src/X.vue", '<script lang="ts" src="./x.ts"></script>\n')), []);
});

test("sizes: a .vue script block's src may not come from tests/", async () => {
  const messages = await lint("src/X.vue", '<script lang="ts" src="../tests/a.ts"></script>\n');
  assert.ok(messages.includes("imports from tests: ../tests/a.ts"), `${messages}`);
});

test("sizes: a measure an ESLint comment suppresses fails", async () => {
  for (const comment of ["// eslint-disable-next-line size/measure", "/* eslint-disable */"]) {
    const result = await lintResult("src/a.ts", `${comment}\nimport a from "../../a"; a();\n`);
    fails(sizes({ eslint: [{ ...result, filePath: "web/src/a.ts" }] }), /web\/src\/a\.ts:\d+: size\/measure suppressed/);
  }
});

test("sizes: an HTML comment suppresses no measure", async () => {
  for (const comment of ["<!-- eslint-disable size/measure -->", "\n<!-- eslint-disable -->"]) {
    const code = `${comment}\n<script setup lang="ts">\nimport a from "../../a";\na();\n</script>\n`;
    assert.equal(leaves(await lint("src/X.vue", code)).length, 1, comment);
  }
});

test("sizes: web/ counts named functions and computed values, and every line", async () => {
  const code = [
    "import { computed } from 'vue';",
    "export function a() { return [1].map((x) => x); }",
    "const b = () => 1;",
    "export const c = { d() {}, e: function () {} };",
    "export class F { g() {} h = () => b(); }",
    "export const i = computed(() => b());",
    "",
  ].join("\n");
  assert.deepEqual(await lint("src/x.ts", code), ["functions 7, lines 7"]);
});

test("sizes: web/ measures a template's lines, and a component without a script", async () => {
  const template = `<template>\n${"  <p>x</p>\n".repeat(80)}</template>\n`;
  assert.deepEqual(await lint("src/X.vue", template), ["functions 0, lines 83"]);
  const script = `<script setup lang="ts">\nconst a = () => 1;\na();\n</script>\n${template}`;
  assert.deepEqual(await lint("src/X.vue", script), ["functions 1, lines 87"]);
});

test("sizes: src/ may not import from tests/", async () => {
  for (const code of [
    'import a from "../tests/a"; a();',
    'export * from "../tests/a";',
    'void import("../tests/a");',
    "void import(`../tests/${1}`);",
    'import.meta.glob(["../tests/*.ts"]);',
    'import a from "/tests/a"; a();',
    'export type A = import("../tests/a").B;',
  ]) {
    const messages = await lint("src/x.ts", code);
    assert.ok(messages.some((m) => m.startsWith("imports from tests: ")), code);
  }
  assert.equal((await lint("src/x.ts", 'import a from "./tests"; a();')).length, 1);
  const run = sizes({
    eslint: [{ filePath: "web/src/a.ts", messages: [...measured("", 1, 1).messages, { ruleId: "size/measure", line: 4, message: "imports from tests: ../tests/a" }] }],
  });
  fails(run, /web\/src\/a\.ts:4: imports from tests/);
});

test("sizes: a file whose measure is switched off is not measured", async () => {
  assert.deepEqual(await lint("src/x.ts", "/* eslint size/measure: off */\n"), []);
});

// The engine's side, from the source to the gate's verdict.
test("sizes: a planted function and file too many in Go fail the gate", () => {
  const dir = mkdtempSync(join(tmpdir(), "shape-"));
  const tool = join(dir, "shape.bin");
  const built = spawnSync("go", ["build", "-o", tool, "./tools/quality/shape"], { cwd: root, encoding: "utf8" });
  assert.equal(built.status, 0, built.stderr);
  mkdirSync(join(dir, "internal", "sim"), { recursive: true });
  writeFileSync(join(dir, "owners.txt"), "");
  writeFileSync(join(dir, ".gitignore"), "/shape.bin\n/owners.txt\n/limits\n/*.json\n/.gitignore\n");
  spawnSync("git", ["init", "-q"], { cwd: dir });
  writeFileSync(
    join(dir, "limits"),
    "current go 0\ncurrent web 0\n[game]\ncut 0\nown_methods 0\nfields 1\nfields_opened 1\nview_methods 0\n" +
      "handed_the_game 0\nholder_methods 0\n[go]\ncut 0\nsim 1/10\n[web]\ncut 0\n",
  );
  writeFileSync(join(dir, "eslint.json"), "[]");
  const gate = (source) => {
    writeFileSync(join(dir, "internal", "sim", "game.go"), `package sim\n\ntype Game struct{ a int }\n\nfunc a() {}\n${source}`);
    const shape = spawnSync(tool, ["-game", "owners.txt", "internal"], { cwd: dir, encoding: "utf8" });
    assert.equal(shape.status, 0, shape.stderr);
    writeFileSync(join(dir, "shape.json"), shape.stdout);
    return spawnSync("node", [script, "limits", "shape.json", "eslint.json"], { cwd: dir, encoding: "utf8" });
  };
  passes(gate("func b() {}\n"));
  fails(gate("func b() {}\nfunc c() {}\nfunc d() {}\n"), /go sim: 4 functions/);
  fails(gate("\n".repeat(70)), /go sim: 75 lines/);
  fails(gate("func (g *Game) m() {}\n"), /sim\.Game own_methods: 1/);
});
