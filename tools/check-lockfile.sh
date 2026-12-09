#!/usr/bin/env bash
# make check-lockfile (MS §11.2): fails, naming each offending entry, when a
# lockfile resolves a package from anywhere but the public npm registry,
# lacks a sha512 integrity, or marks a package as having install scripts.
# With no argument it checks web/package-lock.json.
#
#   tools/check-lockfile.sh [lockfile]
#
# A package with install scripts passes only when it is on the exemption list
# below (MS §11.2), matched by exact name, version and sha512 integrity, and
# its lockfile entry is still optional with an os list that excludes linux:
# npm then never installs it, nor runs its scripts, on our platform.
set -u

# The install-script exemption list, one entry per line:
#   name version sha512-integrity reason (the dependency check that vetted it)
exemptions='
fsevents 2.3.3 sha512-5xoDfX+fL7faATnagmWPpbFtwh/R77WmMMqqHGS65C3vvB0YHrgF+B1YmZ3441tMj5n63k0212XNoJwzlhffQw== vite'"'"'s darwin-only optional dependency; vetted by security-advisor, v0.2 wave 1 dependency check (chunk 1)
'
cd "$(dirname "$0")/.." || exit 1

lockfile=${1:-web/package-lock.json}
if [ ! -f "$lockfile" ]; then
	echo "check-lockfile: $lockfile does not exist" >&2
	exit 1
fi

node - "$lockfile" "$exemptions" <<'JS'
const fs = require("node:fs");
const file = process.argv[2];
const exempt = new Map();
for (const line of process.argv[3].split("\n")) {
  const [name, version, integrity] = line.trim().split(/\s+/);
  if (!name) continue;
  exempt.set(name, { version, integrity });
}
// The name a packages-map key installs: the part after its last node_modules/.
const nameOf = (key, entry) => entry.name ?? key.slice(key.lastIndexOf("node_modules/") + "node_modules/".length);
// npm's os field: "linux" or "!linux" entries; an os list excludes linux when
// it names !linux, or names only other platforms.
const excludesLinux = (os) =>
  Array.isArray(os) && os.length > 0 && (os.includes("!linux") || (!os.includes("linux") && os.every((o) => !o.startsWith("!"))));
const registry = "https://registry.npmjs.org/";
let lock;
try {
  lock = JSON.parse(fs.readFileSync(file, "utf8"));
} catch (e) {
  console.error(`check-lockfile: ${file}: ${e.message}`);
  process.exit(1);
}
if (lock.lockfileVersion !== 3 || typeof lock.packages !== "object" || lock.packages === null) {
  console.error(`check-lockfile: ${file}: lockfileVersion 3 with a packages map expected`);
  process.exit(1);
}
const problems = [];
let n = 0;
for (const [key, entry] of Object.entries(lock.packages)) {
  if (key === "") continue; // the project itself
  n++;
  if (entry.link === true) {
    problems.push(`${key}: a link to ${entry.resolved}, not a package from the registry`);
    continue;
  }
  if (entry.hasInstallScript === true) {
    const name = nameOf(key, entry);
    const ex = exempt.get(name);
    if (!ex) {
      problems.push(`${key}: has install scripts`);
    } else if (entry.version !== ex.version || entry.integrity !== ex.integrity) {
      problems.push(`${key}: has install scripts; exempted only as ${name} ${ex.version} with its listed integrity, not ${entry.version} ${entry.integrity ?? "(no integrity)"}`);
    } else if (entry.optional !== true) {
      problems.push(`${key}: has install scripts; exempted only while optional, and it is not`);
    } else if (!excludesLinux(entry.os)) {
      problems.push(`${key}: has install scripts; exempted only while its os excludes linux, and it is ${JSON.stringify(entry.os ?? null)}`);
    }
  }
  // A bundled package is resolved from nowhere: it ships inside its
  // parent's tarball, which the parent's entry resolves and verifies.
  if (entry.inBundle === true) continue;
  if (typeof entry.resolved !== "string" || !entry.resolved.startsWith(registry)) {
    problems.push(`${key}: resolved from ${entry.resolved ?? "nowhere"}, not ${registry}`);
  }
  if (typeof entry.integrity !== "string" || !entry.integrity.split(/\s+/).some((h) => h.startsWith("sha512-"))) {
    problems.push(`${key}: no sha512 integrity (${entry.integrity ?? "none"})`);
  }
}
if (problems.length > 0) {
  for (const p of problems) console.error(`check-lockfile: ${file}: ${p}`);
  process.exit(1);
}
console.log(`check-lockfile: ${file}: ${n} packages, all from the registry with sha512 integrity and no install scripts but the exempted ones`);
JS
