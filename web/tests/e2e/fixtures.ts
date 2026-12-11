// The browser tests' fixtures (v0.2 MS §12, spec D185): every E2E spec
// imports test and expect from here, never from @playwright/test.
//
// - server: archgm serve, the one make e2e built with the UI (bin/archgm,
//   or $ARCHGM_BIN), on a free loopback port, with a temporary data
//   directory, the scenarios root testdata/scenarios/ui/ and the hardware
//   catalogue hardware/. It gives the
//   base URL (page.goto("/") opens the UI), the data directory and stop(),
//   for the unreachable-server state. Each test gets its own server, and
//   its data directory is removed once the test ends.
// - The variants, by option: test.use({ scenarios: "empty" }) starts the
//   server on an empty scenarios root (home's "no scenarios" state);
//   test.use({ playtest: "<scenario-id>" }) starts it in playtest mode,
//   on that scenario of the UI's root, with --max-games 1;
//   test.use({ publicAddr: "<host:port>" }) starts it with --public-addr
//   naming that address (the base URL stays the bound address).
// - cli: runs archgm game <args> --server <the server's URL>, beside the
//   browser (for watching a game and for races).
// - The CSP hook: every test fails on any Content-Security-Policy
//   violation a page of its browser reports, with no call in the spec.
// - The external address mode, externalTest: the same checks against a
//   server started outside the tests, at $ARCHGM_E2E_URL, in place of the
//   fixtures' own (the whole-game UI step's game image); no server and no
//   cli are started.
// - expectAccessible(page): the axe scan of the screen shown, failing on
//   any serious or critical finding. On Firefox, axe reads the ARIA
//   references from their attributes during the scan (see
//   withoutElementReflection).
import { execFile, spawn, type ChildProcess } from "node:child_process";
import { mkdir, mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline";
import AxeBuilder from "@axe-core/playwright";
import { test as base, expect, type Page } from "@playwright/test";

export { expect };

const repoRoot = resolve(import.meta.dirname, "../../..");

/** The archgm make e2e built, with the UI. */
const archgm = process.env.ARCHGM_BIN ?? join(repoRoot, "bin", "archgm");

/** The test scenarios' root, apart from the validator's fixtures. */
export const uiScenarios = join(repoRoot, "testdata", "scenarios", "ui");

/** How long the server may take to say where it listens. */
const startTimeout = 10_000;

/** How long a stopped server may take to shut down before it is killed. */
const stopTimeout = 10_000;

export interface Server {
  /** The server's base URL, http://127.0.0.1:<port>. */
  baseURL: string;
  /** The server's data directory, removed once the test ends. */
  dataDir: string;
  /** Stops the server (SIGTERM, then SIGKILL); it can be called again. */
  stop(): Promise<void>;
}

export interface CliResult {
  status: number;
  stdout: string;
  stderr: string;
}

/** Runs archgm game <args> --server <the fixture's server>. */
export type Cli = (...args: string[]) => Promise<CliResult>;

interface Options {
  /** The scenarios root: the test scenarios ("ui") or an empty one. */
  scenarios: "ui" | "empty";
  /** A scenario id to start the server in playtest mode on, or none. */
  playtest: string | undefined;
  /** The --public-addr to start the server with, or none (the bound address). */
  publicAddr: string | undefined;
}

interface Fixtures {
  server: Server;
  cli: Cli;
  cspGuard: void;
}

/** The violations a page reports, as the hook sees them. */
interface Violation {
  url: string;
  directive: string;
  blocked: string;
  source: string;
  line: number;
  sample: string;
}

export const test = base.extend<Fixtures & Options>({
  scenarios: ["ui", { option: true }],
  playtest: [undefined, { option: true }],
  publicAddr: [undefined, { option: true }],

  server: async ({ scenarios, playtest, publicAddr }, use) => {
    const temp = await mkdtemp(join(tmpdir(), "archgm-e2e-"));
    try {
      const dataDir = join(temp, "data");
      let root = uiScenarios;
      if (scenarios === "empty") {
        root = join(temp, "scenarios");
        await mkdir(root);
      }
      // The hardware catalogue is the repository's: the server runs from web/.
      const args = ["serve", "--addr", "127.0.0.1:0", "--data", dataDir, "--scenarios", root];
      args.push("--hardware", join(repoRoot, "hardware"));
      if (playtest !== undefined) {
        args.push("--playtest", playtest, "--max-games", "1");
      }
      if (publicAddr !== undefined) {
        args.push("--public-addr", publicAddr);
      }
      const child = spawn(archgm, args, { stdio: ["ignore", "pipe", "pipe"], env: cleanEnv() });
      const stop = stopper(child);
      try {
        const address = await listening(child);
        await use({ baseURL: `http://${address}`, dataDir, stop });
      } finally {
        await stop();
      }
    } finally {
      await rm(temp, { recursive: true, force: true });
    }
  },

  baseURL: async ({ server }, use) => {
    await use(server.baseURL);
  },

  cli: async ({ server }, use) => {
    await use(
      (...args) =>
        new Promise((done, fail) => {
          execFile(
            archgm,
            ["game", ...args, "--server", server.baseURL],
            { env: cleanEnv(), timeout: 120_000 },
            (err, stdout, stderr) => {
              if (err !== null && typeof err.code !== "number") {
                fail(err);
                return;
              }
              done({ status: err === null ? 0 : (err.code as number), stdout, stderr });
            },
          );
        }),
    );
  },

  cspGuard: [
    async ({ context }, use) => {
      const violations: Violation[] = [];
      await context.exposeBinding("__archgmCSPViolation", (_source, v: Violation) => {
        violations.push(v);
      });
      await context.addInitScript(() => {
        const report = (window as unknown as { __archgmCSPViolation: (v: unknown) => void })
          .__archgmCSPViolation;
        window.addEventListener(
          "securitypolicyviolation",
          (e) => {
            void report({
              url: e.documentURI,
              directive: e.effectiveDirective,
              blocked: e.blockedURI,
              source: e.sourceFile,
              line: e.lineNumber,
              sample: e.sample,
            });
          },
          true,
        );
      });
      await use();
      expect(
        violations,
        "the browser reported Content-Security-Policy violations:\n" +
          violations
            .map(
              (v) =>
                `  ${v.directive} blocked ${v.blocked || "(inline)"} on ${v.url}` +
                (v.source ? ` at ${v.source}:${v.line}` : "") +
                (v.sample ? `: ${v.sample}` : ""),
            )
            .join("\n"),
      ).toEqual([]);
    },
    { auto: true },
  ],
});

/**
 * The external address mode: test's checks against the server at
 * $ARCHGM_E2E_URL, which the tests neither start nor stop. A test using it
 * fails at once when the variable is unset.
 */
export const externalTest = test.extend<{ externalURL: string }>({
  externalURL: [process.env.ARCHGM_E2E_URL ?? "", { option: true }],

  baseURL: async ({ externalURL }, use) => {
    if (externalURL === "") {
      throw new Error("ARCHGM_E2E_URL names no server: the external address mode needs one");
    }
    await use(externalURL);
  },
});

/**
 * Scans the screen page shows with axe and fails on any serious or critical
 * finding (rule_ui_accessibility).
 */
export async function expectAccessible(page: Page): Promise<void> {
  const firefox = page.context().browser()?.browserType().name() === "firefox";
  const { violations } = firefox
    ? await withoutElementReflection(page, () => new AxeBuilder({ page }).analyze())
    : await new AxeBuilder({ page }).analyze();
  const serious = violations.filter((v) => v.impact === "serious" || v.impact === "critical");
  expect(
    serious.map(
      (v) =>
        `${v.impact} ${v.id}: ${v.help} (${v.nodes.map((n) => n.target.join(" ")).join(", ")})`,
    ),
    `axe found serious or critical issues on ${page.url()}`,
  ).toEqual([]);
}

/** The ARIA element-reference properties (ARIAMixin's element reflection). */
const elementReflection = [
  "ariaActiveDescendantElement",
  "ariaActionsElements",
  "ariaControlsElements",
  "ariaDescribedByElements",
  "ariaDetailsElements",
  "ariaErrorMessageElements",
  "ariaFlowToElements",
  "ariaLabelledByElements",
  "ariaOwnsElements",
];

/**
 * Runs scan with the page's ARIA element-reference getters answering null,
 * then puts them back. Firefox 159 (Playwright 1.65's build) crashes the
 * page's content process when an element's reference property, say
 * ariaLabelledByElements, is read both from Playwright's utility world
 * (getByRole with a name reads it) and from the page's world (axe reads it).
 * Answering null makes axe read the aria-labelledby, aria-describedby…
 * attributes instead: the same references, since the UI sets only the
 * attributes, never the properties.
 */
async function withoutElementReflection<T>(page: Page, scan: () => Promise<T>): Promise<T> {
  await page.evaluate((names) => {
    const saved: Record<string, PropertyDescriptor> = {};
    for (const name of names) {
      const d = Object.getOwnPropertyDescriptor(Element.prototype, name);
      if (d === undefined) continue;
      saved[name] = d;
      Object.defineProperty(Element.prototype, name, { ...d, get: () => null });
    }
    (window as unknown as { __archgmReflection: typeof saved }).__archgmReflection = saved;
  }, elementReflection);
  const restore = () =>
    page.evaluate(() => {
      const w = window as unknown as { __archgmReflection?: Record<string, PropertyDescriptor> };
      for (const [name, d] of Object.entries(w.__archgmReflection ?? {})) {
        Object.defineProperty(Element.prototype, name, d);
      }
      delete w.__archgmReflection;
    });
  let result: T;
  try {
    result = await scan();
  } catch (err) {
    // The scan's failure is the one to report.
    await restore().catch(() => {});
    throw err;
  }
  await restore();
  return result;
}

/** The environment of archgm's runs, without the variables that would
 * point it at another server or game, or make it the playtester's. */
function cleanEnv(): NodeJS.ProcessEnv {
  const env = { ...process.env };
  for (const name of ["ARCHGM_SERVER", "ARCHGM_GAME", "ARCHGM_PUBLIC_ADDR", "ARCHGM_PLAYER_ONLY"]) {
    delete env[name];
  }
  return env;
}

/** The address the server listens on, read from its start line. */
function listening(child: ChildProcess): Promise<string> {
  return new Promise((done, fail) => {
    let stderr = "";
    child.stderr?.on("data", (chunk: Buffer) => {
      stderr += chunk.toString();
    });
    const lines = createInterface({ input: child.stdout! });
    const timer = setTimeout(() => {
      fail(new Error(`archgm serve did not start within ${startTimeout} ms:\n${stderr}`));
    }, startTimeout);
    lines.on("line", (line) => {
      const m = /\(listening on ([^)]+)\)/.exec(line);
      if (m !== null) {
        clearTimeout(timer);
        done(m[1]!);
      }
    });
    child.on("error", (err) => {
      clearTimeout(timer);
      fail(new Error(`archgm serve (${archgm}) did not start: ${err.message}; run make build`));
    });
    child.on("exit", (code) => {
      clearTimeout(timer);
      fail(new Error(`archgm serve exited with ${code} before listening:\n${stderr}`));
    });
  });
}

/** A stop for the server: SIGTERM, SIGKILL after stopTimeout, done once
 * the process has exited. */
function stopper(child: ChildProcess): () => Promise<void> {
  const exited = new Promise<void>((done) => {
    if (child.exitCode !== null || child.signalCode !== null) {
      done();
    } else {
      child.once("exit", () => done());
    }
  });
  return async () => {
    if (child.exitCode === null && child.signalCode === null) {
      child.kill("SIGTERM");
      const timer = setTimeout(() => child.kill("SIGKILL"), stopTimeout);
      await exited;
      clearTimeout(timer);
    }
    await exited;
  };
}
