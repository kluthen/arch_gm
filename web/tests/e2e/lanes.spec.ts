// The lanes view (screens/lanes; flows/read-the-lanes), against a real
// archgm serve of ui-more-boxes: the view switch, the strands along the
// lines with the legend's groups, the panel's rows with their "not
// monitored" reading slots, one route shown at a time on the map and in
// words, the lanes through a selected box, the colour switch, and the
// keyboard's way through the panel. No number of any lane's traffic is on
// the screen.
import type { Locator, Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1920, height: 1080 } });

async function start(page: Page): Promise<void> {
  await page.goto("/scenarios/ui-more-boxes");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(/\/games\/ui-more-boxes-1$/);
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const map = (page: Page) => page.getByRole("group", { name: "Map", exact: true });
const bar = (page: Page) => page.locator(".map-bar");
const panel = (page: Page) => page.locator(".lanes-panel");
const viewSwitch = (page: Page) => bar(page).getByRole("group", { name: "Map view" });
const box = (page: Page, id: string) => map(page).locator(`g[data-box="${id}"] .map-box-hit`);

async function openLanes(page: Page): Promise<void> {
  await start(page);
  await viewSwitch(page).getByRole("button", { name: "Lanes" }).click();
  await expect(panel(page)).toBeVisible();
}

test.describe("the lanes view", () => {
  test("opens on Boxes, switches to the lanes and back, the boxes where they stood", async ({
    page,
  }) => {
    await start(page);
    await expect(viewSwitch(page).getByRole("button", { name: "Boxes" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await expect(panel(page)).toHaveCount(0);
    await expect(map(page).locator("path.lane-strand")).toHaveCount(0);
    await bar(page)
      .getByRole("group", { name: "Box form" })
      .getByRole("button", { name: "Compact" })
      .click();
    const before = await box(page, "db-main-1").boundingBox();

    const lanes = viewSwitch(page).getByRole("button", { name: "Lanes" });
    await lanes.click();
    await expect(lanes).toHaveAttribute("aria-pressed", "true");
    await expect(panel(page)).toBeVisible();
    // The box form control is absent; the boxes stand where they stood, in the panel's width less.
    await expect(bar(page).getByRole("group", { name: "Box form" })).toHaveCount(0);
    await expect(map(page).locator("path.map-line")).toHaveCount(0);
    await expect(map(page).locator("path.lane-strand").first()).toBeVisible();
    await expect(page.getByRole("status").filter({ hasText: "Lanes view:" })).toHaveText(
      "Lanes view: 8 lanes, listed before the map.",
    );
    const inLanes = await box(page, "db-main-1").boundingBox();
    expect(inLanes?.width).toBeCloseTo(before?.width ?? 0, 0);

    await viewSwitch(page).getByRole("button", { name: "Boxes" }).click();
    await expect(panel(page)).toHaveCount(0);
    await expect(map(page).locator("path.lane-strand")).toHaveCount(0);
    await expect(map(page).locator("path.map-line").first()).toBeVisible();
  });

  // @test-link [[rule_dots_decorative_until_monitored]]
  test("draws the strands in the legend's groups at one width, with no number", async ({
    page,
  }) => {
    await openLanes(page);
    const legend = bar(page).locator("p.map-bar-legend");
    await expect(legend).toContainText("⊘ not monitored");
    await expect(legend.locator(".legend-item")).toHaveText([
      "Bakeries",
      "Accounting firms",
      "Internal traffic",
      "Third parties",
    ]);
    expect(await legend.innerText()).not.toMatch(/\d/);
    const strands = page.locator("svg.map-canvas path.lane-strand");
    const groups = await strands.evaluateAll((els) =>
      [...new Set(els.map((e) => e.getAttribute("data-group")))].sort(),
    );
    expect(groups).toEqual(["1", "2", "internal", "third"]);
    // Every strand is the same width, and the internal and third-party ones are patterned.
    const styles = await strands.evaluateAll((els) =>
      els.map((e) => {
        const s = getComputedStyle(e);
        return [e.getAttribute("data-group"), s.strokeWidth, s.strokeDasharray];
      }),
    );
    expect(new Set(styles.map(([, w]) => w)).size).toBe(1);
    expect(styles.find(([g]) => g === "internal")?.[2]).not.toBe("none");
    expect(styles.find(([g]) => g === "third")?.[2]).not.toBe("none");
    expect(styles.find(([g]) => g === "1")?.[2]).toBe("none");
    // Decorative dots travel along them, in the group's colour.
    await expect(map(page).locator("circle.lane-dot").first()).toBeVisible();
    await expectAccessible(page);
  });

  // @test-link [[rule_lanes_exist_without_monitoring]]
  test("lists the lanes by source, each reading 'not monitored'", async ({ page }) => {
    await openLanes(page);
    await expect(panel(page).getByRole("heading", { name: "Lanes" })).toBeVisible();
    await expect(panel(page).locator("li.lanes-group-caption")).toHaveText([
      "Customers",
      "Internal traffic",
      "Third parties",
    ]);
    const rows = panel(page).locator("li.lane-row");
    await expect(rows).toHaveCount(2 + 5 + 2 + 1);
    await expect(rows.first().locator(".lane-name")).toHaveText("Bakeries");
    await expect(rows.nth(1).locator(".lane-name")).toHaveText("Log in");
    await expect(rows.nth(1)).toHaveAttribute("data-depth", "1");
    await expect(panel(page).locator(".lane-reading")).toHaveText(
      Array(await rows.count()).fill("⊘ not monitored"),
    );
    await expect(panel(page).getByText("Payment provider: inbound events")).toBeVisible();
    expect(await panel(page).locator("ol.lanes-list").innerText()).not.toMatch(/\d/);
    await expectAccessible(page);
  });

  // @test-link [[rule_lanes_exist_without_monitoring]]
  test("shows one route at a time, on the map and in words", async ({ page }) => {
    await openLanes(page);
    const checkout = panel(page).getByRole("button", { name: "Show route of Bakeries, Checkout" });
    await checkout.click();
    await expect(checkout).toHaveAttribute("aria-pressed", "true");
    await expect(map(page).locator('path.lane-strand[data-route="true"]')).toHaveCount(5);
    await expect(map(page).locator("g.lane-order")).toHaveCount(5);
    await expect(map(page).locator('g.lane-order[data-box="api-gateway-1"]')).toHaveText("1");
    // The strands off the route are dimmed; the boxes keep their marks and nothing is selected.
    expect(await map(page).locator('.lane-strand[data-dim="true"]').count()).toBeGreaterThan(0);
    await expect(map(page).locator('.map-box-hit[aria-pressed="true"]')).toHaveCount(0);
    const words = panel(page).locator("ol.lane-route-words li");
    await expect(words.first()).toHaveText("From Bakeries");
    await expect(words.nth(1)).toHaveText("1 API gateway");
    await expect(words.nth(2)).toContainText(", from API gateway");
    await expect(words).toHaveCount(6);
    await expect(page.getByRole("status").filter({ hasText: "Route of" })).toHaveText(
      /^Route of Bakeries, Checkout, shown: 5 calls, through API gateway, .*Main database\.$/,
    );

    // Another row's button shows its route in place of this one's.
    const reports = panel(page).getByRole("button", {
      name: "Show route of Accounting firms, Reports",
    });
    await reports.click();
    await expect(checkout).toHaveAttribute("aria-pressed", "false");
    await expect(reports).toHaveAttribute("aria-pressed", "true");
    await expect(map(page).locator('path.lane-strand[data-route="true"]')).toHaveCount(3);
    await expect(panel(page).locator("ol.lane-route-words")).toHaveCount(1);

    // Pressed again, hidden.
    await reports.click();
    await expect(map(page).locator('path.lane-strand[data-route="true"]')).toHaveCount(0);
    await expect(map(page).locator('.lane-strand[data-dim="true"]')).toHaveCount(0);
    await expect(page.getByRole("status").filter({ hasText: "Route hidden." })).toBeVisible();
  });

  test("shows a segment's journeys together, and Escape on the button hides the route", async ({
    page,
  }) => {
    await openLanes(page);
    const bakeries = panel(page).getByRole("button", {
      name: "Show route of Bakeries",
      exact: true,
    });
    await bakeries.focus();
    await page.keyboard.press("Enter");
    await expect(bakeries).toHaveAttribute("aria-pressed", "true");
    await expect(bakeries).toBeFocused();
    const words = panel(page).locator("ol.lane-route-words");
    await expect(words).toContainText("Checkout");
    await expect(words).toContainText("Catalogue images");
    await page.keyboard.press("Escape");
    await expect(bakeries).toHaveAttribute("aria-pressed", "false");
    await expect(bakeries).toBeFocused();
    await expect(map(page).locator('path.lane-strand[data-route="true"]')).toHaveCount(0);
  });

  // @test-link [[ui_game_screen_regions]]
  test("narrows to the lanes through a selected box, and Show all deselects it", async ({
    page,
  }) => {
    await openLanes(page);
    await box(page, "assets-1").click();
    await expect(page.getByRole("tab", { name: "Box" })).toHaveAttribute("aria-selected", "true");
    const filter = panel(page).locator(".lanes-filter");
    await expect(filter).toContainText("Through Catalogue images");
    const listed = panel(page).locator('li.lane-row:not([data-outside="true"])');
    await expect(listed.locator(".lane-name")).toHaveText(["Bakeries", "Catalogue images"]);
    // Strands of groups with no lane through the box are dimmed.
    expect(await map(page).locator('.lane-strand[data-dim="true"]').count()).toBeGreaterThan(0);
    // The Tab order: the panel's stops come before the map's.
    await filter.getByRole("button", { name: "Show all" }).click();
    await expect(filter).toHaveCount(0);
    await expect(box(page, "assets-1")).toBeFocused();
    await expect(map(page).locator('.lane-strand[data-dim="true"]')).toHaveCount(0);

    // A box no lane reaches.
    await box(page, "nas-1").click();
    await expect(panel(page).locator('li.lane-row:not([data-outside="true"])')).toHaveCount(1);
    // Escape on the map deselects it and clears the filter.
    await page.keyboard.press("Escape");
    await expect(filter).toHaveCount(0);
  });

  test("regroups by journey, and collapses to its head", async ({ page }) => {
    await openLanes(page);
    const colour = panel(page).getByRole("group", { name: "Colour by" });
    await colour.getByRole("button", { name: "Journey" }).click();
    await expect(colour.getByRole("button", { name: "Journey" })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await expect(bar(page).locator(".legend-item")).toHaveText([
      "Log in",
      "Checkout",
      "Catalogue images",
      "Other customers",
      "Internal traffic",
      "Third parties",
    ]);
    await colour.getByRole("button", { name: "Segment" }).click();
    await expect(bar(page).locator(".legend-item").first()).toHaveText("Bakeries");

    // The collapse button's tip opens just below the button, never at the window's corner.
    const tipBelow = async (button: Locator, text: string) => {
      await button.hover();
      const tip = page.locator(".tip", { hasText: text });
      await expect(tip).toBeVisible();
      const b = await button.boundingBox();
      const t = await tip.boundingBox();
      expect(t!.y).toBeGreaterThanOrEqual(b!.y + b!.height);
      expect(t!.y).toBeLessThan(b!.y + b!.height + 24);
      expect(Math.abs(t!.x - b!.x)).toBeLessThan(40);
    };
    const collapse = panel(page).getByRole("button", { name: "Collapse the lanes panel" });
    await tipBelow(collapse, "Collapse");
    await collapse.click();
    await expect(panel(page)).toHaveAttribute("data-collapsed", "true");
    const expand = panel(page).getByRole("button", { name: "Show the lanes panel" });
    await expect(expand).toBeFocused();
    await expect(expand).toHaveAttribute("aria-expanded", "false");
    await expect(panel(page).locator("li.lane-row").first()).toBeHidden();
    await page.mouse.move(0, 400);
    await tipBelow(expand, "Lanes");
    await expand.click();
    await expect(panel(page)).not.toHaveAttribute("data-collapsed", "true");
  });
});
