// What owned hardware costs, on screen (screens/costs; screens/briefing,
// The Sites Part; screens/customers-and-cash, Next 30 days), against a
// real archgm serve on ui-sites: the briefing's sites before a game, from
// the scenarios listing (each site's kind, travel, remote hands and
// contractor, and where the player starts); then, in the game, the Costs
// tab's box on a site as owned, the service fees as the costs block sends
// them (the office's line and the app server's support contract, none for
// the colo's line, which the rent covers), the next 30 days' fees on the
// 1st, and a trip's travel booked in the ledger. The objectives' words
// (screens/briefing, Objective Wording): a customer count kept of the
// segment's start. The briefing drawer's sites, from the game's state
// (screens/briefing, In-game Drawer). A rule on a box's array composed in
// the alert rule form (screens/alert-rules, Composing the Condition).
// Each screen is scanned with axe; the fixtures fail any test whose page
// reports a Content-Security-Policy violation.
// @test-link [[rule_scenarios_listing]]
// @test-link [[rule_ui_customer_count_words]]
// @test-link [[rule_hardware_health_sensor]]
// @test-link [[req_ui_alert_rules]]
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
  // The customer count, kept of the segment's start as the listing gives it.
  await expect(page.locator("section[aria-labelledby='briefing-objectives'] ol > li")).toHaveText([
    "Survive to the end without going bankrupt",
    "Keep at least 8 of your 10 customers in Bakeries on Mon 2027-02-15",
  ]);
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

test("the game words the objectives, the drawer names the sites, and a rule watches an array", async ({
  page,
  cli,
}) => {
  await page.goto("/scenarios/ui-sites");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();

  // The rail's objectives, worded as the briefing words them.
  await expect(page.locator("[data-region='rail-objectives'] ol > li").nth(1)).toContainText(
    "Keep at least 8 of your 10 customers in Bakeries on Mon 2027-02-15",
  );

  // The briefing drawer: the sites from the state, with their local time.
  await page
    .getByRole("button", {
      name: `${"A server in the office, a database in the cloud"}, game ${game}`,
    })
    .click();
  const drawer = page.getByRole("dialog", { name: "Briefing" });
  await expect(drawer).toBeVisible();
  await expect(drawer.locator("h3.caps")).toHaveText(["Customers", "Sites", "Objectives"]);
  await expect(drawer.locator("ul[data-part='site-list'] > li > p")).toHaveText([
    "The office: office, local time UTC+01:00",
    "The colo: shared premises, local time UTC+01:00",
  ]);
  await expect(drawer.locator("ul[data-part='site-list'] > li").nth(0).locator("dd")).toHaveText([
    "40 min, $6.00",
    "$60.00 per intervention",
    "$90.00 per intervention",
  ]);
  await expect(drawer.locator("p[data-part='start-place']")).toHaveText("You start elsewhere.");
  await expect(drawer.locator("ol > li").nth(1)).toHaveText(
    "Keep at least 8 of your 10 customers in Bakeries on Mon 2027-02-15",
  );
  await scan(page);
  await drawer.getByRole("button", { name: "Close the briefing" }).click();
  await expect(drawer).toHaveCount(0);

  // The alert rule form: the sensor's observables under Hardware.
  await page.getByRole("tab", { name: /^Alerts/ }).click();
  await page.getByRole("button", { name: "New rule", exact: true }).click();
  const form = page.getByRole("form", { name: "New alert rule" });
  const watch = page.getByLabel("Watch");
  await expect(watch).toBeVisible();
  // Read in the page's world through CSS, not the label engine nor a named
  // role: Firefox crashes when both worlds read element references (ISS-001).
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
  const hardware = groups.find(([label]) => label === "Hardware");
  expect(hardware?.[1]).toEqual(expect.arrayContaining(["App server array", "The office power"]));
  expect(groups.map(([label]) => label).indexOf("Hardware")).toBe(
    groups.map(([label]) => label).indexOf("Customers") - 1,
  );

  await watch.selectOption({ label: "App server array" });
  await expect(page.getByLabel("Condition")).toHaveValue(">=");
  await expect(page.getByLabel("Condition").locator("option")).toContainText(["has no data"]);
  await expect(form).toContainText("0 ok, 1 degraded, 2 rebuilding, 3 lost.");
  await expect(form.locator(".input-suffix")).toHaveText("");
  await expect(form.locator('[data-part="preview"]')).toContainText("Now: 0, ok");
  await page.getByLabel("Value").fill("1");
  await expect(page.getByLabel("Rule id")).toHaveValue("app-array-at-or-above-1");
  await expect(form).toContainText(
    "Fires when App server array is at or above 1 (degraded, rebuilding or lost).",
  );
  await expect(form).toContainText("Condition: app.array>=1");
  await scan(page);

  await form.getByRole("button", { name: "Set rule" }).click();
  await expect(form).toHaveCount(0);
  await expect(page.locator('li[data-rule="app-array-at-or-above-1"]')).toContainText(
    "App server array is at or above 1 (degraded, rebuilding or lost)",
  );
  const listed = json(await cli("alert", "list", "--game", game, "--json")) as unknown as {
    alerts: { rule: string; condition: string }[];
  };
  expect(listed.alerts).toContainEqual(
    expect.objectContaining({ rule: "app-array-at-or-above-1", condition: "app.array>=1" }),
  );
});

/** A string matched as it is inside a regular expression. */
function escape(text: string): string {
  return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}
