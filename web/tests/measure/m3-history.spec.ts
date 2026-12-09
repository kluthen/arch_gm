// M3 (v0.2 build plan, "Measurements and hand checks"): a 14-day
// one-minute history (20,160 points) drawn in under a second. The game is
// run until 15 days in, then a chart of the Customers tab is switched to
// 14 d; the time is taken in the page from the click to the last change of
// the chart's drawing, and to the frame after it, so it holds the history
// read from the local server as well as the drawing. Each browser draws it
// M3_RUNS times (by default 7), switching back to 1 h between runs; the
// median and the slowest are reported. Not part of make e2e: see
// playwright.config.ts beside it.
// @test-link [[req_ui_performance_targets]]
import type { Page } from "@playwright/test";
import { expect, test } from "../e2e/fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const runs = Number(process.env.M3_RUNS ?? 7);
const game = "ui-quiet-1";

interface Draw {
  /** From the click to the chart's last change, in ms. */
  drawn: number;
  /** From the click to the frame after that change, in ms. */
  painted: number;
  /** The history read's duration, in ms (Resource Timing). */
  read: number;
  /** The samples the read served. */
  samples: number;
}

/**
 * Switches the first chart of the tab to range and times it: the click,
 * the history read's answer, then the chart's mutations until none come
 * for quietMs.
 */
async function draw(page: Page, range: string): Promise<Draw> {
  return page.evaluate(async (r) => {
    const quietMs = 300;
    const figure = document.querySelector('[role="tabpanel"] figure');
    const button = figure?.querySelector<HTMLButtonElement>(`[data-range="${r}"]`);
    if (!figure || !button) throw new Error("no chart with a range toolbar");
    performance.clearResourceTimings();
    let last = performance.now();
    // The frame after the last change: when the drawing reaches the screen.
    let painted = last;
    const observer = new MutationObserver(() => {
      const at = performance.now();
      last = at;
      requestAnimationFrame(() => {
        if (last === at) painted = performance.now();
      });
    });
    observer.observe(figure, {
      subtree: true,
      childList: true,
      attributes: true,
      characterData: true,
    });
    const t0 = performance.now();
    button.click();
    const reads = () =>
      performance
        .getEntriesByType("resource")
        .filter((e) => e.name.includes("/history/")) as PerformanceResourceTiming[];
    while (reads().length === 0 || performance.now() - last < quietMs) {
      await new Promise((resolve) => setTimeout(resolve, 10));
    }
    observer.disconnect();
    const drawnAt = last;
    const paintedAt = painted;
    const read = reads()[0]!;
    const response = await fetch(read.name);
    const body = (await response.json()) as { samples?: unknown[] };
    return {
      drawn: drawnAt - t0,
      painted: Math.max(paintedAt, drawnAt) - t0,
      read: read.responseEnd - read.startTime,
      samples: body.samples?.length ?? -1,
    };
  }, range);
}

test("M3: a 14-day one-minute history drawn in under a second", async ({ page, browserName }) => {
  await page.goto("/scenarios/ui-quiet");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}$`));

  // Run until 15 days in: the history then holds more than 14 days.
  const speed = page.getByRole("group", { name: "Speed" });
  await speed.getByRole("button", { name: "Run until", exact: true }).click();
  const popover = page.getByRole("dialog", { name: "Run until" });
  await popover.getByRole("radio", { name: "A chosen instant" }).check();
  await popover.getByLabel("Date (UTC)").fill("2027-01-19");
  await popover.getByLabel("Time (UTC)").fill("00:00");
  await popover.getByRole("button", { name: "Run", exact: true }).click();
  await expect(page.locator(".speed-reason")).toHaveText(/^Run until reached /, {
    timeout: 120_000,
  });

  await page.getByRole("tab", { name: "Customers", exact: true }).click();
  await expect(page.getByRole("tabpanel").locator("svg.chart").first()).toBeVisible();

  const draws: Draw[] = [];
  for (let i = 0; i < runs; i++) {
    await draw(page, "1h");
    draws.push(await draw(page, "14d"));
  }
  const median = (xs: number[]) => {
    const s = [...xs].sort((a, b) => a - b);
    return s[Math.floor(s.length / 2)] ?? NaN;
  };
  const round = (x: number) => Math.round(x * 10) / 10;
  const report = {
    browser: `${browserName} ${page.context().browser()?.version() ?? "?"}`,
    runs,
    samples: draws.map((d) => d.samples),
    drawnMs: {
      median: round(median(draws.map((d) => d.drawn))),
      max: round(Math.max(...draws.map((d) => d.drawn))),
    },
    paintedMs: {
      median: round(median(draws.map((d) => d.painted))),
      max: round(Math.max(...draws.map((d) => d.painted))),
    },
    readMs: {
      median: round(median(draws.map((d) => d.read))),
      max: round(Math.max(...draws.map((d) => d.read))),
    },
  };
  console.log(`M3 ${JSON.stringify(report)}`);

  for (const d of draws) expect(d.samples).toBeGreaterThanOrEqual(20_160);
  expect(report.paintedMs.max, "a 14-day history drawn in under a second").toBeLessThan(1000);
});
