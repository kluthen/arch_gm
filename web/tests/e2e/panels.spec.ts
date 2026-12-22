// The Costs and Customers tabs (screens/costs; screens/customers-and-cash),
// against a real archgm serve: every amount and count on them is one the
// server sent (each is compared with the state, the ledger journal read
// beside the browser), satisfaction appears nowhere, the empty ledger and
// the charts' no-history-yet state render as designed, the selected box is
// marked in the bill, and a segment clicked on the map opens the
// Customers tab at that segment. Each screen is scanned with axe; the
// fixtures fail any test whose page reports a Content-Security-Policy
// violation.
import type { APIRequestContext, Locator, Page } from "@playwright/test";
import type { Ledger, State } from "../../src/api/types.gen";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const game = "ui-quiet-1";

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

async function read<T>(request: APIRequestContext, path: string): Promise<T> {
  const response = await request.get(path);
  expect(response.ok()).toBe(true);
  return (await response.json()) as T;
}

const stateOf = (request: APIRequestContext) => read<State>(request, `/v1/games/${game}`);

/**
 * An amount as the Formats write it, for the test's USD figures: the
 * server's string with "$", thousands separators and a true minus.
 */
function usd(decimal: string): string {
  const [units = "", cents = "00"] = decimal.replace(/^-/, "").split(".");
  const grouped = units.replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  return `${decimal.startsWith("-") ? "−" : ""}$${grouped}.${cents.padEnd(2, "0")}`;
}

const tab = (page: Page, name: string) => page.getByRole("tab", { name, exact: true });
const panel = (page: Page) => page.getByRole("tabpanel");
const figure = (page: Page, name: string) => panel(page).locator(`[data-figure="${name}"]`);
const table = (page: Page, name: string) => panel(page).locator(`table[data-table="${name}"]`);
const bodyRows = (t: Locator) => t.locator("tbody tr");
const map = (page: Page) => page.getByRole("group", { name: "Map", exact: true });
const option = (page: Page, name: string) =>
  page.getByRole("group", { name: "Speed" }).getByRole("button", { name, exact: true });

async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

/** No word of the screen names satisfaction: it is hidden, as in the API. */
// @test-link [[rule_ui_reads_player_view_only]]
async function expectNoSatisfaction(page: Page): Promise<void> {
  expect(await page.locator("body").innerText()).not.toMatch(/satisf/i);
}

test.describe("the Costs tab", () => {
  // @test-link [[rule_player_view_costs_block]]
  // @test-link [[rule_ui_holds_no_rule]]
  // @test-link [[ui_game_screen_regions]]
  test("shows the costs block as sent, the selected box marked, and an empty ledger", async ({
    page,
  }) => {
    await start(page, "ui-quiet");
    await tab(page, "Costs").click();
    const state = await stateOf(page.request);
    const costs = state.costs;

    await expect(figure(page, "monthly")).toHaveText(usd(costs.total_per_month));
    // Hosting: one row per box in the map's order, then the hosting total.
    const hosting = table(page, "hosting");
    await expect(hosting.locator("caption")).toHaveText("Hosting");
    await expect(hosting.locator("thead th")).toHaveText(["Box", "Size", "Per month"]);
    const boxes = state.boxes.map((b) => {
      const price = costs.boxes.find((c) => c.id === b.id)?.price_per_month ?? "";
      return [b.label, b.size.id, usd(price)];
    });
    const hostingRows = bodyRows(hosting);
    await expect(hostingRows).toHaveCount(boxes.length + 1);
    for (const [i, cells] of boxes.entries()) {
      await expect(hostingRows.nth(i).locator("td")).toHaveText(cells);
    }
    await expect(hostingRows.last()).toHaveClass(/row-total/);
    await expect(hostingRows.last().locator("td")).toHaveText([
      "Hosting total",
      "",
      usd(costs.hosting_per_month),
    ]);
    // Expenses: each line, the expenses total, the total monthly cost.
    const expenses = table(page, "expenses");
    await expect(expenses.locator("caption")).toHaveText("Recurring expenses");
    const lines = costs.recurring_expenses.map((e) => [e.label, usd(e.amount)]);
    await expect(bodyRows(expenses)).toHaveCount(lines.length + 2);
    for (const [i, cells] of lines.entries()) {
      await expect(bodyRows(expenses).nth(i).locator("td")).toHaveText(cells);
    }
    await expect(bodyRows(expenses).nth(lines.length).locator("td")).toHaveText([
      "Expenses total",
      usd(costs.expenses_per_month),
    ]);
    await expect(bodyRows(expenses).last().locator("td")).toHaveText([
      "Total monthly cost",
      usd(costs.total_per_month),
    ]);
    // The share bar: a segment per box, then the expenses, none selected.
    const share = panel(page).locator(".share-bar");
    await expect(share).toHaveAttribute("aria-hidden", "true");
    await expect(share.locator("i")).toHaveCount(state.boxes.length + 1);
    await expect(share.locator("i[data-selected]")).toHaveCount(0);
    await expect(hosting.locator("tr[data-selected]")).toHaveCount(0);

    // Unbilled hosting: the state's, as the frames carry it; the chart has no history yet.
    await expect(figure(page, "unbilled")).toHaveText(usd(state.unbilled));
    await expect(
      panel(page).getByText("Hosting used this month, billed on the 1st of next month."),
    ).toBeVisible();
    await expect(panel(page).locator(".chart-message")).toHaveText(
      "No history yet: the first minute is recorded at 00:01:00 UTC.",
    );
    // No money has moved before the first billing.
    await expect(panel(page).locator(".empty-state")).toHaveText(
      "No money has moved yet. Revenue, invoices, hosting and expenses are entered as they fall due.",
    );
    await expectNoSatisfaction(page);
    await scan(page);

    // A box selected on the map is marked in the bill, row and share alike.
    await map(page).locator('.map-box-hit[aria-label^="App server,"]').click();
    await expect(tab(page, "Box")).toHaveAttribute("aria-selected", "true");
    await tab(page, "Costs").click();
    await expect(hosting.locator("tr[data-selected=true]")).toHaveCount(1);
    await expect(hosting.locator("tr[data-selected=true] td").first()).toHaveText(
      "Selected: App server",
    );
    await expect(share.locator('i[data-key="app"]')).toHaveAttribute("data-selected", "true");
    await expect(share.locator("i[data-selected]")).toHaveCount(1);
  });

  test("lists the ledger newest first, each entry as the journal holds it", async ({ page }) => {
    await start(page, "ui-quiet");
    await tab(page, "Costs").click();
    // Run until past the billing of 1 February: it enters the ledger.
    await option(page, "Run until").click();
    const popover = page.getByRole("dialog", { name: "Run until" });
    await popover.getByRole("radio", { name: "A chosen instant" }).check();
    await popover.getByLabel("Date (UTC)").fill("2027-02-01");
    await popover.getByLabel("Time (UTC)").fill("01:00");
    await popover.getByRole("button", { name: "Run", exact: true }).click();
    await expect(page.locator(".speed-reason")).toHaveText(/^Run until reached /, {
      timeout: 30_000,
    });
    const { ledger } = await read<Ledger>(page.request, `/v1/games/${game}/ledger`);
    expect(ledger.length).toBeGreaterThan(0);
    const kinds: Record<string, string> = {
      subscription_revenue: "Subscription revenue",
      hosting_charge: "Hosting charge",
      recurring_expense: "Recurring expense",
    };
    const rows = bodyRows(table(page, "ledger"));
    await expect(table(page, "ledger").locator("thead th")).toHaveText([
      "Time (UTC)",
      "Kind",
      "Label",
      "Amount",
    ]);
    await expect(rows).toHaveCount(ledger.length);
    for (const [i, entry] of [...ledger].reverse().entries()) {
      const [date = "", time = ""] = entry.time.replace(/Z$/, "").split("T");
      const signed = entry.amount.startsWith("-") ? usd(entry.amount) : `+${usd(entry.amount)}`;
      const cells = rows.nth(i).locator("td");
      await expect(cells.nth(0)).toContainText(`${date.slice(5)} ${time}`);
      await expect(cells.nth(1)).toHaveText(kinds[entry.kind] ?? entry.kind);
      await expect(cells.nth(2)).toHaveText(entry.description);
      await expect(cells.nth(3)).toHaveText(signed);
    }
    // The bill after the billing is still the costs block's, and the unbilled hosting the state's.
    const state = await stateOf(page.request);
    await expect(figure(page, "monthly")).toHaveText(usd(state.costs.total_per_month));
    await expect(figure(page, "unbilled")).toHaveText(usd(state.unbilled));
    await expectNoSatisfaction(page);
    await scan(page);
  });
});

test.describe("the Customers tab", () => {
  // @test-link [[rule_ui_holds_no_rule]]
  // @test-link [[rule_business_observables_history]]
  // @test-link [[req_ui_game_screen]]
  test("shows customers, segments, MRR, cash and the overdraft as sent", async ({ page }) => {
    await start(page, "ui-quiet");
    await tab(page, "Customers").click();
    const state = await stateOf(page.request);

    await expect(figure(page, "customers")).toHaveText(String(state.customers));
    for (const seg of state.segments) {
      const section = panel(page).locator(`section#segment-${seg.id}`);
      await expect(section.getByRole("heading", { level: 3 })).toHaveText(seg.label);
      await expect(figure(page, `segment-${seg.id}`)).toHaveText(String(seg.customers));
      await expect(figure(page, `segment-${seg.id}`)).toHaveAttribute(
        "aria-label",
        `${seg.customers} customers`,
      );
      await expect(section.locator('[data-fact="price"]')).toHaveText(
        `${usd(seg.price_per_month)} a month per customer`,
      );
      await expect(section.locator('[data-fact="local-time"]')).toHaveText(
        new RegExp(`^\\d\\d:\\d\\d \\(UTC\\${seg.utc_offset}\\)$`),
      );
      // Its support tickets' chart, then its customers' (hello lists the segment's tickets).
      await expect(section.locator('figcaption [data-part="caption"]')).toHaveText([
        `Support tickets from ${seg.label}, last hour`,
        `Customers in ${seg.label}`,
      ]);
      await expect(section.getByRole("figure").last()).toHaveAccessibleName(
        `Customers in ${seg.label}`,
      );
    }
    // At 00:00 UTC the segment at +01:00 reads 01:00.
    await expect(panel(page).locator('[data-fact="local-time"]').first()).toHaveText(
      "01:00 (UTC+01:00)",
    );
    await expect(figure(page, "mrr")).toHaveText(usd(state.mrr));
    await expect(figure(page, "cash")).toHaveText(usd(state.cash));
    await expect(panel(page).locator('[data-fact="overdraft"]')).toHaveText(
      usd(state.costs.overdraft),
    );
    await expect(panel(page).locator('[data-part="bankruptcy"]')).toHaveText(
      "Bankruptcy if cash falls below $0.00: the game is lost.",
    );
    // Each chart: before the first minute, no history yet.
    await expect(panel(page).locator('figcaption [data-part="caption"]')).toHaveText([
      "Customers",
      ...state.segments.flatMap((s) => [
        `Support tickets from ${s.label}, last hour`,
        `Customers in ${s.label}`,
      ]),
      "Social mentions, last hour",
      "MRR",
      "Cash",
    ]);
    await expect(panel(page).locator(".chart-message").first()).toHaveText(
      "No history yet: the first minute is recorded at 00:01:00 UTC.",
    );
    await expectNoSatisfaction(page);
    await scan(page);

    // Once minutes have passed, the charts draw what the history read serves.
    await option(page, "x1000").click();
    await expect(page.locator(".clock-main")).not.toHaveText(/00:0\d:\d\d UTC$/);
    await option(page, "x1").click();
    await expect(panel(page).locator("svg.chart")).toHaveCount(2 * state.segments.length + 4);
    const after = await stateOf(page.request);
    await expect(figure(page, "cash")).toHaveText(usd(after.cash));
    await expect(figure(page, "mrr")).toHaveText(usd(after.mrr));
    await expect(figure(page, "customers")).toHaveText(String(after.customers));
  });

  // @test-link [[ui_game_screen_regions]]
  test("opens at the segment clicked on the map", async ({ page }) => {
    await start(page, "ui-quiet");
    await tab(page, "Costs").click();
    await map(page).locator(".map-segment-hit").click();
    await expect(tab(page, "Customers")).toHaveAttribute("aria-selected", "true");
    const heading = panel(page).locator("section#segment-bakeries h3");
    await expect(heading).toBeFocused();
    const top = await page.evaluate(() => {
      const scroller = document.querySelector(".layout-rail-scroll");
      const section = document.querySelector("#segment-bakeries");
      if (scroller === null || section === null) throw new Error("not drawn");
      return section.getBoundingClientRect().top - scroller.getBoundingClientRect().top;
    });
    expect(Math.abs(top)).toBeLessThanOrEqual(1);
    await scan(page);
  });
});
