// The map and the notices strip (screens/game, Map; Notices Strip;
// flows/act-on-a-box, Selecting a Box; Deselecting; motion.md, Decorative
// Dots; Reduced Motion), against a real archgm serve: the architecture
// drawn along the journey, selection by pointer and keyboard, a crashed
// box showing "no data" and no down state, the player's restart in
// progress, the dots at a fixed tempo whatever the game's speed and still
// under reduced motion, and the notices worded by the UI; several
// segments fanning in to the server, a segment an offer activates laid out
// at once, and the size it unlocks offered in the Box tab (Map: Fan-in;
// Segment appearing; screens/box-details: Unlocked in place). Each screen
// is scanned with axe; the fixtures fail any test whose page reports a
// Content-Security-Policy violation.
import type { Locator, Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const map = (page: Page) => page.getByRole("group", { name: "Map", exact: true });
const box = (page: Page, label: string) =>
  map(page).locator(`.map-box-hit[aria-label^="${label},"]`);
/** A box's drawing: its button, and over it its words, gauges and progress. */
const drawn = (page: Page, id: string) => map(page).locator(`g[data-box="${id}"]`);
const segment = (page: Page) => map(page).locator(".map-segment-hit");
const tab = (page: Page, name: string) => page.getByRole("tab", { name, exact: true });
const option = (page: Page, name: string) =>
  page.getByRole("group", { name: "Speed" }).getByRole("button", { name, exact: true });

async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

async function left(l: Locator): Promise<number> {
  const b = await l.boundingBox();
  if (b === null) throw new Error("not drawn");
  return b.x;
}

/** The first dot's distance along its line, in the drawing's units, modulo the dots' spacing. */
async function dotPhase(page: Page): Promise<number> {
  return page.evaluate(() => {
    const line = document.querySelector<SVGPathElement>(".map-line");
    const dot = document.querySelector<SVGCircleElement>(".map-dot");
    if (line === null || dot === null) throw new Error("no line or dot");
    const start = /^M(\S+) (\S+)/.exec(line.getAttribute("d") ?? "");
    const x0 = Number(start?.[1]);
    const gap = Number.parseFloat(
      getComputedStyle(document.documentElement).getPropertyValue("--flow-dot-gap"),
    );
    return (Number(dot.getAttribute("cx")) - x0) % gap;
  });
}

/** How far the dots travel in a real interval, in the drawing's units. */
async function travel(page: Page, ms: number): Promise<number> {
  const a = await dotPhase(page);
  await page.waitForTimeout(ms);
  const b = await dotPhase(page);
  return (b - a + 28) % 28;
}

test.describe("the map", () => {
  // @test-link [[rule_map_laid_out_from_architecture]]
  test("draws the architecture along the journey, and selects a box by pointer and keyboard", async ({
    page,
  }) => {
    await start(page, "ui-quiet");
    const app = box(page, "App server");
    const db = box(page, "Database");
    // No data until the first minute is sampled.
    await expect(drawn(page, "app").locator(".gauge").first()).toHaveAttribute(
      "data-state",
      "nodata",
    );
    await option(page, "x100").click();
    await expect(drawn(page, "app").locator(".gauge").first()).not.toHaveAttribute(
      "data-state",
      "nodata",
    );
    await option(page, "x1").click();
    await expect(segment(page)).toHaveAttribute(
      "aria-label",
      /^Bakeries, self-serve segment, 10 customers, local time \d\d:\d\d\. Opens the Customers tab\.$/,
    );
    await expect(app).toHaveAttribute(
      "aria-label",
      /^App server, server, size vm-1, 1 vCPU, 2 GB\. CPU \d+%, range \d+ to \d+%\. MEM \d+%, range \d+ to \d+%\. No alert\.$/,
    );
    await expect(db).toHaveAttribute(
      "aria-label",
      /^Database, database, size db-1, 1 vCPU, 2 GB\./,
    );
    // Left to right along the journey: the segment, then the boxes in the order requests reach them.
    expect(await left(segment(page))).toBeLessThan(await left(app));
    expect(await left(app)).toBeLessThan(await left(db));
    await expect(drawn(page, "app").locator(".gauge")).toHaveCount(2);
    await expect(drawn(page, "app").locator(".gauge-label")).toHaveText(["CPU", "MEM"]);
    // Every line is marked not monitored, and the map's description reads them.
    await expect(map(page).locator(".map-line-tag")).toHaveText([
      "⊘ not monitored",
      "⊘ not monitored",
    ]);
    await expect(page.locator("[data-region=map] p.visually-hidden")).toHaveText(
      "Lines, in the direction of requests: Bakeries to App server, not monitored. App server to Database, not monitored.",
    );
    await expect(page.locator(".map-key")).toContainText(
      "⊘ no data · ⊘ not monitored · ▲ firing · △ acknowledged",
    );
    await scan(page);

    // Pointer: a click selects and shows the Box tab; a click on the selected box deselects it.
    await app.click();
    await expect(app).toHaveAttribute("aria-pressed", "true");
    await expect(app).toHaveAttribute("data-selected", "true");
    await expect(tab(page, "Box")).toHaveAttribute("aria-selected", "true");
    await db.click();
    await expect(db).toHaveAttribute("aria-pressed", "true");
    await expect(app).toHaveAttribute("aria-pressed", "false");
    await db.click();
    await expect(db).toHaveAttribute("aria-pressed", "false");
    await expect(map(page).locator("[data-selected=true]")).toHaveCount(0);
    await expect(tab(page, "Box")).toHaveAttribute("aria-selected", "true");

    // Keyboard: one Tab stop; arrows move, Enter or Space toggles, Escape deselects.
    await tab(page, "Costs").click();
    await segment(page).focus();
    await page.keyboard.press("ArrowRight");
    await expect(app).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(app).toHaveAttribute("aria-pressed", "true");
    await expect(tab(page, "Box")).toHaveAttribute("aria-selected", "true");
    await expect(app).toBeFocused();
    await expect(map(page).locator("[tabindex='0']")).toHaveCount(1);
    await page.keyboard.press("Escape");
    await expect(app).toHaveAttribute("aria-pressed", "false");
    await page.keyboard.press("End");
    await expect(db).toBeFocused();
    await page.keyboard.press(" ");
    await expect(db).toHaveAttribute("aria-pressed", "true");
    await page.keyboard.press("Home");
    await expect(segment(page)).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(tab(page, "Customers")).toHaveAttribute("aria-selected", "true");
    await expect(segment(page)).toBeFocused();
    // Not kept across a reload.
    await page.reload();
    await expect(box(page, "Database")).toHaveAttribute("aria-pressed", "false");
  });

  // @test-link [[rule_no_data_never_looks_like_zero]]
  // @test-link [[rule_absent_data_is_data]]
  // @test-link [[rule_ui_reads_player_view_only]]
  test("shows a crashed box as no data, never as zero or down, and the player's restart in progress", async ({
    page,
  }) => {
    await start(page, "ui-crash");
    const app = box(page, "App server");
    const cpu = drawn(page, "app").locator(".gauge").first();
    // The first minute's sample, before the crash at 00:02.
    await option(page, "x10").click();
    await expect(cpu).not.toHaveAttribute("data-state", "nodata", { timeout: 20_000 });
    await expect(cpu.locator(".gauge-value")).toHaveText(/^\d+%$/);
    await option(page, "x100").click();
    // No data from the crash's first full minute down.
    await expect(cpu).toHaveAttribute("data-state", "nodata", { timeout: 20_000 });
    await option(page, "x1").click();
    await expect(cpu.locator(".gauge-value")).toHaveText("⊘ no data");
    await expect(cpu.locator(".gauge-fill")).toHaveCount(0);
    await expect(app).toHaveAttribute("aria-label", /CPU no data\. MEM no data\. No alert\.$/);
    // No down state: the box looks as any box, its data blank.
    await expect(app).not.toHaveAttribute("data-busy", /.*/);
    await expect(drawn(page, "app")).not.toContainText(/down|crash/i);
    await expect(app).not.toHaveAttribute("aria-label", /down|crash/i);
    await expect(drawn(page, "db").locator(".gauge").first()).not.toHaveAttribute(
      "data-state",
      "nodata",
    );
    await scan(page);

    // The player's own restart shows its progress on the box.
    const status = await page.evaluate(async () => {
      const r = await fetch("/v1/games/ui-crash-1/actions", {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify({ kind: "restart", target: "app", params: {} }),
      });
      return r.status;
    });
    expect(status).toBe(200);
    await expect(app).toHaveAttribute("data-busy", "true");
    await expect(drawn(page, "app").locator(".map-progress-label")).toHaveText("Restarting");

    await expect(
      drawn(page, "app").getByRole("progressbar", { includeHidden: true }),
    ).toHaveAttribute("aria-valuetext", /^Up at \d\d:\d\d:\d\d UTC$/);
    await expect(app).toHaveAttribute("aria-label", /Restarting, up at \d\d:\d\d:\d\d UTC\.$/);
    // The notice, worded by the UI from its fields.
    await expect(page.locator(".notice-row").first()).toContainText(
      /Restart of App server started\. It is due up at \d\d:\d\d:\d\d UTC\./,
    );
  });
});

/**
 * The map's drawing, measured in its own units: whether any two nodes
 * overlap, the fanned lines, the trunk's x, and the one tag's left edge.
 */
async function drawing(page: Page) {
  return page.evaluate(() => {
    const svg = document.querySelector<SVGSVGElement>("[data-region=map] svg")!;
    const shapes = [...svg.querySelectorAll<SVGGraphicsElement>("rect.map-segment, rect.map-box")];
    const rects = shapes.map((s) => s.getBoundingClientRect());
    let overlaps = 0;
    for (const [i, a] of rects.entries()) {
      for (const b of rects.slice(i + 1)) {
        if (a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom) {
          overlaps++;
        }
      }
    }
    const fans = [...svg.querySelectorAll<SVGPathElement>('path.map-line[data-fan="true"]')];
    const trunks = fans.map((p) => Number(/^M\S+ \S+L(\S+) /.exec(p.getAttribute("d") ?? "")?.[1]));
    const tags = [...svg.querySelectorAll<SVGRectElement>("rect.map-line-tag-bg")];
    return {
      nodes: rects.length,
      overlaps,
      fans: fans.length,
      trunks: [...new Set(trunks)],
      tagLefts: tags.map((t) => Number(t.getAttribute("x"))),
      arrows: svg.querySelectorAll("path.map-line-arrow").length,
    };
  });
}

test.describe("several segments", () => {
  test.use({ viewport: { width: 1280, height: 720 } });

  // @test-link [[rule_map_laid_out_from_architecture]]
  // @test-link [[rule_inactive_segment]]
  // @test-link [[rule_availability_widened_by_offers]]
  test("fan in to the server, a segment an offer activates appears, and the size it unlocks is offered", async ({
    page,
  }) => {
    await start(page, "ui-segments");
    // The inactive cafes are not drawn: two segments, in the player view's order.
    await expect(segment(page)).toHaveCount(2);
    await expect(segment(page).nth(0)).toHaveAttribute(
      "aria-label",
      /^Bakeries, self-serve segment, 10 customers, local time \d\d:\d\d\. Opens the Customers tab\.$/,
    );
    await expect(segment(page).nth(1)).toHaveAttribute(
      "aria-label",
      /^Accounting firms, contract segment, 3 accounts, local time \d\d:\d\d\. Opens the Customers tab\.$/,
    );
    await expect(map(page).locator(".map-kind")).toContainText(["SELF-SERVE", "CONTRACT"]);
    await expect(page.locator("[data-region=map] p.visually-hidden")).toHaveText(
      "Lines, in the direction of requests: Bakeries to App server, not monitored. Accounting firms to App server, not monitored. App server to Database, not monitored.",
    );
    let d = await drawing(page);
    // Two fanned lines into one trunk; one arrow and one tag for the fan,
    // one each for the server's line to the database; the tag right of the trunk.
    expect(d).toMatchObject({ nodes: 4, overlaps: 0, fans: 2, arrows: 2 });
    expect(d.trunks).toHaveLength(1);
    expect(d.tagLefts).toHaveLength(2);
    expect(Math.min(...d.tagLefts)).toBeGreaterThan(d.trunks[0] ?? Infinity);
    await expectContained(page);

    // The offer opens at 00:01; accepting it activates the cafes and unlocks vm-3.
    await option(page, "x10").click();
    const accepted = await page.evaluate(async () => {
      const headers = { "Content-Type": "application/json", Accept: "application/json" };
      for (let i = 0; i < 200; i++) {
        const listing = (await (await fetch("/v1/games/ui-segments-1/actions")).json()) as {
          actions: { kind: string; target: string }[];
        };
        const accept = listing.actions.find((a) => a.kind === "accept_offer");
        if (accept !== undefined) {
          const r = await fetch("/v1/games/ui-segments-1/actions", {
            method: "POST",
            headers,
            body: JSON.stringify({ kind: "accept_offer", target: accept.target, params: {} }),
          });
          return r.status;
        }
        await new Promise((ok) => setTimeout(ok, 100));
      }
      return 0;
    });
    expect(accepted).toBe(200);

    // The segment appears in its place, the map laid out again at once.
    await expect(segment(page)).toHaveCount(3);
    await expect(segment(page).nth(2)).toHaveAttribute(
      "aria-label",
      /^Cafes, self-serve segment, 6 customers, local time \d\d:\d\d\. Opens the Customers tab\.$/,
    );
    await expect(page.locator('.notice-row[data-kind="segment_activated"]')).toContainText(
      "Cafes is now a customer segment.",
    );
    await expect(page.locator("[data-region=map] p.visually-hidden")).toHaveText(
      "Lines, in the direction of requests: Bakeries to App server, not monitored. Accounting firms to App server, not monitored. Cafes to App server, not monitored. App server to Database, not monitored.",
    );
    d = await drawing(page);
    expect(d).toMatchObject({ nodes: 5, overlaps: 0, fans: 3, arrows: 2 });
    expect(d.trunks).toHaveLength(1);
    expect(Math.min(...d.tagLefts)).toBeGreaterThan(d.trunks[0] ?? Infinity);
    await expectContained(page);

    // The unlocked size is one more option of the resize select, in the listing's order.
    await box(page, "App server").click();
    await expect(page.getByRole("combobox", { name: "New size" }).locator("option")).toHaveText([
      "vm-2 · 2 vCPU · 4 GB · $30.00/mo",
      "vm-3 · 4 vCPU · 8 GB · $60.00/mo",
    ]);
    await scan(page);
  });
});

test.describe("the dots", () => {
  // @test-link [[rule_dots_decorative_until_monitored]]
  test("move at one tempo whatever the game's speed, and the player can stop them", async ({
    page,
  }) => {
    await start(page, "ui-quiet");
    const svg = map(page);
    await expect(svg).toHaveAttribute("data-dots", "moving");
    const atX1 = await travel(page, 400);
    await option(page, "x1000").click();
    await expect(option(page, "x1000")).toHaveAttribute("aria-pressed", "true");
    const atX1000 = await travel(page, 400);
    // 40 units a second: about 16 in 400 ms, at either speed.
    expect(atX1).toBeGreaterThan(8);
    expect(atX1).toBeLessThan(24);
    expect(Math.abs(atX1000 - atX1)).toBeLessThan(8);

    const toggle = page.getByRole("button", { name: "Moving dots" });
    await expect(toggle).toHaveAttribute("aria-pressed", "true");
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-pressed", "false");
    await expect(svg).toHaveAttribute("data-dots", "still");
    expect(await travel(page, 300)).toBe(0);
    expect(await page.evaluate(() => localStorage.getItem("archgm.dots"))).toBe("stopped");
    await page.reload();
    await expect(page.getByRole("button", { name: "Moving dots" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
  });

  // @test-link [[rule_dots_decorative_until_monitored]]
  test("stand still under reduced motion, the toggle unavailable", async ({ page }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await start(page, "ui-quiet");
    await option(page, "x100").click();
    await expect(map(page)).toHaveAttribute("data-dots", "still");
    expect(await travel(page, 400)).toBe(0);
    const toggle = page.getByRole("button", { name: "Moving dots" });
    await expect(toggle).toHaveAttribute("aria-pressed", "false");
    await expect(toggle).toHaveAttribute("aria-disabled", "true");
    await expect(toggle).toHaveAccessibleDescription(
      "Dots stay still while your system asks for reduced motion.",
    );
    await toggle.click({ force: true });
    await expect(toggle).toHaveAttribute("aria-pressed", "false");
    await expect(map(page)).toHaveAttribute("data-dots", "still");
    // The stored choice applies again once the system stops asking.
    await page.emulateMedia({ reducedMotion: "no-preference" });
    await expect(toggle).toHaveAttribute("aria-pressed", "true");
    await expect(map(page)).toHaveAttribute("data-dots", "moving");
    await scan(page);
  });
});

test.describe("the notices strip", () => {
  // @test-link [[rule_alerts_and_notices_never_look_alike]]
  test("words each notice, newest first, with its time and severity, and collapses", async ({
    page,
  }) => {
    await start(page, "ui-quiet");
    const strip = page.locator("[data-region=notices-strip]");
    const first = strip.locator(".notice-row").first();
    await expect(first.locator(".notice-text")).toHaveText(
      "The game has started. Read the briefing",
    );
    await expect(first.locator(".chip")).toHaveText("○ INFO");
    await expect(first.locator(".chip")).not.toHaveClass(/chip-alert/);
    await expect(first.locator(".notice-time")).toContainText("01-04 00:00:00");
    await first.getByRole("button", { name: "Read the briefing" }).click();
    await expect(page.getByRole("dialog", { name: "Briefing" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(first.getByRole("button", { name: "Read the briefing" })).toBeFocused();

    const toggle = strip.getByRole("button", { name: "Collapse" });
    await expect(toggle).toHaveAttribute("aria-expanded", "true");
    await toggle.click();
    await expect(strip.getByRole("button", { name: "Expand" })).toHaveAttribute(
      "aria-expanded",
      "false",
    );
    await expect(page.locator("[data-region=stage]")).toHaveAttribute("data-notices", "collapsed");
    await page.reload();
    await expect(page.locator("[data-region=stage]")).toHaveAttribute("data-notices", "collapsed");
    // Scanned once the game is back: its speed's pressed state arrives with
    // the connection, and its colour change must not be caught mid-way.
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
    await scan(page);
  });
});

// The stage holds the map and the notices strip below the wide range in
// both display modes (screens/game, Layout Tree: Scrolling; Responsive
// Behavior: Projection mode keeps the layout): the map scales down to
// --map-scale-min, then its region scrolls; nothing runs under the rail.
// ui-quiet's drawing (three journey columns) is wider than the stage in
// Projection mode at 1280 and 1366, so it needs scaling there.
// @test-link [[ui_game_screen_regions]]
test.describe("the stage", () => {
  for (const size of [
    { width: 1280, height: 720 },
    { width: 1366, height: 768 },
    { width: 1440, height: 900 },
  ]) {
    for (const mode of ["default", "projection"] as const) {
      test(`holds the map and the notices strip at ${size.width}×${size.height} in ${mode} mode`, async ({
        page,
      }) => {
        await page.setViewportSize(size);
        if (mode === "projection") {
          await page.addInitScript(() => localStorage.setItem("archgm.display", "projection"));
        }
        await start(page, "ui-quiet");
        if (mode === "projection") {
          await expect(page.locator("html")).toHaveAttribute("data-display", "projection");
        }
        await expect(box(page, "Database")).toBeVisible();
        await expectContained(page);
      });
    }
  }
});

/**
 * The map region and the notices strip inside the stage, the stage left of
 * the rail, the drawing fitted to its region (scaled no lower than
 * --map-scale-min, the region scrolling beyond), and the rightmost box and
 * the strip's Collapse button reached by a pointer, not covered by the rail.
 */
async function expectContained(page: Page): Promise<void> {
  // The fit follows the region's size a frame after the layout settles.
  await page.waitForFunction(() => {
    const region = document.querySelector<HTMLElement>("[data-region=map] > div");
    const svg = region?.querySelector("svg");
    if (!region || !svg) return false;
    const w = Number(svg.getAttribute("width"));
    const full = Number(svg.getAttribute("viewBox")?.split(" ")[2]);
    const min = Number.parseFloat(
      getComputedStyle(document.documentElement).getPropertyValue("--map-scale-min"),
    );
    return w <= region.clientWidth + 0.5 || Math.abs(w - full * min) < 0.5;
  });
  const fit = await page.evaluate(() => {
    const rect = (sel: string) => document.querySelector(sel)!.getBoundingClientRect();
    const stage = rect("[data-region=stage]");
    const rail = rect("[data-region=rail]");
    const mapRegion = rect("[data-region=map]");
    const strip = rect("[data-region=notices-strip]");
    const scroller = document.querySelector<HTMLElement>("[data-region=map] > div")!;
    const view = scroller.getBoundingClientRect();
    const svg = scroller.querySelector("svg")!;
    const full = Number(svg.getAttribute("viewBox")?.split(" ")[2]);
    const inside = (r: DOMRect) => r.left >= stage.left - 0.5 && r.right <= stage.right + 0.5;
    const hit = (x: number, y: number, el: Element) => {
      const top = document.elementFromPoint(x, y);
      return top !== null && el.contains(top);
    };
    const boxes = [...document.querySelectorAll<SVGGElement>("g[data-box]")];
    const shape = (g: Element) => g.querySelector("rect.map-box")!.getBoundingClientRect();
    const rightmost = boxes.reduce((a, b) => (shape(b).right > shape(a).right ? b : a));
    const r = shape(rightmost);
    const top = Math.max(r.top, view.top);
    const bottom = Math.min(r.bottom, view.bottom);
    const collapse = [...document.querySelectorAll("[data-region=notices-strip] button")].find(
      (b) => b.textContent?.trim() === "Collapse" || b.getAttribute("aria-label") === "Collapse",
    )!;
    const c = collapse.getBoundingClientRect();
    return {
      checks: {
        stageLeftOfRail: stage.right <= rail.left + 0.5,
        mapInStage: inside(mapRegion),
        stripInStage: inside(strip),
        drawingFits: svg.getBoundingClientRect().width <= view.width + 0.5,
        rightmostBoxReached: bottom > top && hit(r.right - 2, (top + bottom) / 2, rightmost),
        collapseReached: hit(c.right - 2, c.top + c.height / 2, collapse),
      },
      measured: `stage ${stage.left}..${stage.right}, rail from ${rail.left}, map ${mapRegion.width}, strip ${strip.width}, drawing ${full} at ${svg.getAttribute("width")}`,
    };
  });
  test.info().annotations.push({ type: "stage", description: fit.measured });
  expect(fit.checks, fit.measured).toEqual({
    stageLeftOfRail: true,
    mapInStage: true,
    stripInStage: true,
    drawingFits: true,
    rightmostBoxReached: true,
    collapseReached: true,
  });
}
