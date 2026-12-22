// The map for any number of boxes (screens/game, Map: Columns; Third
// party; Compact form; Fit), against a real archgm serve of ui-more-boxes:
// the six-box map along the call depth with its third party under the
// segments, the box form the fit chose and the player's own, and the
// drawing scrolled and dragged, never zoomed.
// @test-link [[rule_dots_decorative_until_monitored]]
// @test-link [[ui_game_screen_regions]]
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

async function start(page: Page, scenario = "ui-more-boxes"): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const map = (page: Page) => page.getByRole("group", { name: "Map", exact: true });
const box = (page: Page, id: string) => map(page).locator(`g[data-box="${id}"] .map-box-hit`);
const scroller = (page: Page) => page.locator(".map-scroller");

async function x(page: Page, id: string): Promise<number> {
  const b = await box(page, id).boundingBox();
  if (b === null) throw new Error(`${id} not drawn`);
  return b.x;
}

test.describe("the map for more boxes", () => {
  // @test-link [[rule_map_laid_out_from_architecture]]
  // @test-link [[rule_map_nodes_and_lines]]
  test("lays the boxes out by call depth, the third party under the segments", async ({ page }) => {
    await start(page);
    await expect(box(page, "api-gateway-1")).toBeVisible();
    // Depth: the gateway and the catalogue's storage, then its services, then the data.
    const gateway = await x(page, "api-gateway-1");
    expect(await x(page, "assets-1")).toBeCloseTo(gateway, 0);
    const service = await x(page, "service-a-1");
    expect(service).toBeGreaterThan(gateway);
    expect(await x(page, "service-b-1")).toBeCloseTo(service, 0);
    const data = await x(page, "db-main-1");
    expect(data).toBeGreaterThan(service);
    expect(await x(page, "db-auth-1")).toBeCloseTo(data, 0);
    // The third party is a node of the first column, not a button, and no tab stop.
    const third = map(page).locator("g.map-third-party-node");
    await expect(third).toHaveCount(1);
    await expect(third).toContainText("THIRD PARTY");
    await expect(third).toContainText("Payment provider");
    await expect(third).toContainText("Inbound events");
    await expect(third.locator("rect.map-third-party")).toBeVisible();
    // Its line is in the map's description.
    await expect(map(page)).toHaveAccessibleDescription(
      /Payment provider, third party, to API gateway, not monitored\./,
    );
    // The disk gauge stands on the databases and the NAS, not on a server.
    await expect(box(page, "db-main-1")).toHaveAttribute("aria-label", /DISK/);
    await expect(box(page, "api-gateway-1")).not.toHaveAttribute("aria-label", /DISK/);
    // Cloud object storage has no gauge: it says it is not monitored.
    await expect(box(page, "assets-1")).toHaveAttribute(
      "aria-label",
      /Catalogue images, object storage, in the cloud.*Not monitored\./,
    );
    await expect(box(page, "nas-1")).toHaveAttribute(
      "aria-label",
      /Office NAS, NAS, on The office/,
    );
    await expectAccessible(page);
  });

  test("draws the compact form on the player's word, and keeps it", async ({ page }) => {
    await page.setViewportSize({ width: 1920, height: 1080 });
    await start(page);
    const key = page.locator(".map-key");
    const form = key.getByRole("group", { name: "Box form" });
    await form.getByRole("button", { name: "Full" }).click();
    const before = await box(page, "db-main-1").boundingBox();
    await form.getByRole("button", { name: "Compact" }).click();
    await expect(map(page).locator('.map-box-hit[data-form="compact"]')).toHaveCount(8);
    const after = await box(page, "db-main-1").boundingBox();
    expect(after?.width ?? 0).toBeLessThan(before?.width ?? 0);
    // No line tag in the compact form; the key and the description say it.
    await expect(map(page).locator("text.map-line-tag")).toHaveCount(0);
    // The accessible name is the full box's.
    await expect(box(page, "db-main-1")).toHaveAttribute("aria-label", /Main database, database/);
    await form.getByRole("button", { name: "Full" }).click();
    await expect(map(page).locator('.map-box-hit[data-form="compact"]')).toHaveCount(0);
    await expect(map(page).locator("text.map-line-tag").first()).toBeVisible();
  });

  test("draws a map of v0.4's size in the full form", async ({ page }) => {
    await start(page, "ui-quiet");
    const form = page.locator(".map-key").getByRole("group", { name: "Box form" });
    await expect(form.getByRole("button", { name: "Full" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await expect(map(page).locator('.map-box-hit[data-form="compact"]')).toHaveCount(0);
  });

  test("scrolls a drawing that does not fit, drags it, and never zooms", async ({ page }) => {
    await page.setViewportSize({ width: 1000, height: 600 });
    await start(page);
    // Too large at --map-scale-min: the fit chose the compact form, and the scroller scrolls.
    const key = page.locator(".map-key");
    const form = key.getByRole("group", { name: "Box form" });
    await expect(form.getByRole("button", { name: "Compact" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await form.getByRole("button", { name: "Full" }).click();
    const s = scroller(page);
    await expect(s).toHaveAttribute("data-pannable", "true");
    const scrolls = await s.evaluate((el) => el.scrollWidth > el.clientWidth);
    expect(scrolls).toBe(true);
    // A drag on the canvas, not on a node, pans it.
    const view = await s.boundingBox();
    if (view === null) throw new Error("no scroller");
    // The canvas' margin left of the first column, inside the scroller. The drag goes right,
    // inside the window (Firefox drops pointer events past its left edge), from a scroller
    // already scrolled to its far end.
    const end = await s.evaluate((el) => {
      el.scrollLeft = el.scrollWidth;
      return el.scrollLeft;
    });
    expect(end).toBeGreaterThan(10);
    await page.mouse.move(view.x + 8, view.y + 160);
    await page.mouse.down();
    await expect(s).toHaveAttribute("data-panning", "true");
    await page.mouse.move(view.x + 18, view.y + 100, { steps: 4 });
    await page.mouse.up();
    await expect(s).not.toHaveAttribute("data-panning", "true");
    const left = await s.evaluate((el) => el.scrollLeft);
    expect(left).toBeLessThan(end);
    // Focus on a node out of view scrolls it into view.
    await box(page, "db-auth-1").focus();
    const f = await box(page, "db-auth-1").boundingBox();
    const v = await s.boundingBox();
    expect((f?.x ?? 0) + (f?.width ?? 0)).toBeLessThanOrEqual((v?.x ?? 0) + (v?.width ?? 0) + 1);
  });
});
