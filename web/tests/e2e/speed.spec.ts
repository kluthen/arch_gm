// The game screen's top bar and speed (screens/game, Top Bar;
// flows/control-speed), against a real archgm serve: choosing a speed, the
// target and achieved readout, run until and its bound, the speed held by
// a firing alert, a refused speed never resent, the drawers from Terms and
// the title, and the bar fitting, clock included, at short (1280×720),
// standard (1440×900) and wide (1920×1080) in both display modes. Each
// screen is scanned with axe; the fixtures fail any test whose page
// reports a Content-Security-Policy violation.
import type { Page, Request } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

// The design size (bp-standard): the top bar unfolded.
test.use({ viewport: { width: 1440, height: 900 } });

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const speed = (page: Page) => page.getByRole("group", { name: "Speed" });
const option = (page: Page, name: string) => speed(page).getByRole("button", { name, exact: true });

/** The axe scan, once the drawers' and dialogs' entering motion has ended. */
async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

/** Counts the speed changes the page sends. */
function countSpeedRequests(page: Page): () => number {
  let sent = 0;
  page.on("request", (r: Request) => {
    if (r.method() === "PUT" && new URL(r.url()).pathname.endsWith("/speed")) sent++;
  });
  return () => sent;
}

test.describe("the speed", () => {
  // @test-link [[rule_speed_ladder]]
  test("is chosen on the ladder, read as target and achieved", async ({ page }) => {
    await start(page, "ui-quiet");
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator(".speed-reason")).toHaveText("Game resumed at x1.");
    await scan(page);

    await option(page, "x100").click();
    await expect(option(page, "x100")).toHaveAttribute("aria-pressed", "true");
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "false");
    await expect(page.locator(".speed-readout")).toContainText("target x100");
    await expect(page.locator(".speed-readout")).toContainText(/achieved x[\d,]+/);
    await expect(page.locator(".speed-reason")).toHaveText("");

    // Keys: one Tab stop on the pressed option; arrows move, Enter activates.
    await option(page, "x100").focus();
    await page.keyboard.press("ArrowLeft");
    await expect(option(page, "x10")).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(option(page, "x10")).toHaveAttribute("aria-pressed", "true");
    // No pause: nothing below x1.
    await expect(speed(page).getByRole("button")).toHaveText([
      "x1",
      "x10",
      "x100",
      "x1000",
      "x10,000",
      "Run until",
    ]);
  });

  test("runs until a chosen instant, then is back at x1 and says why", async ({ page }) => {
    await start(page, "ui-quiet");
    const runUntil = option(page, "Run until");
    await runUntil.click();
    const popover = page.getByRole("dialog", { name: "Run until" });
    await expect(popover).toBeVisible();
    await expect(popover.getByRole("radio", { name: "The end of the month" })).toBeChecked();
    await expect(popover.getByRole("radio", { name: "The end of the month" })).toBeFocused();
    await scan(page);

    // An instant before the game's time is caught before sending.
    await popover.getByRole("radio", { name: "A chosen instant" }).check();
    await expect(popover.getByText("The game ends Mon 2027-02-15 · 00:00 UTC;")).toBeVisible();
    await popover.getByLabel("Date (UTC)").fill("2027-01-03");
    await popover.getByRole("button", { name: "Run", exact: true }).click();
    await expect(popover.locator(".field-error")).toHaveText(
      "Choose an instant after the game's current time.",
    );
    await expect(popover.getByLabel("Date (UTC)")).toHaveAttribute("aria-invalid", "true");

    // The next whole hour of the game's first day: reached at once at max.
    await popover.getByLabel("Date (UTC)").fill("2027-01-04");
    await popover.getByLabel("Time (UTC)").fill("02:00");
    await popover.getByRole("button", { name: "Run", exact: true }).click();
    await expect(popover).toHaveCount(0);
    await expect(page.locator(".speed-reason")).toHaveText(
      "Run until reached Mon 2027-01-04 · 02:00:00 UTC. Back at x1.",
    );
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
    // Back at x1 the clock moves on a second a second: under load it may
    // first show 02:00:01 or later. The reason line holds the exact instant.
    await expect(page.locator(".clock-main")).toHaveText(/^Mon 2027-01-04 · 02:00:0\d UTC$/);
  });

  test("runs until the end of the month, read the same by the reason line", async ({ page }) => {
    await start(page, "ui-quiet");
    await option(page, "Run until").click();
    await page
      .getByRole("dialog", { name: "Run until" })
      .getByRole("button", { name: "Run", exact: true })
      .click();
    await expect(option(page, "Run until")).toBeFocused();
    await expect(option(page, "Run until")).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator(".speed-reason")).toHaveText("Running until the end of the month.");
    await expect(page.locator(".speed-readout")).toContainText("target run until");
    // Cancel and Escape close the popover without sending.
    const sent = countSpeedRequests(page);
    await option(page, "Run until").click();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog", { name: "Run until" })).toHaveCount(0);
    await expect(option(page, "Run until")).toBeFocused();
    expect(sent()).toBe(0);
  });

  // @test-link [[rule_held_speeds_shown_held]]
  test("is held while an alert fires, naming it, and sends nothing", async ({ page, cli }) => {
    await start(page, "ui-alert");
    const sent = countSpeedRequests(page);
    json(await cli("alert", "set", "low", "cash<100.00", "--game", "ui-alert-1", "--json"));

    for (const name of ["x10", "x100", "x1000", "x10,000", "Run until"]) {
      await expect(option(page, name)).toHaveAttribute("data-held", "true");
      await expect(option(page, name)).toHaveAttribute("aria-disabled", "true");
      await expect(option(page, name)).toHaveAccessibleDescription("Held at x1 by a firing alert.");
    }
    await expect(option(page, "x1")).not.toHaveAttribute("data-held", "true");
    await expect(page.locator(".speed-reason")).toHaveText("‖ Held at x1 by alert low.");

    // A held option opens the held explanation instead of sending. It is
    // aria-disabled, which Playwright's actionability check would wait out.
    await option(page, "x10").click({ force: true });
    const explanation = page.getByRole("dialog", { name: "Speed held at x1" });
    await expect(explanation).toBeVisible();
    await expect(explanation.locator(".popover-row")).toContainText("low");
    await scan(page);
    await page.keyboard.press("Escape");
    await expect(explanation).toHaveCount(0);
    await expect(option(page, "x10")).toBeFocused();
    await option(page, "Run until").click({ force: true });
    await expect(explanation).toBeVisible();
    expect(sent()).toBe(0);

    // Acknowledged: the explanation closes, the options are free, nothing is sent.
    await explanation.getByRole("button", { name: "Acknowledge" }).click();
    await expect(explanation).toHaveCount(0);
    await expect(option(page, "Run until")).toBeFocused();
    await expect(option(page, "x10")).not.toHaveAttribute("data-held", "true");
    await expect(page.locator(".speed-reason")).toHaveText(
      "Released: alert low acknowledged. Choose a speed.",
    );
    expect(sent()).toBe(0);
    await option(page, "x10").click();
    await expect(option(page, "x10")).toHaveAttribute("aria-pressed", "true");
    expect(sent()).toBe(1);
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  test("shows a refused speed in words and never resends it", async ({ page }) => {
    await start(page, "ui-quiet");
    const sent = countSpeedRequests(page);
    await page.route("**/v1/games/*/speed", (route) =>
      route.fulfill({
        status: 400,
        contentType: "application/json",
        body: JSON.stringify({
          api: 1,
          code: "invalid_speed",
          message: "speed 7 is off the ladder",
        }),
      }),
    );
    await option(page, "x100").click();
    await expect(page.locator(".topbar-speed .field-error")).toHaveText(
      "The server did not accept this speed: speed 7 is off the ladder",
    );
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
    await expect(option(page, "x100")).toHaveAttribute("aria-pressed", "false");
    await page.waitForTimeout(1500);
    expect(sent()).toBe(1);
    await scan(page);
  });
});

test.describe("the top bar", () => {
  // @test-link [[req_ui_game_screen]]
  // @test-link [[rule_on_screen_definitions_from_lexicon]]
  test("opens the glossary from Terms and the briefing from the title", async ({ page }) => {
    await start(page, "ui-quiet");
    const terms = page.getByRole("button", { name: "Terms", exact: true });
    await terms.click();
    const glossary = page.getByRole("dialog", { name: "Terms" });
    await expect(glossary).toBeVisible();
    await expect(glossary.getByLabel("Filter terms")).toBeFocused();
    await expect(terms).toHaveAttribute("aria-expanded", "true");
    await scan(page);
    await page.keyboard.press("Escape");
    await expect(glossary).toHaveCount(0);
    await expect(terms).toBeFocused();

    const title = page.getByRole("button", { name: "A quiet month, game ui-quiet-1" });
    await expect(title).toHaveAccessibleDescription("Opens the briefing.");
    await title.click();
    const briefing = page.getByRole("dialog", { name: "Briefing" });
    await expect(briefing).toBeVisible();
    await expect(briefing.getByRole("heading", { name: "Briefing" })).toBeFocused();
    await expect(briefing).toContainText("The game keeps running while you read.");
    await scan(page);
    // One drawer at a time.
    await terms.click();
    await expect(briefing).toHaveCount(0);
    await expect(glossary).toBeVisible();
    await page.keyboard.press("Escape");
    await title.click();
    await page.keyboard.press("Escape");
    await expect(briefing).toHaveCount(0);
    await expect(title).toBeFocused();
  });

  for (const size of [
    { width: 1280, height: 720 },
    { width: 1440, height: 900 },
    { width: 1920, height: 1080 },
  ]) {
    test(`fits on one line at ${size.width}×${size.height} in both display modes`, async ({
      page,
    }) => {
      await page.setViewportSize(size);
      await start(page, "ui-quiet");
      await expectFits(page);
      if (size.width < 1440) {
        // Folded: Terms and Projection are in the View menu.
        await expect(page.locator("a.brand")).toBeHidden();
        await page.getByRole("button", { name: "View" }).click();
        await page.getByRole("menuitemcheckbox", { name: "Projection display" }).click();
      } else {
        await page.getByRole("button", { name: "Projection" }).click();
      }
      await expect(page.locator("html")).toHaveAttribute("data-display", "projection");
      await expectFits(page);
      await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
      await scan(page);
    });
  }
});

/**
 * The top bar's content on one line: nothing overflows the bar, its
 * visible parts do not overlap, the title keeps at least
 * --topbar-title-min, and the clock's lines and progress line stay inside
 * the bar's height, --topbar-h.
 */
// @test-link [[req_ui_game_screen]]
// @test-link [[rule_ui_legible_when_projected]]
async function expectFits(page: Page): Promise<void> {
  await expect(page.locator(".clock-main")).toBeVisible();
  const fit = await page.locator(".topbar").evaluate((bar) => {
    const elements = [
      ...bar.children,
      ...(bar.querySelector(".topbar-actions")?.children ?? []),
    ].filter(
      (el) => !el.classList.contains("topbar-actions") && !el.classList.contains("visually-hidden"),
    );
    const parts = elements
      .map((el) => el.getBoundingClientRect())
      .filter((r) => r.width > 0 && r.height > 0);
    const overlaps = parts.some((a, i) =>
      parts.some((b, j) => i < j && a.left < b.right - 0.5 && b.left < a.right - 0.5),
    );
    const barRect = bar.getBoundingClientRect();
    const outside = parts.some(
      (r) => r.right > barRect.right + 0.5 || r.bottom > barRect.bottom + 0.5,
    );
    const h1 = bar.querySelector("h1")!;
    const probe = document.createElement("div");
    probe.style.width = "var(--topbar-title-min)";
    h1.append(probe);
    const min = probe.getBoundingClientRect().width;
    probe.style.width = "";
    probe.style.height = "var(--topbar-h)";
    h1.append(probe);
    const topbarH = probe.getBoundingClientRect().height;
    probe.remove();
    const clockParts = [...(bar.querySelector(".clock")?.children ?? [])].map((el) =>
      el.getBoundingClientRect(),
    );
    const clockTop = Math.min(...clockParts.map((r) => r.top));
    const clockBottom = Math.max(...clockParts.map((r) => r.bottom));
    return {
      checks: {
        overflow: bar.scrollWidth > bar.clientWidth,
        overlaps,
        outside,
        title: h1.getBoundingClientRect().width >= min - 0.5,
        height: Math.abs(barRect.height - topbarH) < 0.5,
        clock:
          clockParts.length === 4 &&
          clockTop >= barRect.top - 0.5 &&
          clockBottom <= barRect.bottom + 0.5,
      },
      measured: `--topbar-h ${topbarH}px, clock ${clockTop - barRect.top}..${clockBottom - barRect.top}px`,
    };
  });
  test.info().annotations.push({ type: "top bar", description: fit.measured });
  expect(fit.checks, fit.measured).toEqual({
    overflow: false,
    overlaps: false,
    outside: false,
    title: true,
    height: true,
    clock: true,
  });
}
