// Alert rules and firing alerts (screens/alert-rules; flows/alerts;
// screens/game, Alert Strip; motion.md, Alert Attention), against a real
// archgm serve on the alert test scenario: the composer's table accepted
// by the server's parser; a rule set from the form that fires at x1, the
// strip, the held speed, the tab's badge and the hidden tab's title,
// acknowledged from the strip, the speed released, then deleted; a rule
// set from "New rule on this box" that fires, is acknowledged in the tab
// and resolves by itself; the attention's three cycles, none under
// reduced motion; a row counted in "+n more firing" with no attention
// once it comes into view, and an Acknowledge that gets no answer saying
// it was not sent, in the strip and the held explanation. Each screen is
// scanned with axe; the fixtures fail any test whose page reports a
// Content-Security-Policy violation.
// @test-link [[req_ui_alert_rules]]
// @test-link [[rule_firing_alert_reaches_player_at_once]]
// @test-link [[rule_firing_alert_drops_speed_to_x1]]
// @test-link [[rule_alert_lifecycle]]
// @test-link [[rule_alert_condition_forms]]
// @test-link [[rule_no_sound_no_desktop_notification]]
// @test-link [[specification_whole_game_ui_step]]
// @test-link [[rule_alert_conditions_on_signals]]
import type { Page } from "@playwright/test";
import { conditionCases } from "../conditions";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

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
const strip = (page: Page) => page.locator('[data-region="alert-strip"]');
const form = (page: Page) => page.getByRole("form", { name: "New alert rule" });
const ruleItem = (page: Page, rule: string) => page.locator(`li[data-rule="${rule}"]`);
const alertsTab = (page: Page) => page.getByRole("tab", { name: /^Alerts/ });

/** Makes the page hidden or visible, as a background tab is. */
async function setHidden(page: Page, hidden: boolean): Promise<void> {
  await page.evaluate((h) => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      get: () => (h ? "hidden" : "visible"),
    });
    document.dispatchEvent(new Event("visibilitychange"));
  }, hidden);
}

async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

test.describe("the condition composer", () => {
  test.beforeEach(({ browserName }) => {
    test.skip(browserName !== "chromium", "browser-independent");
  });

  test("writes every form as the server's parser reads it", async ({ cli }) => {
    json(await cli("new", "ui-alert", "--json"));
    json(await cli("join", "--json"));
    for (const c of conditionCases) {
      const r = await cli("alert", "set", c.rule, c.condition, "--json");
      expect(r.status, `${c.condition}: ${r.stderr}`).toBe(0);
    }
    // Each set applies at the game's next tick.
    await expect
      .poll(async () => {
        const listed = json(await cli("alert", "list", "--json")) as {
          alerts: { rule: string; condition: string }[];
        };
        return listed.alerts.map((r) => [r.rule, r.condition]).sort();
      })
      .toEqual(conditionCases.map((c) => [c.rule, c.condition]).sort());
  });
});

test.describe("a rule on a signal", () => {
  test("is offered with the signals and each segment's MRR, and set on tickets", async ({
    page,
    cli,
  }) => {
    await start(page, "ui-renewal");
    await page.getByRole("button", { name: "New rule", exact: true }).click();
    const watch = page.getByLabel("Watch");
    await expect(watch).toBeVisible();
    // Read in the page's world through CSS, not the label engine: Firefox
    // crashes when both worlds read element references (ISS-001).
    const groups = await page
      .locator('[data-part="rule-form"] select')
      .first()
      .locator("optgroup")
      .evaluateAll((els) =>
        els.map((g) => [
          g.getAttribute("label"),
          [...g.querySelectorAll("option")].map((o) => o.textContent?.trim()),
        ]),
      );
    expect(groups.slice(-3)).toEqual([
      [
        "Customers",
        ["Customers, all segments", "Customers: Bakeries", "Customers: Accounting firms"],
      ],
      [
        "Signals",
        ["Support tickets: Bakeries", "Support tickets: Accounting firms", "Social mentions"],
      ],
      ["Money", ["MRR", "MRR: Bakeries", "MRR: Accounting firms", "Cash", "Unbilled hosting"]],
    ]);

    await watch.selectOption({ label: "Support tickets: Bakeries" });
    await expect(page.getByLabel("Condition")).toHaveValue(">");
    await expect(page.getByLabel("Condition").locator("option")).not.toContainText(["has no data"]);
    await expect(form(page).locator(".input-suffix")).toContainText("support tickets");
    await expect(form(page)).toContainText("A whole number of support tickets in the last hour.");
    await expect(form(page).locator('[data-part="preview"]')).toContainText(
      /Now: (\d+ support tickets?|not yet known)/,
    );
    await page.getByLabel("Value").fill("5");
    await expect(page.getByLabel("Rule id")).toHaveValue("bakeries-tickets-above-5");
    await expect(form(page)).toContainText(
      "Fires when there are more than 5 support tickets in the last hour from Bakeries.",
    );
    await expect(form(page)).toContainText("Condition: bakeries.tickets>5");
    await scan(page);

    await form(page).getByRole("button", { name: "Set rule" }).click();
    await expect(form(page)).toHaveCount(0);
    const item = ruleItem(page, "bakeries-tickets-above-5");
    await expect(item).toContainText(
      "There are more than 5 support tickets in the last hour from Bakeries",
    );
    const listed = json(await cli("alert", "list", "--game", "ui-renewal-1", "--json")) as {
      alerts: { rule: string; condition: string }[];
    };
    expect(listed.alerts).toContainEqual(
      expect.objectContaining({
        rule: "bakeries-tickets-above-5",
        condition: "bakeries.tickets>5",
      }),
    );

    // A segment's MRR, worded and defaulted as money.
    await page.getByRole("button", { name: "New rule", exact: true }).click();
    await page.getByLabel("Watch").selectOption({ label: "MRR: Accounting firms" });
    await expect(page.getByLabel("Condition")).toHaveValue("<");
    await page.getByLabel("Value").fill("500.00");
    await expect(form(page)).toContainText("Fires when MRR in Accounting firms is below $500.00.");
    await expect(form(page).locator('[data-part="preview"]')).toContainText(/Now: \$[\d,]+\.\d{2}/);

    // ux D143: a count's now line carries its noun, accounts in a contract segment.
    await page.getByLabel("Watch").selectOption({ label: "Customers, all segments" });
    await expect(form(page).locator('[data-part="preview"]')).toContainText(/Now: \d+ customers?/);
    await page.getByLabel("Watch").selectOption({ label: "Customers: Accounting firms" });
    await expect(form(page).locator('[data-part="preview"]')).toContainText(/Now: \d+ accounts?/);
  });
});

test.describe("an alert rule", () => {
  test("is set, fires at x1, holds the speed, is acknowledged and deleted", async ({ page }) => {
    await start(page, "ui-alert");
    // A game with no rule opens on the Alerts tab.
    await expect(alertsTab(page)).toHaveAttribute("aria-selected", "true");
    await expect(page.getByText("No alert rules yet.", { exact: false })).toBeVisible();
    await expect(page.locator('[data-figure="rules-count"]')).toContainText("0 of 32");

    await page.getByRole("button", { name: "New rule", exact: true }).click();
    await expect(form(page)).toBeVisible();
    await expect(page.getByLabel("Watch")).toBeFocused();
    await expect(form(page)).toContainText("Choose what to watch and a condition.");
    // Set rule checks only the required fields.
    await form(page).getByRole("button", { name: "Set rule" }).click();
    await expect(form(page).locator(".field-error").first()).toHaveText("Choose what to watch.");
    await expect(page.getByLabel("Watch")).toBeFocused();

    await page.getByLabel("Watch").selectOption({ label: "Cash" });
    await expect(page.getByLabel("Condition")).toHaveValue("<");
    await expect(page.getByLabel("Condition").locator("option")).not.toContainText(["has no data"]);
    await expect(form(page)).toContainText("Enter a value to complete the condition.");
    await expect(form(page)).toContainText("Now: $80.00");
    await page.getByLabel("Value").fill("100.00");
    await expect(page.getByLabel("Rule id")).toHaveValue("cash-below-100");
    await expect(form(page)).toContainText("Fires when cash is below $100.00.");
    await expect(form(page)).toContainText("Condition: cash<100.00");
    await scan(page);

    await form(page).getByRole("button", { name: "Set rule" }).click();
    await expect(form(page)).toHaveCount(0);
    const item = ruleItem(page, "cash-below-100");
    await expect(item.getByRole("heading", { name: "cash-below-100" })).toBeFocused();
    await expect(page.locator('[data-part="status"]')).toHaveText("Rule cash-below-100 set.");

    // It fires at once, at x1: the strip, the rule, the tab, the speed.
    const row = strip(page).locator(".alert-row");
    await expect(row).toHaveCount(1);
    await expect(row).toHaveAttribute("data-new", "true");
    await expect(row).toContainText("▲ ALERT");
    await expect(row).toContainText("cash-below-100");
    await expect(row).toContainText("Cash is below $100.00 (cash<100.00)");
    await expect(row).toContainText("observed $80.00");
    await expect(row).toContainText(/fired \d\d:\d\d:\d\d UTC/);
    await expect(row).toContainText("‖ Holds speed at x1");
    await expect(item.locator(".chip")).toHaveText("▲ FIRING");
    await expect(item).toContainText("‖ Holds speed at x1");
    await expect(alertsTab(page)).toHaveAccessibleName("Alerts, 1 firing");
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
    await expect(option(page, "x10")).toHaveAttribute("data-held", "true");
    // A held option explains instead of sending; the explanation words the rule.
    await option(page, "x10").click({ force: true }); // aria-disabled: held
    const held = page.getByRole("dialog", { name: "Speed held at x1" });
    await expect(held).toContainText("Cash is below $100.00 (cash<100.00)");
    await page.keyboard.press("Escape");
    await expect(held).toHaveCount(0);

    // The hidden tab's title counts it; visible again, it does not.
    await setHidden(page, true);
    await expect(page).toHaveTitle("(1) ▲ Low cash — arch_gm");
    await setHidden(page, false);
    await expect(page).toHaveTitle("Low cash — arch_gm");
    await scan(page);

    // Acknowledged from the strip: the row leaves, the speed is released, at x1.
    await strip(page).getByRole("button", { name: "Acknowledge cash-below-100" }).click();
    await expect(strip(page)).toHaveCount(0);
    await expect(option(page, "x1")).toBeFocused();
    await expect(item.locator(".chip")).toHaveText("△ FIRING · ACKNOWLEDGED");
    await expect(item.locator('[data-part="hold"]')).toHaveCount(0);
    await expect(option(page, "x10")).not.toHaveAttribute("data-held", "true");
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
    await expect(alertsTab(page)).toHaveAccessibleName("Alerts, 1 firing, acknowledged");

    // Deleted, after asking.
    await item.getByRole("button", { name: "Delete cash-below-100" }).click();
    const confirm = item.locator(".inline-confirm");
    await expect(confirm).toContainText("Delete rule cash-below-100? Its alert resolves.");
    await expect(confirm.getByRole("button", { name: "Cancel" })).toBeFocused();
    await scan(page);
    await confirm.getByRole("button", { name: "Delete", exact: true }).click();
    await expect(item).toHaveCount(0);
    await expect(page.locator('[data-figure="rules-count"]')).toContainText("0 of 32");
    await expect(page.locator('[data-part="status"]')).toHaveText("Rule cash-below-100 deleted.");

    // The log, newest first.
    await page.getByRole("button", { name: "Log", exact: true }).click();
    const log = page.locator('[data-table="alert-log"] tbody tr');
    await expect(log.locator("td:nth-child(3)")).toHaveText([
      "rule deleted",
      "△ acknowledged",
      "▲ fired",
    ]);
    await expect(log.nth(2).locator("td:nth-child(4)")).toHaveText("$80.00");
    await scan(page);
  });

  test("set on a box fires, is acknowledged in the tab, and resolves by itself", async ({
    page,
  }) => {
    await start(page, "ui-alert");
    await page
      .getByRole("group", { name: "Map", exact: true })
      .locator('.map-box-hit[aria-label^="App server,"]')
      .click();
    await page.getByRole("button", { name: "New rule on this box" }).click();
    await expect(alertsTab(page)).toHaveAttribute("aria-selected", "true");
    await expect(page.getByLabel("Watch")).toHaveValue("app.cpu");
    await expect(page.getByLabel("Condition")).toBeFocused();
    await expect(page.getByLabel("Condition")).toHaveValue(">");
    await expect(page.getByLabel("Condition").locator("option")).toContainText(["has no data"]);
    await page.getByLabel("Condition").selectOption({ label: "has no data" });
    await expect(page.getByLabel("Value")).toHaveCount(0);
    await expect(page.getByLabel("Rule id")).toHaveValue("app-cpu-nodata");
    await page.getByLabel("Condition").selectOption({ label: "is below" });
    await page.getByLabel("Value").fill("1");
    await expect(page.getByLabel("Rule id")).toHaveValue("app-cpu-below-1");
    await page.getByRole("button", { name: "Set rule" }).click();
    const item = ruleItem(page, "app-cpu-below-1");
    await expect(item.locator(".chip")).toHaveText("● RESOLVED");

    // The night's CPU is under 1% from the first minute's sample.
    await option(page, "x10,000").click();
    await expect(strip(page).locator(".alert-row")).toHaveCount(1, { timeout: 15_000 });
    await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
    await expect(item.locator(".chip")).toHaveText("▲ FIRING");
    await expect(strip(page)).toContainText("App server CPU is below 1% (app.cpu<1)");

    await item.getByRole("button", { name: "Acknowledge app-cpu-below-1" }).click();
    await expect(item.locator(".chip")).toHaveText("△ FIRING · ACKNOWLEDGED");
    await expect(item.getByRole("heading", { name: "app-cpu-below-1" })).toBeFocused();
    await expect(strip(page)).toHaveCount(0);

    // Released: x10,000 runs to the morning, when the CPU rises past 1%.
    await option(page, "x10,000").click();
    await page.getByRole("button", { name: "Log", exact: true }).click();
    await expect(page.locator('[data-table="alert-log"]')).toContainText("● resolved", {
      timeout: 20_000,
    });
  });

  test("draws attention three times, then stays; never under reduced motion", async ({
    page,
    cli,
  }) => {
    await start(page, "ui-alert");
    json(await cli("alert", "set", "low", "cash<100.00", "--json"));
    const row = strip(page).locator(".alert-row");
    await expect(row).toHaveAttribute("data-new", "true");
    const style = await row.evaluate((el) => {
      const s = getComputedStyle(el);
      return { name: s.animationName, iterations: s.animationIterationCount };
    });
    expect(style).toEqual({ name: "alert-enter, alert-attention", iterations: "1, 3" });
    // Over in under four seconds, then steady.
    await expect
      .poll(() => row.evaluate((el) => el.getAnimations().length), { timeout: 5_000 })
      .toBe(0);

    // A reload learns the row from a read: steady.
    await page.reload();
    await expect(row).toHaveCount(1);
    await expect(row).not.toHaveAttribute("data-new", "true");
  });

  test("counts rows past the strip's with no attention; an unanswered Acknowledge was not sent", async ({
    page,
    cli,
  }) => {
    await start(page, "ui-alert");
    // Three rules that fire on the same tick, the night's first sample.
    for (const rule of ["cpu-a", "cpu-b", "cpu-c"]) {
      json(await cli("alert", "set", rule, "app.cpu<1", "--json"));
    }
    await option(page, "x10,000").click();
    const rows = strip(page).locator(".alert-row");
    await expect(rows).toHaveCount(2, { timeout: 15_000 });
    await expect(strip(page).locator(".alert-more")).toHaveText("+1 more firing");
    await expect(rows.nth(0)).toHaveAttribute("data-rule", "cpu-a");
    await expect(rows.nth(1)).toHaveAttribute("data-rule", "cpu-b");

    // An Acknowledge that gets no answer: once the rules are read again
    // (a rule set elsewhere), the alert still firing says it was not sent.
    const ack = "**/v1/games/*/alerts/*/ack";
    await page.route(ack, (route) => route.abort("internetdisconnected"));
    const stripAck = strip(page).getByRole("button", { name: "Acknowledge cpu-a" });
    await stripAck.click();
    await expect(stripAck).not.toHaveAttribute("aria-busy", "true");
    await expect(strip(page).locator(".field-error")).toHaveCount(0);
    json(await cli("alert", "set", "cpu-high", "app.cpu>99", "--json"));
    const notSent = "Not sent: the connection dropped. Try again.";
    await expect(strip(page).locator('[data-rule="cpu-a"] .field-error')).toHaveText(notSent);

    // The same in the held explanation.
    await option(page, "x10").click({ force: true }); // aria-disabled: held
    const held = page.getByRole("dialog", { name: "Speed held at x1" });
    const heldRow = held.locator('[data-rule="cpu-b"]');
    await heldRow.getByRole("button", { name: "Acknowledge" }).click();
    await expect(heldRow.getByRole("button", { name: "Acknowledge" })).not.toHaveAttribute(
      "aria-busy",
      "true",
    );
    await expect(heldRow.locator(".field-error")).toHaveCount(0);
    json(await cli("alert", "set", "cpu-higher", "app.cpu>98", "--json"));
    await expect(heldRow.locator(".field-error")).toHaveText(notSent);
    await scan(page);
    await page.keyboard.press("Escape");

    // Acknowledged for real: the row counted in "+1 more firing" comes
    // into view, steady.
    await page.unroute(ack);
    await stripAck.click();
    await expect(rows).toHaveCount(2);
    await expect(rows.nth(1)).toHaveAttribute("data-rule", "cpu-c");
    await expect(rows.nth(1)).not.toHaveAttribute("data-new", "true");
  });

  test.describe("under reduced motion", () => {
    test.use({ reducedMotion: "reduce" });

    test("enters with no attention", async ({ page, cli }) => {
      await start(page, "ui-alert");
      json(await cli("alert", "set", "low", "cash<100.00", "--json"));
      const row = strip(page).locator(".alert-row");
      await expect(row).toHaveCount(1);
      const iterations = await row.evaluate((el) => getComputedStyle(el).animationIterationCount);
      expect(iterations.split(",").every((x) => x.trim() === "1")).toBe(true);
      await expect
        .poll(() => row.evaluate((el) => el.getAnimations().length), { timeout: 1_000 })
        .toBe(0);
    });
  });
});

test.describe("the alert strip under the top bar's popovers", () => {
  test.beforeEach(({ browserName }) => {
    test.skip(browserName !== "chromium", "browser-independent");
  });

  test("the open View menu draws over a firing alert's strip", async ({ page, cli }) => {
    // ux D212: a menu, popover or tip draws over the alert strip while open.
    await page.setViewportSize({ width: 1280, height: 720 });
    await start(page, "ui-alert");
    json(await cli("alert", "set", "cash-below-100", "cash<100.00", "--json"));
    await expect(strip(page).locator(".alert-row")).toHaveCount(1);

    await page.getByRole("button", { name: "View" }).click();
    const menu = page.getByRole("menu", { name: "View" });
    const first = menu.getByRole("menuitem").first();
    await expect(first).toBeFocused();
    // The menu and the strip share ground: the test means something.
    const [m, s] = await Promise.all([menu.boundingBox(), strip(page).boundingBox()]);
    expect(m !== null && s !== null && m.y + m.height > s.y && m.y < s.y + s.height).toBe(true);
    // The item is what is hit at its own centre, nothing drawn over it.
    const hit = await first.evaluate((item) => {
      const r = item.getBoundingClientRect();
      const at = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
      return at !== null && item.contains(at);
    });
    expect(hit).toBe(true);
  });
});
