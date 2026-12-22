// A site box in the Box tab (screens/box-details, Hardware;
// flows/repair-hardware, Rebuilding; flows/act-on-a-box, Progress and
// Completion), against a real archgm serve. On ui-rebuild, a disk swapped
// and the array rebuilt from the Box tab: the swap through its repair
// form, "Rebuild array" sent at once, the rebuild's bar and end read from
// the server's action, its notices, and its end shown when the server
// says so. On ui-no-data (the plan's H2), a box cut off behind a failed
// switch and a box down for its failed power supply read alike: the same
// "no data", the same Box tab and the same controls, the map's boxes the
// same. Each screen is scanned with axe; the fixtures fail any test whose
// page reports a Content-Security-Policy violation.
import type { Locator, Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<string> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
  return `${scenario}-1`;
}

const tab = (page: Page): Locator => page.locator('[data-box-tab="details"]');
const hardware = (page: Page): Locator => tab(page).locator('[data-part="hardware"]');

/** Selects the box on the map, unless it is the one selected. */
async function select(page: Page, label: string): Promise<void> {
  const title = tab(page).locator("h2");
  if ((await title.count()) > 0 && (await title.textContent()) === label) return;
  await page
    .locator('[data-region="map"]')
    .getByRole("button", { name: new RegExp(`^${label},`) })
    .click();
  await expect(title).toHaveText(label);
}

async function speed(page: Page, target: string): Promise<void> {
  await page
    .getByRole("group", { name: "Speed" })
    .getByRole("button", { name: target, exact: true })
    .click();
}

interface ServerState {
  time: string;
  boxes: { id: string; action: { kind: string; up_at: string } | null }[];
  inventory: { arrays: { box: string; state: string | null }[] }[];
}

async function serverState(page: Page, game: string): Promise<ServerState> {
  return page.evaluate(async (id) => {
    const r = await fetch(`/v1/games/${id}`);
    return (await r.json()) as ServerState;
  }, game);
}

/** "HH:MM:SS UTC" of an instant on the clock's day. */
const clockTime = (instant: string) => `${instant.slice(11, 19)} UTC`;

test.describe("a site box's hardware", () => {
  // @test-link [[req_ui_sites_and_hardware]]
  // @test-link [[rule_rebuild_array_action]]
  // @test-link [[rule_hardware_work_shown_on_box]]
  // @test-link [[rule_array_levels_and_states]]
  // @test-link [[rule_swap_part_action]]
  test("a disk swapped and the array rebuilt from the Box tab, to the rebuild's end", async ({
    page,
  }) => {
    const game = await start(page, "ui-rebuild");
    await select(page, "App server");
    await expect(hardware(page).locator('[data-part="site-line"] p')).toHaveText(
      "Site: The office · office",
    );
    const chip = hardware(page).locator('[data-part="array-state"]');
    await expect(chip).toHaveText("● OK");
    await expect(hardware(page).locator(".array-summary .data")).toHaveText("RAID 1 · 2 disks");
    await expect(tab(page).locator('[data-part="size"] .panel-figure')).toHaveText(
      "Owned, no hosting charge",
    );
    await expectAccessible(page);

    // The swap, by the player on site, through the repair form.
    await hardware(page).locator('[data-part-id="d1"] button[data-kind="swap_part"]').click();
    const form = hardware(page).locator('[data-part-id="d1"] .repair-form');
    await expect(form.locator('[data-by="self"] input')).toBeChecked();
    await expectAccessible(page);
    await form.locator('[data-part="confirm"]').click();
    await expect(form).toHaveCount(0);
    await expect(chip).toHaveText("△ DEGRADED");

    // Rebuild array: sent at once, its bar and end the server's action's.
    const rebuild = hardware(page).locator('[data-kind="rebuild_array"] button');
    await expect(rebuild).toHaveText("Rebuild array");
    await expect(rebuild).toHaveAccessibleName("Rebuild array of App server");
    await expect(rebuild).toHaveAccessibleDescription(
      "A rebuild takes hours and reads every other disk: a failure or an unreadable sector during it can lose the array.",
    );
    await rebuild.click();
    await expect(chip).toHaveText("○ REBUILDING");
    const state = await serverState(page, game);
    const action = state.boxes.find((b) => b.id === "app")?.action;
    expect(action?.kind).toBe("rebuild");
    const ends = clockTime(action!.up_at);
    await expect(hardware(page).locator(".array-summary .progress")).toHaveAttribute(
      "aria-valuetext",
      `Rebuild ends ${ends}`,
    );
    await expect(hardware(page).locator('[data-part="rebuild-end"]')).toHaveText(
      new RegExp(`^Rebuilding · ends ${ends} · .+ left$`),
    );
    // No progress line at the top: the box serves during a rebuild.
    await expect(tab(page).locator('[data-part="progress"]')).toHaveCount(0);
    await expect(page.locator('[data-region="notices-strip"]')).toContainText(
      "Rebuild of App server's array started",
    );
    await expectAccessible(page);

    // Its end, when the server says so.
    await speed(page, "x1000");
    await expect(page.locator('[data-region="notices-strip"]')).toContainText(
      "Rebuild of App server's array finished.",
      { timeout: 20_000 },
    );
    await expect(chip).toHaveText("● OK");
    await expect(hardware(page).locator(".array-summary .progress")).toHaveCount(0);
    await expect(hardware(page).locator('[data-part="rebuild-end"]')).toHaveCount(0);
    const after = await serverState(page, game);
    expect(after.boxes.find((b) => b.id === "app")?.action ?? null).toBeNull();
    expect(after.inventory[0]?.arrays.find((a) => a.box === "app")?.state).toBe("ok");
  });
});

/** The box's own words, as the other box would have them: label, id, kind, size, site, parts. */
const NAMES: Record<string, [RegExp, string][]> = {
  app: [
    [/App server/g, "BOX"],
    [/\bapp\b/g, "ID"],
    [/server/gi, "KIND"],
    [/tower-1/g, "SIZE"],
    [/The north office/g, "SITE"],
    [/\bd1\b/g, "DA"],
    [/\bd2\b/g, "DB"],
    [/\bp1\b/g, "PSU"],
  ],
  db: [
    [/Database/g, "BOX"],
    [/\bdb\b/g, "ID"],
    [/database/gi, "KIND"],
    [/tower-2/g, "SIZE"],
    [/The south office/g, "SITE"],
    [/\bd3\b/g, "DA"],
    [/\bd4\b/g, "DB"],
    [/\bp2\b/g, "PSU"],
  ],
};

const neutral = (box: string, text: string) =>
  (NAMES[box] ?? []).reduce((t, [from, to]) => t.replace(from, to), text);

/**
 * What the player sees of a box: the Box tab (but its history and its Data
 * section, which a box shows when it holds data, whatever failed) and its
 * controls, the map box.
 */
async function seen(page: Page, box: string, label: string) {
  await select(page, label);
  const details = tab(page);
  await expect(details.locator('[data-part="actions-loading"]')).toHaveCount(0);
  const panels = await details.evaluate((el) =>
    [...el.querySelectorAll<HTMLElement>(":scope > .panel")]
      .filter((p) => p.dataset.part !== "history" && p.dataset.part !== "data")
      .map((p) => p.innerText),
  );
  const controls = await details.evaluate((el) =>
    [...el.querySelectorAll<HTMLElement>("button, select, input, a[href]")]
      .filter((c) => c.closest('[data-part="history"], [data-part="data"]') === null)
      .map((c) => `${c.tagName} ${c.getAttribute("aria-label") ?? c.textContent?.trim() ?? ""}`),
  );
  const gauges = await details
    .locator('[data-part="gauges"] .gauge')
    .evaluateAll((els) => els.map((g) => (g as HTMLElement).innerText));
  const mapBox = page.locator(`[data-region="map"] [data-box="${box}"]`);
  const map = {
    name: (await mapBox.locator(".map-box-hit").getAttribute("aria-label")) ?? "",
    text: await mapBox.evaluate((el) => el.textContent?.replace(/\s+/g, " ").trim() ?? ""),
  };
  return {
    panels: panels.map((p) => neutral(box, p)),
    controls: controls.map((c) => neutral(box, c)),
    gauges,
    map: { name: neutral(box, map.name), text: neutral(box, map.text) },
  };
}

test.describe("unreachable and down alike (H2)", () => {
  // @test-link [[req_ui_sites_and_hardware]]
  // @test-link [[rule_restart_on_a_site_box]]
  test("a box behind a failed switch and a box with a failed power supply show the same", async ({
    page,
  }) => {
    const game = await start(page, "ui-no-data");
    // Both failures land a minute in; the next minutes' frames carry no data.
    await speed(page, "x100");
    await expect(async () => {
      const s = await serverState(page, game);
      expect(s.time >= "2027-01-04T00:04:00Z").toBe(true);
    }).toPass({ timeout: 15_000 });
    await speed(page, "x1");

    await expect(async () => {
      const app = await seen(page, "app", "App server");
      const db = await seen(page, "db", "Database");
      for (const g of [...app.gauges, ...db.gauges]) expect(g).toContain("no data");
      expect(app.gauges.length).toBeGreaterThan(0);
      expect(app).toEqual(db);
    }).toPass({ timeout: 20_000 });
    // The same controls: a restart and a rebuild on each, nothing telling them apart.
    await select(page, "Database");
    await expect(tab(page).getByRole("button", { name: "Restart Database" })).toBeVisible();
    await expect(hardware(page).locator('[data-part="array-state"]')).toHaveText("? NOT KNOWN");
    await expectAccessible(page);
  });
});
