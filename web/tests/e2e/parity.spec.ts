// Parity (v0.2 MS §12; definition of done, item 5), against a real archgm
// serve: for each box, the actions the Box tab offers are exactly the
// actions listing's entries for it (kind, label, and a resize's sizes, in
// the listing's order), and "more options locked" shows when and only when
// the listing's more_locked is true; in the starting state and with an
// action of the player's in progress, on a scenario that locks an action
// and on one that locks none. The fixtures fail any test whose page
// reports a Content-Security-Policy violation.
// @test-link [[rule_ui_offers_exactly_the_listing]]
// @test-link [[rule_unavailable_actions_absent]]
// @test-link [[rule_ui_holds_no_rule]]
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

interface Entry {
  kind: string;
  target: string;
  label: string;
  params: Record<string, { type: string; values?: { id: string }[] }>;
}

interface Listing {
  actions: Entry[];
  more_locked: boolean;
}

/** An action as offered: its kind, its label, and a resize's sizes. */
interface Offered {
  kind: string;
  label: string;
  sizes: string[];
}

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<string> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
  return `${scenario}-1`;
}

/** The boxes of the map, by label. */
const BOXES = [
  { id: "app", label: "App server" },
  { id: "db", label: "Database" },
];

/** Selects the box on the map, unless it is the one selected (a second click deselects). */
async function select(page: Page, label: string): Promise<void> {
  const title = page.locator('[data-box-tab="details"] h2');
  if ((await title.count()) > 0 && (await title.textContent()) === label) return;
  await page
    .locator('[data-region="map"]')
    .getByRole("button", { name: new RegExp(`^${label},`) })
    .click();
  await expect(page.locator('[data-box-tab="details"] h2')).toHaveText(label);
}

/** The listing, read from the server as the page's origin. */
async function listing(page: Page, game: string): Promise<Listing> {
  return page.evaluate(async (id) => {
    const r = await fetch(`/v1/games/${id}/actions`);
    return (await r.json()) as Listing;
  }, game);
}

/** What the listing offers on a box. */
function expected(l: Listing, box: string): { actions: Offered[]; locked: boolean } {
  return {
    actions: l.actions
      .filter((a) => a.target === box)
      .map((a) => ({
        kind: a.kind,
        label: a.label,
        sizes: a.kind === "resize" ? (a.params.size?.values ?? []).map((s) => s.id) : [],
      })),
    locked: l.more_locked,
  };
}

/** What the Box tab offers on the selected box. */
async function offered(page: Page): Promise<{ actions: Offered[]; locked: boolean }> {
  const panel = page.locator('[data-box-tab="details"] [data-part="actions"]');
  await expect(panel.locator('[data-part="actions-loading"]')).toHaveCount(0);
  return panel.evaluate((el) => ({
    actions: [...el.querySelectorAll<HTMLElement>("[data-action]")].map((a) => {
      const kind = a.dataset.kind ?? "";
      const label =
        kind === "resize"
          ? (a.querySelector(".field-label")?.textContent ?? "")
          : (a.querySelector("button")?.textContent ?? a.querySelector("p")?.textContent ?? "");
      return {
        kind,
        label: label.trim(),
        sizes: [...a.querySelectorAll("option")].map((o) => o.value),
      };
    }),
    locked: el.querySelector('[data-part="locked"]') !== null,
  }));
}

/** Each box's offer equals the listing's, read again until both agree. */
async function expectParity(page: Page, game: string): Promise<void> {
  for (const box of BOXES) {
    await select(page, box.label);
    await expect(async () => {
      const [l, o] = await Promise.all([listing(page, game), offered(page)]);
      expect(o).toEqual(expected(l, box.id));
    }).toPass({ timeout: 10_000 });
  }
}

test.describe("parity with the actions listing", () => {
  test("in the starting state, with nothing locked", async ({ page }) => {
    const game = await start(page, "ui-quiet");
    await expectParity(page, game);
    const l = await listing(page, game);
    expect(l.more_locked).toBe(false);
    expect(l.actions.length).toBeGreaterThan(0);
    await expect(page.locator('[data-part="locked"]')).toHaveCount(0);
    await expectAccessible(page);
  });

  test("in the starting state, with an action locked", async ({ page }) => {
    const game = await start(page, "ui-locked");
    await expectParity(page, game);
    const l = await listing(page, game);
    expect(l.more_locked).toBe(true);
    await expect(page.locator('[data-part="locked"]')).toHaveText("⋯ More options locked");
    await expectAccessible(page);
  });

  for (const scenario of ["ui-quiet", "ui-locked"]) {
    test(`with the player's action in progress (${scenario})`, async ({ page }) => {
      const game = await start(page, scenario);
      await select(page, "App server");
      await page.getByRole("button", { name: "Restart App server" }).click();
      await expect(page.locator('[data-part="progress"] p')).toHaveText(
        /^Restarting · up at .* UTC$/,
      );
      // The listing omits the restarting box's actions; the tab follows it.
      await expect(async () => {
        const l = await listing(page, game);
        expect(l.actions.filter((a) => a.target === "app")).toEqual([]);
      }).toPass({ timeout: 10_000 });
      await expect(page.locator('[data-part="actions-none"]')).toHaveText(
        "Actions return when the box is up.",
      );
      await expectParity(page, game);
      await expectAccessible(page);
    });
  }
});
