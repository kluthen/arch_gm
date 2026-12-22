// Sites on the map and the player's location (screens/game, Map: Site
// frames; Cloud frame; Site with no box; Frame head; Location chip;
// Selection), against a real archgm serve: on ui-hardware, the office and
// the colo each a frame around its box, no cloud frame since no box is in
// the cloud, each site's network gear in its head and never as a box; on
// ui-sites (the database in the cloud, the colo holding no box), the cloud
// frame, the colo's head-only frame, and the player's location moving on a
// trip, from elsewhere to travelling to on the office. Each screen is
// scanned with axe; the fixtures fail any test whose page reports a
// Content-Security-Policy violation.
import type { Locator, Page } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

const map = (page: Page) => page.getByRole("group", { name: "Map", exact: true });
const frame = (page: Page, site: string) => map(page).locator(`g.map-site[data-site="${site}"]`);
const head = (page: Page, site: string) => frame(page, site).locator(".map-site-hit");
/** The head's words: the button's sibling, hidden from assistive technology. */
const words = (page: Page, site: string) =>
  frame(page, site).locator('.map-site-hit + g[aria-hidden="true"]');
const siteTab = (page: Page) => page.locator('[data-panel="site"]');
/** The head band: the frame's one pointer target. */
const band = (page: Page, site: string) => head(page, site).locator("rect.map-site-head");
const chip = (page: Page) => page.locator(".location-chip");

async function rect(l: Locator): Promise<{ x: number; y: number; width: number; height: number }> {
  const b = await l.boundingBox();
  if (b === null) throw new Error("not drawn");
  return b;
}

async function encloses(outer: Locator, inner: Locator): Promise<boolean> {
  const o = await rect(outer);
  const i = await rect(inner);
  return (
    i.x >= o.x && i.y >= o.y && i.x + i.width <= o.x + o.width && i.y + i.height <= o.y + o.height
  );
}

async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

test.describe("sites on the map", () => {
  // @test-link [[req_ui_sites_and_hardware]]
  // @test-link [[rule_map_laid_out_from_architecture]]
  test("frames each site's boxes with its gear", async ({ page, cli }) => {
    // The game is the CLI's; the browser watches it.
    json(await cli("new", "ui-hardware", "--json"));
    json(await cli("join", "--game", "ui-hardware-1", "--json"));
    await page.goto("/games/ui-hardware-1");
    await expect(page.locator('[data-region="banners"]')).toContainText("Watching.");

    // The office and the colo, each a frame around its box; no box in the
    // cloud, so no cloud frame.
    await expect(map(page).locator("g.map-site")).toHaveCount(2);
    await expect(map(page).locator('g.map-site[data-kind="cloud"]')).toHaveCount(0);
    const officeFrame = frame(page, "office").locator("rect.map-site");
    const coloFrame = frame(page, "colo").locator("rect.map-site");
    const app = map(page).locator('g[data-box="app"] .map-box');
    const db = map(page).locator('g[data-box="db"] .map-box');
    expect(await encloses(officeFrame, app)).toBe(true);
    expect(await encloses(coloFrame, db)).toBe(true);
    expect(await encloses(officeFrame, db)).toBe(false);
    // Frames share one top edge; the segment stands outside every frame.
    expect((await rect(officeFrame)).y).toBeCloseTo((await rect(coloFrame)).y, 0);
    const segment = map(page).locator(".map-segment");
    expect(await encloses(officeFrame, segment)).toBe(false);
    expect(await encloses(coloFrame, segment)).toBe(false);

    // The heads: kind, name, power when known, the gear as words, never
    // as boxes; the colo's power and line are not known, and say nothing.
    // The button holds the shapes only; the words follow it.
    await expect(head(page, "office").locator("text")).toHaveCount(0);
    await expect(words(page, "office")).toHaveAttribute("pointer-events", "none");
    await expect(words(page, "office").locator(".map-site-kind")).toHaveText("OFFICE");
    await expect(words(page, "office").locator(".map-site-name")).toHaveText("The office");
    await expect(words(page, "office").locator(".map-power")).toHaveText("Power on");
    await expect(words(page, "office").locator(".map-gear")).toHaveText(["Switch", "Line", "UPS"]);
    await expect(words(page, "colo").locator(".map-site-kind")).toHaveText("SHARED PREMISES");
    await expect(words(page, "colo").locator(".map-power")).toHaveAttribute(
      "data-power",
      "unknown",
    );
    await expect(words(page, "colo").locator(".map-power")).toHaveText("");
    await expect(words(page, "colo").locator(".map-gear")).toHaveText(["Line"]);
    await expect(words(page, "colo").locator(".map-gear")).toHaveAttribute(
      "data-status",
      "unknown",
    );
    await expect(map(page).locator(".map-box-hit")).toHaveCount(2);
    await expect(head(page, "office")).toHaveAttribute(
      "aria-label",
      /^The office, office, \d\d:\d\d local, power on, switch working, line working, UPS working\. Opens the Site tab\.$/,
    );
    await expect(map(page).locator(".map-box-hit").first()).toHaveAttribute(
      "aria-label",
      /^App server, server, on The office, size tower-1, /,
    );
    await scan(page);
  });

  // @test-link [[req_ui_sites_and_hardware]]
  // @test-link [[rule_player_location]]
  // @test-link [[rule_map_laid_out_from_architecture]]
  test("draws the cloud and a site with no box, and follows the player on a trip", async ({
    page,
    cli,
  }) => {
    json(await cli("new", "ui-sites", "--json"));
    json(await cli("join", "--game", "ui-sites-1", "--json"));
    await page.goto("/games/ui-sites-1");
    await expect(page.locator('[data-region="banners"]')).toContainText("Watching.");

    // The office around the app server, the cloud around the database, the
    // colo a head-only frame under the last column.
    const cloud = map(page).locator('g.map-site[data-kind="cloud"]');
    await expect(cloud).toHaveCount(1);
    await expect(cloud).toHaveText("CLOUD");
    await expect(cloud.locator('[role="button"]')).toHaveCount(0);
    const cloudFrame = cloud.locator("rect.map-site");
    const coloFrame = frame(page, "colo").locator("rect.map-site");
    const db = map(page).locator('g[data-box="db"] .map-box');
    expect(await encloses(cloudFrame, db)).toBe(true);
    expect(await encloses(frame(page, "office").locator("rect.map-site"), db)).toBe(false);
    const c = await rect(cloudFrame);
    const h = await rect(coloFrame);
    expect(h.x).toBeCloseTo(c.x, 0);
    expect(h.y).toBeGreaterThan(c.y + c.height);
    await expect(words(page, "colo").locator(".map-site-name")).toHaveText("The colo");
    await expect(map(page).locator(".map-box-hit").nth(1)).toHaveAttribute(
      "aria-label",
      /^Database, database, in the cloud, size db-1, /,
    );

    // Before the first trip, the player is elsewhere: a plain chip.
    await expect(chip(page)).toHaveText("You: elsewhere");
    await expect(chip(page)).toHaveAttribute("data-where", "elsewhere");
    await expect(map(page).locator(".map-site-here")).toHaveCount(0);

    // A trip in progress, its arrival the server's instant.
    json(await cli("act", "go_on_site", "office", "--game", "ui-sites-1", "--json"));
    await expect(chip(page)).toHaveAttribute("data-where", "travelling");
    await expect(chip(page)).toHaveText(/^You: travelling to The office · arrives \d\d:\d\d$/);
    await expect(
      page.getByRole("button", {
        name: /^You: travelling to The office · arrives \d\d:\d\d UTC\. Opens the Site tab\.$/,
      }),
    ).toBeVisible();
    await expect(map(page).locator(".map-site-here")).toHaveCount(0);

    // On arrival, the player is on the office, and its head says so.
    json(
      await cli(
        "speed",
        "max",
        "--until",
        "2027-01-04T02:00:00Z",
        "--game",
        "ui-sites-1",
        "--json",
      ),
    );
    await expect(chip(page)).toHaveText("You: at The office", { timeout: 30_000 });
    await expect(chip(page)).toHaveAttribute(
      "aria-label",
      "You: at The office. Opens the Site tab.",
    );
    await expect(words(page, "office").locator(".map-site-here")).toHaveText("◉ YOU ARE HERE");
    await expect(words(page, "colo").locator(".map-site-here")).toHaveCount(0);
    await expect(head(page, "office")).toHaveAttribute("aria-label", /, you are here, /);

    // The chip opens its site in the Site tab, selected on the map; the
    // head toggles its selection.
    await chip(page).click();
    await expect(head(page, "office")).toHaveAttribute("aria-pressed", "true");
    await expect(page.getByRole("tab", { name: "Site", exact: true })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await expect(chip(page)).toBeFocused();
    await expect(siteTab(page).locator("h2")).toHaveText("The office");
    await band(page, "office").click();
    await expect(head(page, "office")).toHaveAttribute("aria-pressed", "false");
    // A pointer on the head's words reaches the band under them: clicking
    // the colo's name opens the Site tab on the colo.
    const name = await rect(words(page, "colo").locator(".map-site-name"));
    await page.mouse.click(name.x + name.width / 2, name.y + name.height / 2);
    await expect(head(page, "colo")).toHaveAttribute("aria-pressed", "true");
    await expect(page.getByRole("tab", { name: "Site", exact: true })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await expect(siteTab(page).locator("h2")).toHaveText("The colo");
    await map(page).locator(".map-box-hit").first().click();
    await expect(head(page, "colo")).toHaveAttribute("aria-pressed", "false");

    await scan(page);
  });
});
