// What owned hardware costs, on screen (screens/costs; screens/briefing,
// The Sites Part; screens/customers-and-cash, Next 30 days), against a
// real archgm serve on ui-sites: the briefing's sites before a game, from
// the scenarios listing (each site's kind, travel, remote hands and
// contractor, and where the player starts); then, in the game, the Costs
// tab's box on a site as owned, the service fees as the costs block sends
// them (the office's line and the app server's support contract, none for
// the colo's line, which the rent covers), the next 30 days' fees on the
// 1st, and a trip's travel booked in the ledger. Each screen is scanned
// with axe; the fixtures fail any test whose page reports a
// Content-Security-Policy violation.
// @test-link [[rule_scenarios_listing]]
// @test-link [[rule_player_view_costs_block]]
// @test-link [[rule_hardware_ledger_entry_kinds]]
// @test-link [[rule_cash_timing_in_view]]
import type { APIRequestContext, Locator, Page } from "@playwright/test";
import type { State } from "../../src/api/types.gen";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const game = "ui-sites-1";

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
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

const tab = (page: Page, name: string) => page.getByRole("tab", { name, exact: true });
const table = (page: Page, name: string) => page.locator(`table[data-table="${name}"]`);
const bodyRows = (t: Locator) => t.locator("tbody tr");

/** The scan, once any entering motion has ended. */
async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

test("the briefing names the sites before a game, with their facts and the start place", async ({
  page,
}) => {
  await page.goto("/scenarios/ui-sites");
  const sites = page.locator("section[aria-labelledby='briefing-sites']");
  await expect(sites.locator("h2")).toHaveText("Sites");
  await expect(sites.locator("p.ink-2").first()).toHaveText(
    "Where your hardware stands. A repair needs someone on site.",
  );
  const items = sites.locator("ul[data-part='site-list'] > li");
  await expect(items.locator("> p")).toHaveText([
    "The office: office",
    "The colo: shared premises",
  ]);
  await expect(items.nth(0).locator("dt")).toHaveText(["Travel", "Remote hands", "Contractor"]);
  await expect(items.nth(0).locator("dd")).toHaveText([
    "40 min, $6.00",
    "$60.00 per intervention",
    "$90.00 per intervention",
  ]);
  await expect(items.nth(1).locator("dd")).toHaveText([
    "2 h 0 min, $20.00",
    "None",
    "$120.00 per intervention",
  ]);
  await expect(sites.locator("p[data-part='start-place']")).toHaveText("You start elsewhere.");
  // The Sites part sits between the customers and the objectives.
  await expect(page.locator("main h2")).toHaveText([
    "Briefing",
    "Customers",
    "Sites",
    "Objectives",
  ]);
  await scan(page);
});

test("the Costs tab shows the owned box and each service fee as sent, and the ledger a trip", async ({
  page,
  cli,
}) => {
  await page.goto("/scenarios/ui-sites");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
  await tab(page, "Costs").click();
  const state = await stateOf(page.request);
  const costs = state.costs;

  // The app server is on the office: owned, no hosting charge; the
  // database in the cloud is billed hosting.
  const hosting = bodyRows(table(page, "hosting"));
  const app = hosting.filter({ hasText: "App server" });
  await expect(app.locator("td")).toHaveText(["App server", "tower-1", "Owned, no hosting charge"]);
  await expect(app.locator("td.num span.ink-2")).toHaveText("Owned, no hosting charge");
  const db = costs.boxes.find((b) => b.id === "db");
  await expect(hosting.filter({ hasText: "Database" }).locator("td")).toHaveText([
    "Database",
    "db-1",
    usd(db?.price_per_month ?? ""),
  ]);

  // The service fees: the office's line and the support contract, in the
  // block's order, the colo's line not among them; no total row.
  const fees = costs.service_fees ?? [];
  expect(fees.map((f) => f.subject)).toContain("line1");
  expect(fees.map((f) => f.subject)).not.toContain("line2");
  const feeTable = table(page, "service-fees");
  await expect(feeTable.locator("caption")).toHaveText("Service fees");
  await expect(feeTable.locator("thead th")).toHaveText(["Service", "Per month"]);
  await expect(bodyRows(feeTable)).toHaveCount(fees.length);
  for (const [i, f] of fees.entries()) {
    await expect(bodyRows(feeTable).nth(i).locator("td")).toHaveText([f.label, usd(f.amount)]);
  }
  await expect(feeTable.locator("tr.row-total")).toHaveCount(0);
  await expect(page.locator('[data-figure="monthly"]')).toHaveText(usd(costs.total_per_month));
  await scan(page);

  // The next 30 days: each fee on the 1st, in the server's words.
  await tab(page, "Customers").click();
  const upcoming = state.upcoming.filter((u) => u.kind === "service_fee");
  expect(upcoming.length).toBe(fees.length);
  const show = page.locator('[data-part="show-all-upcoming"]');
  if ((await show.count()) > 0) await show.click();
  for (const u of upcoming) {
    await expect(
      bodyRows(table(page, "upcoming")).filter({ hasText: `Service fee: ${u.label}` }),
    ).toHaveText([new RegExp(`Mon 2027-02-01.*${escape(usd(u.amount))}`)]);
  }

  // A trip to the office books its travel, shown in the ledger's words.
  json(await cli("act", "go_on_site", "office", "--game", game, "--json"));
  await tab(page, "Costs").click();
  const travel = bodyRows(table(page, "ledger")).filter({ hasText: "Travel" });
  await expect(travel.locator("td").nth(1)).toHaveText("Travel");
  await expect(travel.locator("td").nth(3)).toHaveText("−$6.00");
  await scan(page);
});

/** A string matched as it is inside a regular expression. */
function escape(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}
