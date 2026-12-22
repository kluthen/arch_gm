// H1 (v0.3 build plan, "Measurements and hand checks"): a keyboard-only
// pass of v0.3's new screens and states, the offers tab and its
// confirmations, a contract segment's accounts (active and lost) and the
// next 30 days, on the UI fixtures ui-offers, ui-accounts and ui-renewal.
// After the first page load every step is a key press (Tab, Shift+Tab,
// Enter, Space, Escape, the arrow keys, Home, End); nothing is clicked.
// Each test logs the tab stops it passed on its way ("H1 <screen> ...") so
// the run's output is the record. Not part of make e2e: see
// playwright.config.ts beside it.
import type { Page } from "@playwright/test";
import { expect, test } from "../e2e/fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

interface Focused {
  tag: string;
  role: string;
  name: string;
  part: string;
  tab: string;
  inMap: boolean;
  inSpeed: boolean;
}

/** What has the focus: its tag, role, accessible name as far as the page says it, and where it is. */
async function focused(page: Page): Promise<Focused> {
  return page.evaluate(() => {
    const el = document.activeElement as HTMLElement | null;
    if (el === null || el === document.body) {
      return { tag: "body", role: "", name: "", part: "", tab: "", inMap: false, inSpeed: false };
    }
    const labelledby = el.getAttribute("aria-labelledby");
    const byId =
      labelledby === null
        ? ""
        : labelledby
            .split(/\s+/)
            .map((id) => document.getElementById(id)?.textContent ?? "")
            .join(" ");
    const name = (el.getAttribute("aria-label") ?? (byId || el.textContent || ""))
      .replace(/\s+/g, " ")
      .trim()
      .slice(0, 80);
    return {
      tag: el.tagName.toLowerCase(),
      role: el.getAttribute("role") ?? "",
      name,
      part: el.closest("[data-part]")?.getAttribute("data-part") ?? "",
      tab: el.getAttribute("data-tab") ?? "",
      inMap: el.closest('[data-region="map"]') !== null,
      inSpeed: el.closest('[role="group"][aria-label="Speed"]') !== null,
    };
  });
}

const show = (f: Focused) => `${f.tag}${f.role ? `[${f.role}]` : ""} "${f.name}"`;

/**
 * Presses Tab (or Shift+Tab) until the focus satisfies want, at most max
 * times; returns the stops passed, the last one the target. Fails naming
 * the stops when it never gets there.
 */
async function tabTo(
  page: Page,
  what: string,
  want: (f: Focused) => boolean,
  opts: { back?: boolean; max?: number } = {},
): Promise<string[]> {
  const stops: string[] = [];
  const max = opts.max ?? 120;
  for (let i = 0; i < max; i++) {
    const f = await focused(page);
    if (i > 0 && want(f)) return stops;
    await page.keyboard.press(opts.back === true ? "Shift+Tab" : "Tab");
    const now = await focused(page);
    stops.push(show(now));
    if (want(now)) return stops;
  }
  throw new Error(
    `H1: ${what} not reached by keyboard in ${max} presses; stops: ${stops.join(" → ")}`,
  );
}

/** Moves within the focused roving control with ArrowRight until want, then returns. */
async function arrowTo(page: Page, what: string, want: (f: Focused) => boolean): Promise<void> {
  await page.keyboard.press("Home");
  for (let i = 0; i < 20; i++) {
    if (want(await focused(page))) return;
    await page.keyboard.press("ArrowRight");
  }
  throw new Error(`H1: ${what} not reached with the arrow keys`);
}

const named = (name: string | RegExp) => (f: Focused) =>
  typeof name === "string" ? f.name === name : name.test(f.name);

/** Chooses a speed from the keyboard: Tab to the control, arrows to the option, Enter. */
async function setSpeed(page: Page, option: string): Promise<void> {
  if (!(await focused(page)).inSpeed) await tabTo(page, "the speed control", (f) => f.inSpeed);
  await arrowTo(page, `the speed option ${option}`, (f) => f.inSpeed && f.name.startsWith(option));
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("group", { name: "Speed" }).getByRole("button", { name: option, exact: true }),
  ).toHaveAttribute("aria-pressed", "true");
}

/** Selects a rail tab from the keyboard: Tab to the tab bar, then the arrow keys. */
async function selectTab(page: Page, tab: string): Promise<void> {
  if ((await focused(page)).role !== "tab")
    await tabTo(page, "the tab bar", (f) => f.role === "tab");
  await arrowTo(page, `the ${tab} tab`, (f) => f.role === "tab" && f.tab === tab);
  await expect(page.locator(`[data-region="rail-tabs"] [data-tab="${tab}"]`)).toHaveAttribute(
    "aria-selected",
    "true",
  );
}

/** Opens a scenario's briefing and starts its game from the keyboard. */
async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await tabTo(page, "Start the game", named("Start the game"));
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const log = (screen: string, what: string, detail: unknown) =>
  console.log(
    `H1 ${screen} ${what} ${typeof detail === "string" ? detail : JSON.stringify(detail)}`,
  );

test.describe("H1, keyboard only", () => {
  // @test-link [[req_ui_game_screen]]
  test("the offers tab: read, confirm, keep deciding, accept, decline, details", async ({
    page,
  }) => {
    const screen = "offers";
    await start(page, "ui-offers");
    await setSpeed(page, "x10,000");
    await expect(page.locator(".speed-reason")).toHaveText("Dropped to x1: an offer arrived.", {
      timeout: 15_000,
    });

    // The notice's "Read the offer", reached by Tab from the speed control.
    let stops = await tabTo(page, "Read the offer", named(/^Read the offer/));
    log(screen, "to Read the offer", stops);
    await page.keyboard.press("Enter");
    const offersTab = page.locator('[data-region="rail-tabs"] [data-tab="offers"]');
    await expect(offersTab).toHaveAttribute("aria-selected", "true");
    const hartley = page.locator('.offer-card[data-offer="hartley"]');
    await expect(hartley.locator("h4")).toBeFocused();
    log(screen, "read the offer", "the Offers tab selected, the offer's title focused");

    // Accept opens the confirmation on Keep deciding; Escape closes it, back on Accept.
    stops = await tabTo(page, "Accept", named(/^Accept the offer/));
    log(screen, "to Accept", stops);
    await page.keyboard.press("Enter");
    const confirm = hartley.locator('[data-part="offer-confirm"]');
    await expect(confirm.getByRole("button", { name: "Keep deciding" })).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(confirm).toHaveCount(0);
    await expect(hartley.getByRole("button", { name: /^Accept the offer/ })).toBeFocused();
    log(screen, "Escape in the confirmation", "closed, focus back on Accept");

    // Keep deciding by Enter: the same.
    await page.keyboard.press("Enter");
    await expect(confirm.getByRole("button", { name: "Keep deciding" })).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(confirm).toHaveCount(0);
    await expect(hartley.getByRole("button", { name: /^Accept the offer/ })).toBeFocused();
    log(screen, "Keep deciding by Enter", "closed, focus back on Accept");

    // Accept for real, with Space on the confirmation's Accept: the design
    // puts it before Keep deciding, so it is one Shift+Tab back.
    await page.keyboard.press("Enter");
    stops = await tabTo(page, "the confirmation's Accept", named("Accept"), { back: true });
    log(screen, "to the confirmation's Accept (Shift+Tab)", stops);
    await page.keyboard.press("Space");
    const accepted = page.locator(
      '[data-part="offers-answered"] .offer-card[data-offer="hartley"]',
    );
    await expect(accepted).toHaveAttribute("data-status", "accepted");
    await expect(accepted.locator('[data-part="details-toggle"]')).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(accepted.locator('[data-part="details-toggle"]')).toHaveAttribute(
      "aria-expanded",
      "true",
    );
    await page.keyboard.press("Space");
    await expect(accepted.locator('[data-part="details-toggle"]')).toHaveAttribute(
      "aria-expanded",
      "false",
    );
    log(screen, "accepted", "focus on its Details toggle; Enter and Space toggle it");

    // The second offer, declined from the keyboard, Shift+Tab back to the speed control.
    await tabTo(page, "the speed control", (f) => f.inSpeed, { back: true });
    await setSpeed(page, "x10,000");
    const kiosk = page.locator('[data-part="offers-open"] .offer-card[data-offer="kiosk"]');
    await expect(kiosk).toHaveCount(1, { timeout: 15_000 });
    await expect(page.locator(".speed-reason")).toHaveText("Dropped to x1: an offer arrived.");
    stops = await tabTo(page, "Decline", named(/^Decline the offer/));
    log(screen, "to Decline", stops);
    await page.keyboard.press("Enter");
    const confirmKiosk = kiosk.locator('[data-part="offer-confirm"]');
    await expect(confirmKiosk.getByRole("button", { name: "Keep deciding" })).toBeFocused();
    stops = await tabTo(page, "the confirmation's Decline", named("Decline"), { back: true });
    log(screen, "to the confirmation's Decline (Shift+Tab)", stops);
    await page.keyboard.press("Enter");
    const declined = page.locator('[data-part="offers-answered"] .offer-card[data-offer="kiosk"]');
    await expect(declined).toHaveAttribute("data-status", "declined");
    await expect(declined.locator('[data-part="details-toggle"]')).toBeFocused();
    log(screen, "declined", "focus on its Details toggle");

    // The tab bar: Offers reached with the arrow keys.
    await selectTab(page, "alerts");
    await selectTab(page, "offers");
    log(screen, "tab bar", "Alerts then Offers selected with Home and ArrowRight");
  });

  // @test-link [[req_ui_game_screen]]
  test("accounts and the next 30 days: the Customers tab, Show all, Costs", async ({ page }) => {
    const screen = "accounts";
    await start(page, "ui-accounts");
    // The outlook comes at 00:05 UTC: x100 from the keyboard, then x1.
    await setSpeed(page, "x100");
    const firms = page.locator("section#segment-firms");
    await selectTab(page, "customers");
    const acme = firms.locator('#accounts-firms li[data-account="acme"]');
    await expect(acme.locator('[data-part="outlook"]')).toHaveText("Renewal outlook: △ AT RISK", {
      timeout: 15_000,
    });
    await setSpeed(page, "x1");
    log(
      screen,
      "accounts",
      "Customers selected by the arrow keys; Acme & Co's outlook at risk shown",
    );

    // Into the panel: every tab stop up to the next 30 days' Show all.
    await selectTab(page, "customers");
    const stops = await tabTo(page, "the next 30 days' Show all", (f) =>
      /^Show all \d+ movements$/.test(f.name),
    );
    log(screen, "panel tab stops to Show all movements", stops);
    const more = page.locator('[data-part="show-all-upcoming"]');
    const rows = page.locator('table[data-table="upcoming"] tbody tr');
    await expect(rows).toHaveCount(10);
    await page.keyboard.press("Enter");
    await expect(more).toHaveText("Show fewer");
    await expect(more).toBeFocused();
    expect(await rows.count()).toBeGreaterThan(10);
    await page.keyboard.press("Space");
    await expect(more).toHaveText(/^Show all \d+ movements$/);
    await expect(more).toBeFocused();
    await expect(rows).toHaveCount(10);
    log(screen, "next 30 days", "Enter shows all, Space shows fewer, focus stays on the button");

    // The map: a segment opens the Customers tab from the keyboard.
    await selectTab(page, "costs");
    await tabTo(page, "the map", (f) => f.inMap && f.tag === "g", { back: true });
    let seen = "";
    const nodes: string[] = [];
    await page.keyboard.press("Home");
    for (const key of [
      "ArrowDown",
      "ArrowDown",
      "ArrowDown",
      "ArrowRight",
      "ArrowDown",
      "ArrowRight",
    ]) {
      const f = await focused(page);
      nodes.push(`${f.name.slice(0, 40)} (${key})`);
      if (/^Accounting firms/i.test(f.name)) {
        seen = f.name;
        break;
      }
      await page.keyboard.press(key);
    }
    log(screen, "map nodes visited", nodes);
    expect(seen, "the contract segment on the map, by the arrow keys").not.toBe("");
    await page.keyboard.press("Enter");
    await expect(page.locator('[data-region="rail-tabs"] [data-tab="customers"]')).toHaveAttribute(
      "aria-selected",
      "true",
    );
    log(screen, "map segment", `"${seen}" opened the Customers tab with Enter`);
  });

  // @test-link [[req_ui_game_screen]]
  test("a lost account: the Lost part during play, then the result's accounts", async ({
    page,
  }) => {
    const screen = "renewal";
    await start(page, "ui-renewal");
    await selectTab(page, "customers");
    await setSpeed(page, "x10,000");
    const lostPart = page.locator('section#segment-firms [data-part="lost-accounts"]');
    await expect(lostPart).toContainText("Oakwood Partners", { timeout: 30_000 });
    await setSpeed(page, "x1");
    const lost = await lostPart.evaluate((s) =>
      s.textContent?.replace(/\s+/g, " ").trim().slice(0, 300),
    );
    log(screen, "lost part", lost ?? "");
    await selectTab(page, "customers");
    const stops = await tabTo(page, "the end of the Customers panel", (f) => f.role === "tab", {
      max: 60,
    }).catch((e: Error) => [e.message]);
    log(screen, "panel tab stops", stops);

    // To the end, then the result, read by Tab.
    await setSpeed(page, "x10,000");
    await expect(page).toHaveURL(/\/games\/ui-renewal-1\/result$/, { timeout: 90_000 });
    const resultStops: string[] = [];
    for (let i = 0; i < 25; i++) {
      await page.keyboard.press("Tab");
      const f = await focused(page);
      resultStops.push(show(f));
      if (f.tag === "body") break;
    }
    log(screen, "result tab stops", resultStops);
    await expect(
      page.locator("li.account-item").filter({ hasText: "Oakwood Partners" }),
    ).toContainText("for other reasons");
  });
});
