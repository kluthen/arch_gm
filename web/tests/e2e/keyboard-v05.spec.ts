// v0.5's keyboard-only pass (the release gate's H1): the lanes view and its
// panel, the Box tab's disk and data, the resize offer, the policy editor and
// the restore dialog, each driven with page.keyboard alone (Tab, Shift+Tab,
// Enter, Space, Escape, the arrows): no click, no mouse, no .focus() after
// the page's load. Each test checks, against the screen's handoff ("Focus
// and Keyboard"): every control reachable and operable, the focus ring
// drawn, the Tab order, where focus lands on open and returns on close and
// Escape, and that the task completes.
// @test-link [[ui_game_screen_regions]]
import type { Locator, Page } from "@playwright/test";
import { expect, test } from "./fixtures";

test.use({ viewport: { width: 1920, height: 1080 } });

// ---- the keyboard's helpers: nothing here clicks or focuses ----

/** What the focused element is called: its aria-label, else its text, else its tag. */
async function who(page: Page): Promise<string> {
  return page.evaluate(() => {
    const e = document.activeElement as HTMLElement | SVGElement | null;
    if (e === null || e === document.body) return "(nothing)";
    const label = e.getAttribute("aria-label");
    if (label !== null && label !== "") return label;
    const text = (e as HTMLElement).innerText;
    if (typeof text === "string" && text.trim() !== "") return text.trim().split("\n")[0] ?? "";
    return e.tagName.toLowerCase();
  });
}

/** True when the locator's element is the focused one. */
async function isFocused(target: Locator): Promise<boolean> {
  return (
    (await target.count()) > 0 &&
    (await target.first().evaluate((e) => e === document.activeElement))
  );
}

/** Presses `key` (Tab by default) until the locator's element has focus. */
async function tabTo(page: Page, target: Locator, key = "Tab", max = 120): Promise<void> {
  for (let i = 0; i < max; i++) {
    if (await isFocused(target)) return;
    await page.keyboard.press(key);
  }
  throw new Error(`${key} ${max} times never reached ${String(target)}; on ${await who(page)}`);
}

/** Presses Tab once per expected name and checks where each lands. */
async function expectTabOrder(page: Page, names: (string | RegExp)[], key = "Tab"): Promise<void> {
  const seen: string[] = [];
  for (const name of names) {
    await page.keyboard.press(key);
    seen.push(await who(page));
    if (typeof name === "string" ? seen.at(-1) !== name : !name.test(seen.at(-1) ?? "")) {
      throw new Error(`${key} order: expected ${String(name)}, got [${seen.join(" | ")}]`);
    }
  }
}

/** The focus ring is drawn on the focused element (the map's ring is a rect inside the node). */
async function expectRing(page: Page): Promise<void> {
  const problem = await page.evaluate(() => {
    const e = document.activeElement as HTMLElement | SVGElement | null;
    if (e === null || e === document.body) return "nothing has focus";
    if (!e.matches(":focus-visible")) return "the focused element does not match :focus-visible";
    const ring = e.querySelector(".map-focus");
    if (ring !== null) {
      const s = getComputedStyle(ring);
      return s.stroke !== "none" && parseFloat(s.strokeWidth) > 0
        ? ""
        : "the map ring is not drawn";
    }
    // The element's own outline, or the row that draws it for a radio (.copy-row, .doer-option).
    for (
      let el: Element | null = e, depth = 0;
      el !== null && depth < 3;
      el = el.parentElement, depth++
    ) {
      const s = getComputedStyle(el);
      if (s.outlineStyle !== "none" && parseFloat(s.outlineWidth) > 0) return "";
      if (depth === 0 && s.boxShadow !== "none") return "";
    }
    return `no ring on ${e.tagName}`;
  });
  expect(problem, `focus ring on ${await who(page)}`).toBe("");
}

/**
 * Past the dialog's last control the page behind stays out of reach: the
 * modal dialog makes it inert, so Tab goes on to the browser's own controls
 * (nothing focused in the page) and back into the dialog, never to the page.
 */
async function expectPageBehindUnreachable(page: Page, dialog: Locator): Promise<void> {
  for (let i = 0; i < 3; i++) {
    await page.keyboard.press("Tab");
    const where = await dialog.evaluate((d) => {
      const a = document.activeElement;
      return a === null || a === document.body
        ? "browser"
        : d.contains(a)
          ? "dialog"
          : "page behind";
    });
    expect(where, `Tab ${i + 1} past the last control`).not.toBe("page behind");
  }
}

/** Tabs to the locator and checks the ring is drawn there. */
async function reach(page: Page, target: Locator, key = "Tab"): Promise<void> {
  await tabTo(page, target, key);
  await expectRing(page);
}

/** The scenario's start page, then Tab to "Start the game" and Enter. */
async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await reach(page, page.getByRole("button", { name: "Start the game" }));
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const map = (page: Page): Locator => page.getByRole("group", { name: "Map", exact: true });
const mapStop = (page: Page): Locator => map(page).locator('[tabindex="0"]');

/** The label of the map's focused node, to see a key move it. */
const nodeLabel = (page: Page): Promise<string> => who(page);

/**
 * Moves the map's roving focus to a box with Home, the arrows and nothing
 * else: each column from its top down, then Right to the next column.
 */
async function mapTo(page: Page, boxId: string): Promise<void> {
  await reach(page, mapStop(page));
  const onTarget = (): Promise<boolean> =>
    page.evaluate(
      (id) => document.activeElement?.closest("[data-box]")?.getAttribute("data-box") === id,
      boxId,
    );
  await page.keyboard.press("Home");
  for (let column = 0; column < 40; column++) {
    let before = "";
    while (before !== (before = await nodeLabel(page))) await page.keyboard.press("ArrowUp");
    for (;;) {
      if (await onTarget()) return;
      const here = await nodeLabel(page);
      await page.keyboard.press("ArrowDown");
      if ((await nodeLabel(page)) === here) break;
    }
    const here = await nodeLabel(page);
    await page.keyboard.press("ArrowRight");
    if ((await nodeLabel(page)) === here) break;
  }
  throw new Error(`the map's keys never reached ${boxId}`);
}

/** Selects a box on the map with the map's keys: Enter on its node. */
async function selectBox(page: Page, boxId: string, label: string): Promise<void> {
  await mapTo(page, boxId);
  await expectRing(page);
  await page.keyboard.press("Enter");
  await expect(page.locator('[data-box-tab="details"] h2')).toHaveText(label);
  // Focus stays on the map after the selection (screens/game, Map keys).
  expect(
    await page.evaluate(() =>
      document.activeElement?.closest("[data-box]")?.getAttribute("data-box"),
    ),
  ).toBe(boxId);
}

const boxTab = (page: Page): Locator => page.locator('[data-box-tab="details"]');

/** Tab from the map into the Box tab's panel and its first control, Deselect. */
async function intoBoxTab(page: Page): Promise<void> {
  await reach(page, boxTab(page).getByRole("button", { name: /^Deselect / }));
}

// ---- the lanes view and its panel ----

const bar = (page: Page): Locator => page.locator(".map-bar");
const panel = (page: Page): Locator => page.locator(".lanes-panel");
const viewSwitch = (page: Page): Locator => bar(page).getByRole("group", { name: "Map view" });

test.describe("H1: the lanes view and panel", () => {
  // @test-link [[rule_lanes_exist_without_monitoring]]
  test("switches to Lanes with the switch, reads the panel's order and returns to Boxes", async ({
    page,
  }) => {
    await start(page, "ui-more-boxes");
    const lanes = viewSwitch(page).getByRole("button", { name: "Lanes" });
    await reach(page, lanes);
    await page.keyboard.press("Enter");
    await expect(lanes).toHaveAttribute("aria-pressed", "true");
    await expect(panel(page)).toBeVisible();
    // Focus stays on the view switch, which now sits after the panel; the status says so.
    await expect(lanes).toBeFocused();
    await expectRing(page);
    await expect(page.getByRole("status").filter({ hasText: "Lanes view:" })).toHaveText(
      /^Lanes view: \d+ lanes, listed before the map\.$/,
    );

    // Shift+Tab to the panel's first stop; the Tab order is the DOM's from there.
    const collapse = panel(page).getByRole("button", { name: "Collapse the lanes panel" });
    await reach(page, collapse, "Shift+Tab");
    const colour = panel(page).getByRole("group", { name: "Colour by" });
    const rowButtons = panel(page).locator("li.lane-row button.lane-show");
    const rowNames = await rowButtons.evaluateAll((els) =>
      els.map((e) => e.getAttribute("aria-label") ?? ""),
    );
    expect(rowNames.length).toBe(10);
    await expectTabOrder(page, ["Segment", "Journey", ...rowNames]);
    await expectRing(page);
    // Then the map's roving stop, then the map bar: legend terms, the view switch, the dots toggle.
    await page.keyboard.press("Tab");
    expect(await isFocused(mapStop(page))).toBe(true);
    await expectRing(page);
    const terms: string[] = [];
    for (let i = 0; i < 10 && (await who(page)) !== "Boxes"; i++) {
      await page.keyboard.press("Tab");
      terms.push(await who(page));
    }
    expect(terms.slice(0, -1), "the legend's terms").toContain("not monitored");
    expect(terms.at(-1)).toBe("Boxes");
    await expectTabOrder(page, ["Lanes", "Moving dots"]);
    await expectRing(page);
    expect(await colour.count()).toBe(1);

    // Back to Boxes with the switch: the panel and the strands go, focus stays on the switch.
    await reach(page, viewSwitch(page).getByRole("button", { name: "Boxes" }), "Shift+Tab");
    await page.keyboard.press("Space");
    await expect(panel(page)).toHaveCount(0);
    await expect(map(page).locator("path.lane-strand")).toHaveCount(0);
    await expect(viewSwitch(page).getByRole("button", { name: "Boxes" })).toBeFocused();
    await expect(map(page).locator("path.map-line").first()).toBeVisible();
  });

  // @test-link [[rule_lanes_exist_without_monitoring]]
  test("Enter and Space toggle a route with focus kept, Escape hides it, the colour switch works", async ({
    page,
  }) => {
    await start(page, "ui-more-boxes");
    await reach(page, viewSwitch(page).getByRole("button", { name: "Lanes" }));
    await page.keyboard.press("Enter");
    await expect(panel(page)).toBeVisible();

    const checkout = panel(page).getByRole("button", { name: "Show route of Bakeries, Checkout" });
    await reach(page, checkout);
    await page.keyboard.press("Enter");
    await expect(checkout).toHaveAttribute("aria-pressed", "true");
    await expect(checkout).toBeFocused();
    await expect(map(page).locator('path.lane-strand[data-route="true"]')).toHaveCount(5);
    await expect(panel(page).locator("ol.lane-route-words li").first()).toHaveText("From Bakeries");
    await page.keyboard.press("Space");
    await expect(checkout).toHaveAttribute("aria-pressed", "false");
    await expect(checkout).toBeFocused();
    await expect(map(page).locator('path.lane-strand[data-route="true"]')).toHaveCount(0);

    // Up and Down are not captured by the list: the focus stays on the button.
    await page.keyboard.press("Space");
    await expect(checkout).toHaveAttribute("aria-pressed", "true");
    await page.keyboard.press("ArrowDown");
    await expect(checkout).toBeFocused();

    // Tab to the next row; its route replaces the first's.
    const next = panel(page)
      .getByRole("button", { name: /^Show route of .*Reports/ })
      .first();
    await reach(page, next);
    await page.keyboard.press("Enter");
    await expect(next).toHaveAttribute("aria-pressed", "true");
    await expect(checkout).toHaveAttribute("aria-pressed", "false");
    await expect(next).toBeFocused();
    // Escape on a pressed row hides the route; focus stays.
    await page.keyboard.press("Escape");
    await expect(next).toHaveAttribute("aria-pressed", "false");
    await expect(next).toBeFocused();
    await expect(map(page).locator('path.lane-strand[data-route="true"]')).toHaveCount(0);

    // The colour switch: Shift+Tab back to Journey, Enter regroups, focus stays.
    const journey = panel(page)
      .getByRole("group", { name: "Colour by" })
      .getByRole("button", { name: "Journey" });
    await reach(page, journey, "Shift+Tab");
    await page.keyboard.press("Enter");
    await expect(journey).toHaveAttribute("aria-pressed", "true");
    await expect(journey).toBeFocused();
    await expect(bar(page).locator(".legend-item").first()).toHaveText("Log in");
  });

  test("collapses and expands with focus kept on the button", async ({ page }) => {
    await start(page, "ui-more-boxes");
    await reach(page, viewSwitch(page).getByRole("button", { name: "Lanes" }));
    await page.keyboard.press("Enter");
    const collapse = panel(page).getByRole("button", { name: "Collapse the lanes panel" });
    await reach(page, collapse, "Shift+Tab");
    await page.keyboard.press("Enter");
    await expect(panel(page)).toHaveAttribute("data-collapsed", "true");
    const expand = panel(page).getByRole("button", { name: "Show the lanes panel" });
    await expect(expand).toBeFocused();
    await expectRing(page);
    await page.keyboard.press("Space");
    await expect(panel(page)).not.toHaveAttribute("data-collapsed", "true");
    await expect(collapse).toBeFocused();
  });

  test("a selected box narrows the lanes, Show all clears it and focus lands on the map's node", async ({
    page,
  }) => {
    await start(page, "ui-more-boxes");
    await reach(page, viewSwitch(page).getByRole("button", { name: "Lanes" }));
    await page.keyboard.press("Enter");
    await selectBox(page, "assets-1", "Catalogue images");
    const filter = panel(page).locator(".lanes-filter");
    await expect(filter).toContainText("Through Catalogue images");
    const showAll = filter.getByRole("button", { name: "Show all" });
    // "Show all" sits after the colour switch, before the rows' buttons.
    await reach(page, showAll, "Shift+Tab");
    await expectTabOrder(page, [/^Show route of /]);
    await expectTabOrder(page, ["Show all"], "Shift+Tab");
    await page.keyboard.press("Enter");
    await expect(filter).toHaveCount(0);
    await expect(page.locator('[data-box="assets-1"] .map-box-hit')).toBeFocused();
    await expectRing(page);
    await expect(map(page).locator('.lane-strand[data-dim="true"]')).toHaveCount(0);

    // Escape on the map deselects the box and clears the filter, focus kept on the node.
    await page.keyboard.press("Enter");
    await expect(filter).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(filter).toHaveCount(0);
    await expect(page.locator('[data-box="assets-1"] .map-box-hit')).toBeFocused();
  });
});

// ---- the Box tab's disk and data, and the resize offer ----

test.describe("H1: the Box tab's disk and data", () => {
  test("a database's gauges, data and disk history are read in the Tab order", async ({ page }) => {
    await start(page, "ui-more-boxes");
    await selectBox(page, "db-main-1", "Main database");
    // The Tab bar's Box tab, then the panel, then Deselect and the part's stops.
    await intoBoxTab(page);
    await expectRing(page);
    const gauges = boxTab(page).locator('[data-part="gauges"]');
    await expect(gauges.locator(".gauge-label")).toHaveText(["CPU", "MEM", "DISK"]);
    await expect(gauges.locator('[data-metric="disk"] .stat-sub')).toContainText("of 100 GB");

    // The data part's term tip opens on focus and Escape closes it, focus staying on the term.
    const dataTerm = boxTab(page)
      .locator('[data-part="data"]')
      .getByRole("button", { name: "DATA" });
    await reach(page, dataTerm);
    await expect(page.locator(".tip", { hasText: /data/i }).first()).toBeVisible();
    await expect(boxTab(page).locator('[data-part="data"] li')).toContainText("data.orders");
    await page.keyboard.press("Escape");
    await expect(page.locator(".tip")).toHaveCount(0);
    await expect(dataTerm).toBeFocused();
    // That Escape closed the tip first: the box is still selected.
    await expect(boxTab(page).locator("h2")).toHaveText("Main database");

    // Each chart's range toolbar is one Tab stop; the disk history's term tip names the metric.
    const diskTerm = boxTab(page).getByRole("button", { name: "Disk usage" });
    await reach(page, diskTerm);
    await page.keyboard.press("Tab");
    await expect(
      boxTab(page).locator('[data-part="history"]').getByRole("button", { name: "24 h" }).last(),
    ).toBeFocused();
    await expectRing(page);
  });

  test("with history, the disk's plot is a slider the arrows move, after its range toolbar", async ({
    page,
  }) => {
    await start(page, "ui-more-boxes");
    // Let minutes pass with the speed control's keys: three Rights to x1000, Enter; then back to x1.
    const speed = page.getByRole("group", { name: "Speed" });
    await reach(page, speed.locator('button[aria-pressed="true"]'));
    for (let i = 0; i < 3; i++) await page.keyboard.press("ArrowRight");
    await page.keyboard.press("Enter");
    await expect(page.locator(".clock-main")).not.toHaveText(/00:0\d:\d\d UTC$/);
    for (let i = 0; i < 3; i++) await page.keyboard.press("ArrowLeft");
    await page.keyboard.press("Enter");

    await selectBox(page, "db-main-1", "Main database");
    await intoBoxTab(page);
    const plot = boxTab(page).getByRole("slider", { name: /disk/i });
    await reach(
      page,
      boxTab(page).getByRole("toolbar", { name: /disk/i }).getByRole("button", { name: "24 h" }),
    );
    await page.keyboard.press("Tab");
    await expect(plot).toBeFocused();
    await expectRing(page);
    // On focus the cursor is on the last minute; the keys move it.
    const last = await plot.getAttribute("aria-valuenow");
    await page.keyboard.press("ArrowLeft");
    expect(Number(await plot.getAttribute("aria-valuenow"))).toBe(Number(last) - 1);
    await page.keyboard.press("Shift+ArrowLeft");
    expect(Number(await plot.getAttribute("aria-valuenow"))).toBe(Math.max(0, Number(last) - 61));
    await page.keyboard.press("Home");
    expect(await plot.getAttribute("aria-valuenow")).toBe("0");
    await page.keyboard.press("End");
    expect(await plot.getAttribute("aria-valuenow")).toBe(last);
    await expect(plot).toHaveAttribute("aria-valuetext", /\S/);
  });

  test("Deselect and Escape in the panel return focus to the box on the map", async ({ page }) => {
    await start(page, "ui-more-boxes");
    await selectBox(page, "db-main-1", "Main database");
    const node = page.locator('[data-box="db-main-1"] .map-box-hit');
    await intoBoxTab(page);
    await page.keyboard.press("Enter");
    await expect(boxTab(page)).toHaveCount(0);
    await expect(node).toBeFocused();
    await expectRing(page);
    await page.keyboard.press("Enter");
    await expect(boxTab(page).locator("h2")).toHaveText("Main database");
    // Escape from inside the panel deselects too, focus on the box's node.
    await reach(page, boxTab(page).getByRole("button", { name: "Restart Main database" }));
    await page.keyboard.press("Escape");
    await expect(boxTab(page)).toHaveCount(0);
    await expect(node).toBeFocused();
  });

  test("a NAS's DISK alone and object storage's 'not monitored' are readable from the map's keys", async ({
    page,
  }) => {
    await start(page, "ui-more-boxes");
    await selectBox(page, "nas-1", "Office NAS");
    await expect(boxTab(page).locator('[data-part="gauges"] .gauge-label')).toHaveText(["DISK"]);
    await selectBox(page, "assets-1", "Catalogue images");
    await expect(boxTab(page).locator('[data-part="gauges"]')).toContainText(
      "not monitored: no basic sensor reads object storage.",
    );
    await expect(boxTab(page).locator(".gauge")).toHaveCount(0);
    // No chart, so no stop for one: Tab after the size's terms leaves the panel.
    await intoBoxTab(page);
    for (
      let i = 0;
      i < 20 && (await boxTab(page).evaluate((t) => t.contains(document.activeElement)));
      i++
    ) {
      await page.keyboard.press("Tab");
    }
    expect(await boxTab(page).evaluate((t) => t.contains(document.activeElement))).toBe(false);
  });
});

test.describe("H1: the resize offer", () => {
  // @test-link [[rule_resize_offer_shows_disk_usage]]
  async function toResize(page: Page): Promise<{ review: Locator; size: Locator }> {
    await start(page, "ui-more-boxes");
    await selectBox(page, "db-main-1", "Main database");
    await intoBoxTab(page);
    const size = boxTab(page).getByRole("combobox", { name: "New size" });
    await reach(page, size);
    // The disk in use shows beside the sizes; the keys choose one.
    const offer = boxTab(page).locator('[data-kind="resize"]');
    await expect(offer.locator('[data-part="disk-in-use"]')).toContainText("Disk in use:");
    await page.keyboard.press("ArrowDown");
    const review = boxTab(page).getByRole("button", { name: "Review resize…" });
    await expectTabOrder(page, ["Review resize…"]);
    await expectRing(page);
    return { review, size };
  }

  test("Escape dismisses the offer's dialog, focus back on Review resize…", async ({ page }) => {
    const { review } = await toResize(page);
    await page.keyboard.press("Enter");
    const dialog = page.getByRole("dialog", { name: "Resize Main database" });
    await expect(dialog).toBeVisible();
    // Initial focus on Cancel; the tab order stays in the dialog: Cancel, Resize, round to Cancel.
    await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
    await expectRing(page);
    await expectTabOrder(page, ["Resize"]);
    await expectRing(page);
    await expectTabOrder(page, ["Cancel"]);
    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await expect(review).toBeFocused();
    await expect(boxTab(page).locator("h2")).toHaveText("Main database");

    // Cancel with the keyboard too.
    await page.keyboard.press("Enter");
    await expect(dialog).toBeVisible();
    await page.keyboard.press("Space");
    await expect(dialog).toHaveCount(0);
    await expect(review).toBeFocused();
  });

  test("accepts the offer with Resize, focus on the progress line", async ({ page }) => {
    await toResize(page);
    await page.keyboard.press("Enter");
    const dialog = page.getByRole("dialog", { name: "Resize Main database" });
    await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
    await expectTabOrder(page, ["Resize"]);
    await page.keyboard.press("Enter");
    await expect(dialog).toHaveCount(0);
    const line = boxTab(page).locator('[data-part="progress"] p');
    await expect(line).toHaveText(/^Resizing to /);
    await expect(line).toBeFocused();
  });
});

// ---- the policy editor ----

const backups = (page: Page): Locator => boxTab(page).locator('[data-part="box-backups"]');
const editor = (page: Page): Locator => page.locator('dialog[data-dialog="backup-policy"]');
const restore = (page: Page): Locator => page.locator('dialog[data-dialog="restore"]');

async function toBackups(page: Page): Promise<void> {
  await start(page, "ui-backups");
  await selectBox(page, "db", "Database");
  await intoBoxTab(page);
}

test.describe("H1: the policy editor", () => {
  // @test-link [[rule_backup_policy]]
  test("creates and saves a policy by keyboard, focus on Name, then on the new row", async ({
    page,
  }) => {
    await toBackups(page);
    // The backups part's Tab order: each policy row, then the part's buttons.
    const newPolicy = backups(page).getByRole("button", { name: "New policy…" });
    await reach(page, backups(page).getByRole("button", { name: "Back up now: ledger-full" }));
    await reach(page, newPolicy);
    await page.keyboard.press("Enter");
    await expect(editor(page).locator(".dialog-head")).toHaveText("New backup policy for Database");
    // On open: Name.
    const name = editor(page).getByLabel("Name");
    await expect(name).toBeFocused();
    await expectRing(page);
    // The name is prefilled (following What and Kind); Select all then type replaces it.
    await page.keyboard.press("Control+A");
    await page.keyboard.type("ledger-weekly");
    await expect(name).toHaveValue("ledger-weekly");

    // The tab order runs on through the settings to Cancel and Save, and stays in the dialog.
    const stops: string[] = [];
    for (let i = 0; i < 60; i++) {
      await page.keyboard.press("Tab");
      stops.push(await who(page));
      if (stops.at(-1) === "Save") break;
    }
    expect(stops.at(-1), stops.join(" | ")).toBe("Save");
    expect(stops.at(-2)).toBe("Cancel");
    expect(stops.filter((s) => s === "Cancel" || s === "Save").length).toBe(2);
    await expectRing(page);
    expect(await editor(page).evaluate((d) => d.contains(document.activeElement))).toBe(true);
    await page.keyboard.press("Enter");
    await expect(editor(page)).toHaveCount(0);
    await expect(backups(page).locator('[data-part="backups-status"]')).toHaveText(
      "Policy ledger-weekly saved.",
    );
    // A save accepted: focus on the saved policy's id once its row shows.
    await expect(backups(page).locator('[data-policy="ledger-weekly"] .policy-id')).toBeFocused();
  });

  test("a taken name is refused with focus on the Name field; Cancel returns to New policy…", async ({
    page,
  }) => {
    await toBackups(page);
    const newPolicy = backups(page).getByRole("button", { name: "New policy…" });
    await reach(page, newPolicy);
    await page.keyboard.press("Space");
    const name = editor(page).getByLabel("Name");
    await expect(name).toBeFocused();
    await page.keyboard.press("Control+A");
    await page.keyboard.type("ledger-full");
    await reach(page, editor(page).getByRole("button", { name: "Save" }));
    await page.keyboard.press("Enter");
    await expect(editor(page).locator('[data-field="name"] .field-error')).toHaveText(
      "A policy called ledger-full already exists. Choose another name.",
    );
    // Refused: focus moves to the first field marked.
    await expect(name).toBeFocused();
    await expectRing(page);
    await reach(page, editor(page).getByRole("button", { name: "Cancel" }));
    await page.keyboard.press("Enter");
    await expect(editor(page)).toHaveCount(0);
    await expect(newPolicy).toBeFocused();
  });

  test("Edit opens on What, the radiogroups are one stop each, Escape returns to Edit…", async ({
    page,
  }) => {
    await toBackups(page);
    const edit = backups(page).getByRole("button", { name: "Edit policy ledger-full" });
    await reach(page, edit);
    await page.keyboard.press("Enter");
    await expect(editor(page).locator(".dialog-head")).toHaveText("Edit policy ledger-full");
    // On open: What (the name is text), a control inside the What field.
    expect(
      await editor(page).evaluate((d) => {
        const a = document.activeElement;
        return a !== null && d.contains(a) && a.closest('[data-field="what"]') !== null;
      }),
    ).toBe(true);
    await expectRing(page);

    // Kind is one tab stop: the arrows move and check inside it, Tab leaves it.
    const kind = editor(page).locator('[data-field="kind"] [role="radiogroup"]');
    const checked = kind.locator('[role="radio"][aria-checked="true"]');
    await reach(page, checked);
    const checkedBefore = await who(page);
    await page.keyboard.press("ArrowRight");
    expect(await who(page)).not.toBe(checkedBefore);
    await expect(kind.locator('[role="radio"][aria-checked="true"]')).toHaveText(await who(page));
    await expect(kind.locator('[role="radio"][tabindex="0"]')).toHaveCount(1);
    await page.keyboard.press("ArrowLeft");
    expect(await who(page)).toBe(checkedBefore);
    await page.keyboard.press("Tab");
    expect(await kind.evaluate((k) => k.contains(document.activeElement))).toBe(false);
    await page.keyboard.press("Shift+Tab");
    expect(await who(page)).toBe(checkedBefore);

    // Past the last control, never the page behind; then Escape closes the dialog as Cancel.
    await reach(page, editor(page).getByRole("button", { name: "Save" }));
    await expectPageBehindUnreachable(page, editor(page));
    // Focus returns to Edit….
    await page.keyboard.press("Escape");
    await expect(editor(page)).toHaveCount(0);
    await expect(edit).toBeFocused();
  });

  test("destinations: Add moves focus to the new row's select, Remove to a neighbour's", async ({
    page,
  }) => {
    await toBackups(page);
    await reach(page, backups(page).getByRole("button", { name: "Edit policy ledger-full" }));
    await page.keyboard.press("Enter");
    const rows = editor(page).locator(".dest-row");
    const before = await rows.count();
    await reach(page, editor(page).locator('[data-part="add-dest"]'));
    await expectRing(page);
    await page.keyboard.press("Enter");
    await expect(rows).toHaveCount(before + 1);
    // Add: focus on the new row's select.
    expect(
      await rows
        .last()
        .evaluate(
          (r) => r.contains(document.activeElement) && document.activeElement?.tagName === "SELECT",
        ),
    ).toBe(true);
    // Remove (the row's own button), reached by Tab: focus on a neighbouring row's select.
    const remove = rows.last().locator("[data-dest-remove]");
    await reach(page, remove);
    await expectRing(page);
    await page.keyboard.press("Enter");
    await expect(rows).toHaveCount(before);
    expect(
      await editor(page).evaluate(
        (d) => d.contains(document.activeElement) && document.activeElement?.tagName === "SELECT",
      ),
    ).toBe(true);
  });

  test("a destination moves down with focus on the moved row's other button", async ({ page }) => {
    await toBackups(page);
    await reach(page, backups(page).getByRole("button", { name: "Edit policy ledger-full" }));
    await page.keyboard.press("Enter");
    const rows = editor(page).locator(".dest-row");
    const first = await rows.nth(0).locator("select").inputValue();
    const down = rows.nth(0).locator("[data-dest-down]");
    await reach(page, down);
    await expectRing(page);
    await page.keyboard.press("Enter");
    // The row is now last: it has no Move down; focus moved to its Move up.
    await expect(rows.nth(1).locator("select")).toHaveValue(first);
    await expect(rows.nth(1).locator("[data-dest-up]")).toBeFocused();
    await page.keyboard.press("Space");
    await expect(rows.nth(0).locator("select")).toHaveValue(first);
    await expect(rows.nth(0).locator("[data-dest-down]")).toBeFocused();
  });

  // @test-link [[rule_backup_policy]]
  test("Delete policy… asks with focus on Keep it; Escape closes the ask, then the dialog", async ({
    page,
  }) => {
    await toBackups(page);
    const edit = backups(page).getByRole("button", { name: "Edit policy ledger-full" });
    await reach(page, edit);
    await page.keyboard.press("Enter");
    const del = editor(page).getByRole("button", { name: "Delete policy…" });
    await reach(page, del);
    await page.keyboard.press("Enter");
    const keep = editor(page).getByRole("button", { name: "Keep it" });
    await expect(keep).toBeFocused();
    await expectRing(page);
    await page.keyboard.press("Escape");
    await expect(keep).toHaveCount(0);
    await expect(editor(page)).toBeVisible();
    await expect(del).toBeFocused();
    // Ask again, Keep it by the keyboard; then Escape closes the dialog, focus on Edit….
    await page.keyboard.press("Enter");
    await expect(keep).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(del).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(editor(page)).toHaveCount(0);
    await expect(edit).toBeFocused();

    // Delete accepted: focus moves to the part's "Backups" heading.
    await page.keyboard.press("Enter");
    await reach(page, editor(page).getByRole("button", { name: "Delete policy…" }));
    await page.keyboard.press("Enter");
    await expect(editor(page).getByRole("button", { name: "Keep it" })).toBeFocused();
    await expectTabOrder(page, ["Delete"], "Shift+Tab");
    await page.keyboard.press("Enter");
    await expect(editor(page)).toHaveCount(0);
    await expect(backups(page).locator('[data-part="backups-status"]')).toHaveText(
      "Policy ledger-full deleted.",
    );
    await expect(backups(page).locator("h3")).toBeFocused();
  });
});

test.describe("H1: the backups part", () => {
  test("Copies and runs opens and closes with Enter and Space, focus kept", async ({ page }) => {
    await toBackups(page);
    const row = backups(page).locator('[data-policy="ledger-full"]');
    const toggle = row.locator('[data-part="copies-toggle"]');
    await reach(page, toggle);
    await page.keyboard.press("Enter");
    await expect(toggle).toHaveAttribute("aria-expanded", "true");
    await expect(toggle).toBeFocused();
    await expect(row.locator('[data-part="copies-body"]')).toBeVisible();
    await page.keyboard.press("Space");
    await expect(toggle).toHaveAttribute("aria-expanded", "false");
    await expect(toggle).toBeFocused();
  });

  test("Open on a held copy's source selects that box, focus on the rail's panel", async ({
    page,
  }) => {
    await start(page, "ui-backups");
    await selectBox(page, "backups", "Backups");
    await intoBoxTab(page);
    const held = backups(page).locator('[data-part="held-copies"]');
    await expect(held).toBeVisible();
    const open = held.getByRole("button", { name: /^Open / });
    await reach(page, open.first());
    await page.keyboard.press("Enter");
    // The source box is selected; focus on the tab panel, not left on a control that has gone.
    await expect(boxTab(page).locator("h2")).not.toHaveText("Backups");
    expect(await page.evaluate(() => document.activeElement?.getAttribute("role"))).toBe(
      "tabpanel",
    );
  });

  test("Back up now runs a policy and says so, focus staying in the policy's row", async ({
    page,
  }) => {
    await toBackups(page);
    const row = backups(page).locator('[data-policy="ledger-full"]');
    const now = backups(page).getByRole("button", { name: "Back up now: ledger-full" });
    await reach(page, now);
    await page.keyboard.press("Enter");
    await expect(backups(page).locator('[data-part="backups-status"]')).toHaveText(
      "Backup of ledger-full started.",
    );
    // Focus stays on the button while the listing offers it; when the run is in progress it
    // leaves and focus moves to the row's id.
    await expect.poll(() => row.evaluate((r) => r.contains(document.activeElement))).toBe(true);
  });
});

// ---- the restore dialog ----

test.describe("H1: the restore dialog", () => {
  test("opens on the checked copy, keeps the Tab order, Escape returns to Restore…", async ({
    page,
  }) => {
    await toBackups(page);
    const button = backups(page).getByRole("button", { name: "Restore Database" });
    await reach(page, button);
    await page.keyboard.press("Enter");
    await expect(restore(page)).toBeVisible();
    // On open: the checked radio of What.
    expect(
      await restore(page).evaluate((d) => {
        const a = document.activeElement as HTMLInputElement | null;
        return a !== null && d.contains(a) && a.type === "radio" && a.checked;
      }),
    ).toBe(true);
    await expectRing(page);
    const stops: string[] = [];
    for (let i = 0; i < 30; i++) {
      await page.keyboard.press("Tab");
      stops.push(await who(page));
      if (stops.at(-1) === "Restore") break;
    }
    expect(stops.at(-1), stops.join(" | ")).toBe("Restore");
    expect(stops.at(-2)).toBe("Cancel");
    await expectRing(page);
    await expectPageBehindUnreachable(page, restore(page));
    await page.keyboard.press("Escape");
    await expect(restore(page)).toHaveCount(0);
    await expect(button).toBeFocused();
  });

  // @test-link [[rule_restore_button]]
  test("starts a restore into this box with Enter, focus on the progress line", async ({
    page,
  }) => {
    await toBackups(page);
    await reach(page, backups(page).getByRole("button", { name: "Restore Database" }));
    await page.keyboard.press("Space");
    await expect(restore(page)).toBeVisible();
    await reach(page, restore(page).locator('[data-part="send"]'));
    await expect(restore(page).locator('[data-part="send"]')).toHaveText("Restore");
    await page.keyboard.press("Enter");
    await expect(restore(page)).toHaveCount(0);
    const line = boxTab(page).locator('[data-part="restore-progress"] [data-part="progress-text"]');
    await expect(line).toContainText("Restoring The ledger");
    await expect(line).toBeFocused();
  });

  // @test-link [[rule_restore_button]]
  test("starts a test into the spare database with the arrows; focus returns to Restore…", async ({
    page,
  }) => {
    await toBackups(page);
    const button = backups(page).getByRole("button", { name: "Restore Database" });
    await reach(page, button);
    await page.keyboard.press("Enter");
    // Choose "Spare database (a test…)" by the arrows of the Into group: one stop, the arrows move and check.
    const spare = restore(page).getByLabel(/Spare database \(a test/);
    await reach(page, restore(page).locator('[data-field="into"] input[type="radio"]:checked'));
    await page.keyboard.press("ArrowDown");
    await expect(spare).toBeChecked();
    // Focus stays on the radio the player moved; the Mode fieldset leaves with no focus taken.
    await expect(spare).toBeFocused();
    await expect(restore(page).locator('[data-field="mode"]')).toHaveCount(0);
    await reach(page, restore(page).locator('[data-part="send"]'));
    await expect(restore(page).locator('[data-part="send"]')).toHaveText("Start test");
    await page.keyboard.press("Enter");
    await expect(restore(page)).toHaveCount(0);
    await expect(backups(page).locator('[data-part="backups-status"]')).toHaveText(
      "Test started on Spare database.",
    );
    await expect(button).toBeFocused();
  });
});
