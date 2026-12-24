// What make quality's two Node tools, report.mjs and sizes.mjs, share: paths
// from the root, JSON, and the repository's files.
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";

const root = process.cwd();
export const rel = (p) => relative(root, p).split("\\").join("/");
export const readJSON = (p) => JSON.parse(readFileSync(p, "utf8"));
export const cmp = (a, b) => (a < b ? -1 : a > b ? 1 : 0);

// git ls-files with the given options and patterns, less what is deleted.
export function tracked(args) {
  return execFileSync("git", ["ls-files", "-z", ...args], { encoding: "utf8" })
    .split("\0")
    .filter((f) => f !== "" && existsSync(f));
}

// Whether a Go file is marked as generated, as shape reads it.
export const generated = (f) => /^\/\/ Code generated .* DO NOT EDIT\.$/m.test(readFileSync(f, "utf8").slice(0, 2000));
