// M2 (v0.2 build plan, "Measurements and hand checks"): a live stream
// followed at x10,000 for 5 minutes with the game screen open. It records
// whether frames back up (the clock the screen shows against the server's
// game time, read together every few seconds), whether the subscriber was
// ever dropped (the stream requests the page opens and any that end), and
// the main thread's longest task (Long Tasks API where the browser has it,
// Chromium; the longest gap between animation frames in every browser).
// M2_SECONDS shortens the run for a dry run. M2_SCENARIO names the
// scenario followed (ui-quiet by default, from the test scenarios); with
// ARCHGM_E2E_URL set, the run is against that server, started by hand, so
// it can serve another root (v0.3's reference scenario, among the
// validator's fixtures). Not part of make e2e: see
// playwright.config.ts beside it.
// @test-link [[req_ui_performance_targets]]
import type { Page } from "@playwright/test";
import { expect, externalTest, test as localTest } from "../e2e/fixtures";

const test = process.env.ARCHGM_E2E_URL === undefined ? localTest : externalTest;
const scenario = process.env.M2_SCENARIO ?? "ui-quiet";

test.use({ viewport: { width: 1440, height: 900 } });

const followFor = Number(process.env.M2_SECONDS ?? 300) * 1000;
const sampleEvery = 5000;

interface Probe {
  longTasks: number;
  longestTask: number | null;
  longestFrameGap: number;
}

interface Sample {
  at: number;
  ui: number;
  server: number;
  achieved: string;
  reconnecting: boolean;
}

/** The game time the screen's clock shows, as epoch milliseconds. */
function clockInstant(text: string): number {
  const m = /(\d{4}-\d{2}-\d{2}) · (\d{2}:\d{2}:\d{2}) UTC/.exec(text);
  if (m === null) throw new Error(`no instant in the clock: ${text}`);
  return Date.parse(`${m[1]}T${m[2]}Z`);
}

async function sample(page: Page, game: string, start: number): Promise<Sample> {
  const read = await page.evaluate(async (id) => {
    const ui = document.querySelector(".clock-main")?.textContent ?? "";
    const achieved = document.querySelector(".speed-achieved")?.textContent ?? "";
    const reconnecting = document.body.innerText.includes("The connection to the server dropped.");
    const r = await fetch(`/v1/games/${id}`);
    const state = (await r.json()) as { time: string };
    return { ui, achieved, reconnecting, server: state.time };
  }, game);
  return {
    at: Date.now() - start,
    ui: clockInstant(read.ui),
    server: Date.parse(read.server),
    achieved: read.achieved.replace(/\s+/g, " ").trim(),
    reconnecting: read.reconnecting,
  };
}

test("M2: a live stream followed at x10,000 for 5 minutes", async ({ page, browserName }) => {
  await page.addInitScript(() => {
    const probe = { longTasks: 0, longestTask: null as number | null, longestFrameGap: 0 };
    (window as unknown as { __m2: typeof probe }).__m2 = probe;
    if (PerformanceObserver.supportedEntryTypes.includes("longtask")) {
      probe.longestTask = 0;
      new PerformanceObserver((list) => {
        for (const e of list.getEntries()) {
          probe.longTasks++;
          probe.longestTask = Math.max(probe.longestTask ?? 0, e.duration);
        }
      }).observe({ type: "longtask", buffered: true });
    }
    let last: number | null = null;
    const frame = (t: number) => {
      if (last !== null) probe.longestFrameGap = Math.max(probe.longestFrameGap, t - last);
      last = t;
      requestAnimationFrame(frame);
    };
    requestAnimationFrame(frame);
  });

  let streamsOpened = 0;
  let streamsEnded = 0;
  const isStream = (url: string) => new URL(url).pathname.endsWith("/stream");
  page.on("request", (r) => {
    if (isStream(r.url())) streamsOpened++;
  });
  page.on("requestfinished", (r) => {
    if (isStream(r.url())) streamsEnded++;
  });
  page.on("requestfailed", (r) => {
    if (isStream(r.url())) streamsEnded++;
  });

  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-\\d+$`));
  const game = new URL(page.url()).pathname.split("/").at(-1) ?? "";
  const speed = page.getByRole("group", { name: "Speed" });
  await speed.getByRole("button", { name: "x10,000", exact: true }).click();
  await expect(speed.getByRole("button", { name: "x10,000", exact: true })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  // The longest task from here on: loading the page is not the measure.
  await page.evaluate(() => {
    const p = (window as unknown as { __m2: Probe }).__m2;
    p.longTasks = 0;
    if (p.longestTask !== null) p.longestTask = 0;
    p.longestFrameGap = 0;
  });

  const start = Date.now();
  const samples: Sample[] = [];
  // An offer opening drops the speed to x1 without holding it (v0.3 MS
  // §8.1): the run raises it back to x10,000 at once and counts the drops.
  const fastest = speed.getByRole("button", { name: "x10,000", exact: true });
  const drops: number[] = [];
  while (Date.now() - start < followFor) {
    const until = Date.now() + sampleEvery;
    while (Date.now() < until) {
      await page.waitForTimeout(250);
      if ((await fastest.getAttribute("aria-pressed")) !== "true") {
        drops.push(Date.now() - start);
        await fastest.click();
      }
    }
    samples.push(await sample(page, game, start));
  }
  const probe = await page.evaluate(() => (window as unknown as { __m2: Probe }).__m2);

  // Lag: the server's game time less the screen's, in game seconds.
  const lags = samples.map((s) => (s.server - s.ui) / 1000);
  const minute = Math.max(1, Math.floor(60_000 / sampleEvery));
  const mean = (xs: number[]) => xs.reduce((a, b) => a + b, 0) / xs.length;
  const report = {
    browser: `${browserName} ${page.context().browser()?.version() ?? "?"}`,
    followedSeconds: Math.round((Date.now() - start) / 1000),
    samples: samples.length,
    gameSecondsCovered: ((samples.at(-1)?.server ?? 0) - (samples[0]?.server ?? 0)) / 1000,
    achievedLast: samples.at(-1)?.achieved,
    lagGameSeconds: {
      min: Math.min(...lags),
      max: Math.max(...lags),
      firstMinuteMean: mean(lags.slice(0, minute)),
      lastMinuteMean: mean(lags.slice(-minute)),
    },
    speedDrops: drops,
    streamsOpened,
    streamsEnded,
    reconnectingSamples: samples.filter((s) => s.reconnecting).length,
    longTasks: probe.longTasks,
    longestTaskMs: probe.longestTask,
    longestFrameGapMs: Math.round(probe.longestFrameGap * 10) / 10,
  };
  console.log(`M2 ${JSON.stringify(report)}`);
  console.log(`M2 samples ${JSON.stringify(samples.map((s, i) => [s.at, lags[i]]))}`);

  expect(streamsOpened, "the stream was reopened: the subscriber dropped").toBe(1);
  expect(streamsEnded, "the stream ended").toBe(0);
  expect(report.reconnectingSamples, "the screen said it was reconnecting").toBe(0);
});
