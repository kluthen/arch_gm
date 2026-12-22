// The harness's own spec (v0.2 MS §6, §12): the UI loads from a real
// archgm serve with its headers, a playtest server serves none, and the
// fixtures and test scenarios do what later specs rely on.
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

// The headers of every UI response (MS §6).
const uiHeaders = {
  "content-security-policy":
    "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; " +
    "connect-src 'self'; base-uri 'none'; form-action 'none'; object-src 'none'; frame-ancestors 'none'",
  "x-content-type-options": "nosniff",
  "referrer-policy": "no-referrer",
  "x-frame-options": "DENY",
  "cross-origin-opener-policy": "same-origin",
  "cross-origin-resource-policy": "same-origin",
};

/** The JSON a successful archgm game … --json printed. */
function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

test.describe("the UI", () => {
  test("loads at / with its headers, and is accessible", async ({ page }) => {
    const assets: { url: string; headers: Record<string, string> }[] = [];
    page.on("response", (r) => {
      if (new URL(r.url()).pathname.startsWith("/assets/")) {
        assets.push({ url: r.url(), headers: r.headers() });
      }
    });
    const response = await page.goto("/");
    expect(response?.status()).toBe(200);
    const headers = response!.headers();
    expect(headers).toMatchObject({ ...uiHeaders, "cache-control": "no-cache" });
    await expect(page).toHaveTitle(/arch_gm/);
    await expect(page.locator("#app")).not.toBeEmpty();

    // The build's script and stylesheet, hashed, cached for good, with the
    // same headers: the UI is the built one, not the "UI not built" page.
    expect(assets.map((a) => new URL(a.url).pathname)).toEqual(
      expect.arrayContaining([expect.stringMatching(/\.js$/), expect.stringMatching(/\.css$/)]),
    );
    for (const a of assets) {
      expect(a.headers, a.url).toMatchObject({
        ...uiHeaders,
        "cache-control": "max-age=31536000, immutable",
      });
    }
    await expectAccessible(page);
  });

  test("answers any other path with its page, which routes it", async ({ page }) => {
    const response = await page.goto("/foo");
    expect(response?.status()).toBe(200);
    expect(response!.headers()).toMatchObject(uiHeaders);
    await expect(page).toHaveTitle("Page not found · arch_gm");
    await expect(page.getByRole("heading", { name: "Page not found" })).toBeVisible();
    await expectAccessible(page);
  });
});

test.describe("a playtest server", () => {
  test.use({ playtest: "ui-quiet" });

  test("serves no UI, and its API", async ({ request }) => {
    for (const path of ["/", "/foo", "/index.html", "/assets/index.js"]) {
      const r = await request.get(path);
      expect(r.status(), path).toBe(404);
      expect(await r.text(), path).not.toContain('id="app"');
    }
    const r = await request.get("/v1/scenarios");
    expect(r.status()).toBe(200);
    const { scenarios } = (await r.json()) as { scenarios: { id: string }[] };
    expect(scenarios.map((s) => s.id)).toEqual(["ui-quiet"]);
  });
});

// The checks below need no browser: they run on one project only.
test.describe("the fixtures", () => {
  test.beforeEach(({ browserName }) => {
    test.skip(browserName !== "chromium", "browser-independent");
  });

  test("serve the test scenarios, every one loading", async ({ request }) => {
    const { scenarios } = (await (await request.get("/v1/scenarios")).json()) as {
      scenarios: { id: string }[];
    };
    expect(scenarios.map((s) => s.id)).toEqual([
      "ui-accounts",
      "ui-alert",
      "ui-backup-marks",
      "ui-backups",
      "ui-crash",
      "ui-hardware",
      "ui-locked",
      "ui-more-boxes",
      "ui-no-data",
      "ui-offers",
      "ui-push",
      "ui-quiet",
      "ui-rebuild",
      "ui-renewal",
      "ui-repair",
      "ui-segments",
      "ui-short",
      "ui-sites",
      "ui-suppliers",
    ]);
  });

  test.describe("on an empty scenarios root", () => {
    test.use({ scenarios: "empty" });

    test("list no scenario", async ({ request }) => {
      const r = await request.get("/v1/scenarios");
      expect(r.status()).toBe(200);
      expect(((await r.json()) as { scenarios: unknown[] }).scenarios).toEqual([]);
    });
  });

  test("run the command line against the server, and stop it", async ({ cli, server, request }) => {
    expect(json(await cli("new", "ui-quiet", "--json"))).toMatchObject({ id: "ui-quiet-1" });
    expect(json(await cli("list", "--json"))).toMatchObject({
      games: [{ id: "ui-quiet-1", status: "stopped" }],
    });
    await server.stop();
    await expect(request.get("/v1/games")).rejects.toThrow();
    expect((await cli("list")).status).not.toBe(0);
  });

  test("ui-quiet offers every action, ui-locked says more are locked", async ({ cli }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("new", "ui-locked", "--json"));
    const quiet = json(await cli("actions", "--game", "ui-quiet-1", "--json"));
    const locked = json(await cli("actions", "--game", "ui-locked-1", "--json"));
    expect(quiet).toMatchObject({ more_locked: false });
    expect(locked).toMatchObject({ more_locked: true });
  });

  test("ui-alert fires an alert at x1 within seconds", async ({ cli }) => {
    json(await cli("new", "ui-alert", "--json"));
    json(await cli("join", "--json"));
    json(await cli("alert", "set", "low", "cash<100.00", "--json"));
    const started = Date.now();
    const wait = json(await cli("wait", "--timeout", "10s", "--json"));
    expect(wait).toMatchObject({ reason: "alert", alerts: [{ rule: "low", state: "firing" }] });
    expect(Date.now() - started).toBeLessThan(10_000);
  });

  test("ui-short ends within a minute at x10,000", async ({ cli }) => {
    json(await cli("new", "ui-short", "--json"));
    json(await cli("join", "--json"));
    json(await cli("speed", "10000", "--json"));
    const wait = json(await cli("wait", "--timeout", "60s", "--json"));
    expect(wait).toMatchObject({ reason: "ended", status: "ended" });
  });
});

test.describe("the browser", () => {
  // Firefox 159 (Playwright 1.65's) crashed the page's content process when
  // Playwright's own world and the page's both read an element's ARIA
  // element references, as a named role query then an axe scan do (ISS-001).
  test("lets a named role query and the page both read element references", async ({ page }) => {
    await page.setContent('<section aria-labelledby="h"><h2 id="h">Title</h2></section>');
    const region = page.getByRole("region", { name: "Title" });
    await expect(region).toHaveCount(1);
    const labels = await region.evaluateAll((els) =>
      els.map((e) => e.ariaLabelledByElements?.map((l) => l.id)),
    );
    expect(labels).toEqual([["h"]]);
    await expect(region).toHaveCount(1);
  });
});
