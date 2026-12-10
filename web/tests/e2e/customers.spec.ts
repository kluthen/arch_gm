// The Customers tab's v0.3 parts and the costs tab's due rule
// (screens/customers-and-cash; screens/costs), against a real archgm serve
// on ui-accounts: segments by kind, a contract segment's accounts with the
// account manager's at-risk outlook, the signals, the next 30 days
// (signed, labelled, estimates marked, ten then all) and the receivables,
// each compared with the state read beside the browser; then the
// expenses' due days. Each screen is scanned with axe; the fixtures fail
// any test whose page reports a Content-Security-Policy violation.
// @test-link [[rule_cash_timing_in_view]]
// @test-link [[rule_renewal_outlook]]
// @test-link [[rule_signals_are_business_observables]]
// @test-link [[rule_ui_holds_no_rule]]
// @test-link [[specification_ui_v03_store_slices]]
import type { APIRequestContext, Page } from "@playwright/test";
import type { State } from "../../src/api/types.gen";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const game = "ui-accounts-1";

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

async function stateOf(request: APIRequestContext): Promise<State> {
  const response = await request.get(`/v1/games/${game}`);
  expect(response.ok()).toBe(true);
  return (await response.json()) as State;
}

/** An amount as the Formats write it, for the test's USD figures. */
function usd(decimal: string): string {
  const [units = "", cents = "00"] = decimal.replace(/^-/, "").split(".");
  const grouped = units.replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  return `${decimal.startsWith("-") ? "−" : ""}$${grouped}.${cents.padEnd(2, "0")}`;
}

/** A signed amount: "+" for money in, "−" for money out, a zero unsigned. */
function signed(decimal: string): string {
  if (/^-?0+(?:\.0+)?$/.test(decimal)) return usd(decimal.replace(/^-/, ""));
  return decimal.startsWith("-") ? usd(decimal) : `+${usd(decimal)}`;
}

const WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
/** A date as the Formats write it, from the instant's UTC day. */
function day(instant: string): string {
  const d = new Date(instant);
  return `${WEEKDAYS[d.getUTCDay()]} ${instant.slice(0, 10)}`;
}

const tab = (page: Page, name: string) => page.getByRole("tab", { name, exact: true });
const option = (page: Page, name: string) =>
  page.getByRole("group", { name: "Speed" }).getByRole("button", { name, exact: true });
const panel = (page: Page) => page.getByRole("tabpanel");

async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

test.describe("the Customers tab's accounts and cash", () => {
  test("shows a contract segment's accounts with an at-risk outlook, and the next 30 days", async ({
    page,
  }) => {
    await start(page, "ui-accounts");
    await tab(page, "Customers").click();

    // Before the account manager's read, Acme & Co has no outlook. It comes
    // with the renewal_upcoming notice at 00:05 UTC, and the state read
    // again after it.
    const firms = panel(page).locator("section#segment-firms");
    const acme = firms.locator('#accounts-firms li[data-account="acme"]');
    await expect(acme.locator(".account-name")).toHaveText("Acme & Co");
    await expect(acme.locator('[data-part="outlook"]')).toHaveCount(0);
    await option(page, "x100").click();
    await expect(acme.locator('[data-part="outlook"]')).toHaveText("Renewal outlook: △ AT RISK", {
      timeout: 15_000,
    });
    await option(page, "x1").click();
    await expect(acme.locator('[data-part="outlook"]')).toHaveClass(/chip-warn/);
    await expect(page.locator('.notice-row[data-kind="renewal_upcoming"]')).toHaveCount(1);
    const state = await stateOf(page.request);
    const contract = state.segments.find((s) => s.id === "firms");
    expect(contract?.accounts?.find((a) => a.id === "acme")?.outlook).toBe("at_risk");

    // Segments by kind.
    const bakeries = panel(page).locator("section#segment-bakeries");
    await expect(bakeries.locator(".kind-tag")).toHaveText("SELF-SERVE");
    await expect(firms.locator(".kind-tag")).toHaveText("CONTRACT");
    await expect(bakeries.locator('[data-fact="price"]')).toHaveText("$49.00 a month per customer");
    await expect(bakeries.locator('[data-fact="won-push"]')).toHaveText("0");
    await expect(panel(page).locator('[data-figure="segment-firms"]')).toHaveText("2 accounts");
    await expect(firms.locator('[data-fact="price"]')).toHaveCount(0);

    // The accounts, soonest renewal first, each as the state gives it.
    await expect(firms.locator("#accounts-firms li .account-name")).toHaveText([
      "Acme & Co",
      "Brightbooks",
    ]);
    await expect(acme.locator('[data-fact="users"]')).toHaveText("120");
    await expect(acme.locator('[data-fact="contract-value"]')).toHaveText("$12,000.00 a year");
    await expect(acme.locator('[data-fact="term"]')).toHaveText("12 months, renews Wed 2027-02-03");
    await expect(acme.locator('[data-fact="invoicing"]')).toHaveText("Quarterly, net 60");
    const bright = firms.locator('#accounts-firms li[data-account="brightbooks"]');
    await expect(bright.locator('[data-part="outlook"]')).toHaveCount(0);
    await expect(bright.locator('[data-fact="invoicing"]')).toHaveText("Monthly, net 30");

    // The signals: listed by hello, a value once a frame carries it.
    await expect(panel(page).locator('[data-figure="tickets-bakeries"]')).toHaveText(/^\d+$/);
    await expect(panel(page).locator('[data-figure="tickets-firms"]')).toHaveText(/^\d+$/);
    await expect(panel(page).locator('[data-figure="social"]')).toHaveText(/^\d+$/);

    // The next 30 days: ten rows as the state sends them, then all.
    const upcoming = panel(page).locator('table[data-table="upcoming"] tbody tr');
    await expect(upcoming).toHaveCount(10);
    const rows = state.upcoming.map((u) => {
      const kind = {
        subscription_revenue: "Subscription revenue",
        invoice_payment: "Invoice payment",
        recurring_expense: "Recurring expense",
        hosting_charge: "Hosting charge",
      }[u.kind];
      return `${day(u.date)} ${kind}: ${u.label} ${signed(u.amount)}${u.estimate ? " estimate" : ""}`;
    });
    expect(rows.length).toBeGreaterThan(10);
    expect(state.upcoming.some((u) => u.kind === "invoice_payment")).toBe(true);
    expect(
      state.upcoming.some((u) => u.kind === "recurring_expense" && u.subject === "payroll"),
    ).toBe(true);
    const more = panel(page).locator('[data-part="show-all-upcoming"]');
    await expect(more).toHaveText(`Show all ${rows.length} movements`);
    await more.click();
    await expect(more).toHaveText("Show fewer");
    await expect(more).toBeFocused();
    await expect(upcoming).toHaveCount(rows.length);
    const shown = await upcoming.evaluateAll((trs) =>
      trs.map((tr) =>
        [...tr.querySelectorAll("td")].map((td) => td.textContent?.trim() ?? "").join(" "),
      ),
    );
    expect(shown).toEqual(rows);

    // The receivables, the total as sent, each account by its label.
    await expect(panel(page).locator('[data-figure="receivables"]')).toHaveText(
      usd(state.receivables.total),
    );
    await expect(
      panel(page).locator('table[data-table="receivables"] tbody tr').first().locator("td"),
    ).toHaveText(["Brightbooks", "$750.00", "Sun 2026-12-20", "Tue 2027-01-19"]);
    await scan(page);

    // The expenses' due days: payroll on the last working day.
    await tab(page, "Costs").click();
    await expect(panel(page).locator('table[data-table="expenses"] [data-part="due"]')).toHaveText([
      "paid on the 1st",
      "paid on the last working day",
    ]);
    await scan(page);
  });
});
