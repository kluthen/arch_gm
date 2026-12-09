// The whole-game UI step (specification_whole_game_ui_step; v0.2 MS §12):
// the first scenario, first-server, played to its end in the browser as a
// learner plays it, on the game image started by tools/image-check.sh, whose
// address it reads from ARCHGM_E2E_URL (the fixtures' external address
// mode: their Content-Security-Policy check, not their server). Its briefing
// opened from home and the game started; a no-data rule on the app server's
// CPU set from the rule form; Run until, then x10,000; each firing
// acknowledged from the alert strip and the app server restarted from its
// Box tab; run to the end at x10,000; the result read. first-server crashes
// its app server twice (at night, recovering by itself; by day, until
// restarted), so the rule fires twice. make e2e never runs this spec.
// @test-link [[specification_whole_game_ui_step]]
// @test-link [[rule_whole_game_checks_by_hand]]
// @test-link [[user_story_learner_plays_in_the_browser]]
// @test-link [[req_ui_browsers_and_screens]]
import type { Page } from "@playwright/test";
import { expect, externalTest as test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const rule = "app-cpu-nodata";

/** How long the whole game may take, and one stretch of it at speed. */
const gameTimeout = 45 * 60_000;
const stretchTimeout = 20 * 60_000;

const speed = (page: Page) => page.getByRole("group", { name: "Speed" });
const option = (page: Page, name: string) => speed(page).getByRole("button", { name, exact: true });
const strip = (page: Page) => page.locator('[data-region="alert-strip"]');
const acknowledge = (page: Page) =>
  strip(page).getByRole("button", { name: `Acknowledge ${rule}` });
const boxTab = (page: Page) => page.locator('[data-box-tab="details"]');

/** What the game waits on: a firing to acknowledge, its end, or x1 released. */
async function waiting(page: Page): Promise<"firing" | "ended" | "x1" | "running"> {
  if (/\/result$/.test(new URL(page.url()).pathname)) return "ended";
  if ((await acknowledge(page).count()) > 0) return "firing";
  const x1 = option(page, "x1");
  if ((await x1.count()) > 0 && (await x1.getAttribute("aria-pressed")) === "true") return "x1";
  return "running";
}

/** Restarts the app server from its Box tab, selecting it on the map first. */
async function restartApp(page: Page): Promise<void> {
  const selected = boxTab(page).locator("h2", { hasText: "App server" });
  if ((await selected.count()) === 0) {
    await page
      .locator('[data-region="map"]')
      .getByRole("button", { name: /^App server,/ })
      .click();
    await expect(boxTab(page).locator("h2")).toHaveText("App server");
  }
  await boxTab(page).getByRole("button", { name: "Restart App server" }).click();
  await expect(boxTab(page).locator('[data-part="progress"] p')).toHaveText(/^Restarting/);
}

async function x10000(page: Page): Promise<void> {
  await option(page, "x10,000").click();
  await expect(option(page, "x10,000")).toHaveAttribute("aria-pressed", "true");
}

test("first-server is played to its end in the browser", async ({ page }) => {
  test.setTimeout(gameTimeout);

  // Home, the briefing, the start.
  await page.goto("/");
  await page.getByRole("link", { name: "Read the briefing: First server" }).click();
  await expect(page).toHaveURL(/\/scenarios\/first-server$/);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(/\/games\/first-server-\d+$/);
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();

  // A no-data rule on the app server's CPU, from the rule form.
  await page.getByRole("tab", { name: /^Alerts/ }).click();
  await page.getByRole("button", { name: "New rule", exact: true }).click();
  const form = page.getByRole("form", { name: "New alert rule" });
  await form.getByLabel("Watch").selectOption("app.cpu");
  await form.getByLabel("Condition").selectOption({ label: "has no data" });
  await expect(form.getByLabel("Value")).toHaveCount(0);
  await form.getByLabel("Rule id").fill(rule);
  await form.getByRole("button", { name: "Set rule" }).click();
  await expect(form).toHaveCount(0);
  await expect(page.locator(`li[data-rule="${rule}"]`)).toBeVisible();

  // Run until the end of the month, then x10,000 after each firing.
  await option(page, "Run until").click();
  await page
    .getByRole("dialog", { name: "Run until" })
    .getByRole("button", { name: "Run", exact: true })
    .click();
  await expect(option(page, "Run until")).toHaveAttribute("aria-pressed", "true");

  let firings = 0;
  for (;;) {
    await expect
      .poll(() => waiting(page), {
        timeout: stretchTimeout,
        intervals: [250, 500, 1000],
        message: "the game neither fired, ended nor came back to x1",
      })
      .not.toBe("running");
    // Once not running, it stays so until acted on.
    const state = await waiting(page);
    if (state === "ended") break;
    if (state === "firing") {
      firings++;
      await expect(strip(page).locator(".alert-row")).toContainText(rule);
      await acknowledge(page).click();
      await expect(acknowledge(page)).toHaveCount(0);
      await restartApp(page);
    }
    await x10000(page);
  }
  expect(firings, "the no-data rule fires at each of first-server's two crashes").toBe(2);

  // The result.
  await expect(page).toHaveURL(/\/games\/first-server-\d+\/result$/);
  const outcome = page.getByRole("heading", { level: 1 });
  await expect(outcome).toHaveAccessibleName("Won");
  for (const name of ["Objectives", "Customers", "Money"]) {
    await expect(page.getByRole("heading", { level: 2, name })).toBeVisible();
  }
  await page.getByRole("link", { name: "See the final game screen" }).click();
  await expect(page).toHaveURL(/\/games\/first-server-\d+$/);
  await expect(page.locator("[data-region=map]")).toBeVisible();
});
