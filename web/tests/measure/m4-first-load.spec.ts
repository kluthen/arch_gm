// M4 (v0.2 build plan, "Measurements and hand checks"): the UI's first
// load from the local server under two seconds. Each run opens home in a
// new browser context (cold caches) and reads the page's Navigation Timing
// (to the load event) and the time to home's heading on screen; M4_RUNS
// runs (by default 5), median and slowest. Not part of make e2e: see
// playwright.config.ts beside it.
// @test-link [[req_ui_performance_targets]]
import { expect, test } from "../e2e/fixtures";

const runs = Number(process.env.M4_RUNS ?? 5);

test("M4: the UI's first load from the local server", async ({ browser, server, browserName }) => {
  const loads: { load: number; heading: number; transferred: number }[] = [];
  for (let i = 0; i < runs; i++) {
    const context = await browser.newContext({ baseURL: server.baseURL });
    const page = await context.newPage();
    const t0 = Date.now();
    await page.goto("/");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    const heading = Date.now() - t0;
    const nav = await page.evaluate(() => {
      const n = performance.getEntriesByType("navigation")[0] as PerformanceNavigationTiming;
      const resources = performance.getEntriesByType("resource") as PerformanceResourceTiming[];
      return {
        load: n.loadEventEnd - n.startTime,
        transferred: n.transferSize + resources.reduce((a, r) => a + r.transferSize, 0),
      };
    });
    loads.push({ load: nav.load, heading, transferred: nav.transferred });
    await context.close();
  }
  const median = (xs: number[]) => [...xs].sort((a, b) => a - b)[Math.floor(xs.length / 2)] ?? NaN;
  const round = (x: number) => Math.round(x * 10) / 10;
  const report = {
    browser: `${browserName} ${browser.version()}`,
    runs,
    loadEventMs: {
      median: round(median(loads.map((l) => l.load))),
      max: round(Math.max(...loads.map((l) => l.load))),
    },
    headingShownMs: {
      median: median(loads.map((l) => l.heading)),
      max: Math.max(...loads.map((l) => l.heading)),
    },
    transferredBytes: loads[0]?.transferred,
  };
  console.log(`M4 ${JSON.stringify(report)}`);
  expect(report.loadEventMs.max, "the first load under two seconds").toBeLessThan(2000);
});
