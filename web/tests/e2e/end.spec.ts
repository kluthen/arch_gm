// The end of a game (flows/game-end; screens/result), against a real
// archgm serve: the short test scenario played at x10,000 to its end, the
// result replacing the game screen with the server's figures, the final
// game screen read-only behind its Ended banner, and the same result
// reviewed from the games list. Each screen is scanned with axe; the
// fixtures fail any test whose page reports a Content-Security-Policy
// violation.
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const id = "ui-short-1";

interface ServerResult {
  outcome: string;
  failures: string[];
  cash: string;
  segments: {
    id: string;
    customers_start: number;
    customers_end: number;
    won: number;
    won_acquisition: number;
    won_push: number;
    won_offer: number;
    lost_unhappy: number;
    lost_other: number;
    not_won: number;
    accounts?: { id: string; label: string; outcome: string; cause?: string }[];
    renewed?: number;
    lost_accounts?: number;
    pending?: number;
  }[];
}

/** The result page's customers table, row label to every segment's value. */
async function columns(page: Page): Promise<string[][]> {
  const rows = page
    .getByRole("table", { name: "Customers, accounts and MRR by segment" })
    .locator("tbody tr");
  return rows.evaluateAll((trs) =>
    trs.map((tr) => [
      tr.querySelector("th")?.textContent?.trim() ?? "",
      ...[...tr.querySelectorAll("td")].map((td) => td.textContent?.trim() ?? ""),
    ]),
  );
}

function json(r: CliResult): ServerResult {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as ServerResult;
}

/** The result page's customers table, row label to value. */
async function customers(page: Page): Promise<string[][]> {
  const rows = page
    .getByRole("table", { name: "Customers, accounts and MRR by segment" })
    .locator("tbody tr");
  return rows.evaluateAll((trs) =>
    trs.map((tr) => [
      tr.querySelector("th")?.textContent?.trim() ?? "",
      tr.querySelector("td")?.textContent?.trim() ?? "",
    ]),
  );
}

/** What the result page shows, to compare one showing with another. */
async function shown(page: Page) {
  return {
    outcome: await page.getByRole("heading", { level: 1 }).textContent(),
    reason: await page.locator("section[data-region=outcome] p").textContent(),
    objectives: await page.locator("[data-region=result-objectives] li").allTextContents(),
    customers: await customers(page),
    money: await page.locator("[data-region=result-money] .stat").allTextContents(),
  };
}

// @test-link [[rule_ui_shows_result_at_end]]
// @test-link [[rule_end_of_game_result]]
// @test-link [[rule_customers_not_won_tracked]]
// @test-link [[user_story_learner_resumes_a_game]]
// @test-link [[specification_game_screen_modes]]
// @test-link [[ui_app_routes]]
test("the short scenario's end gives way to its result, then reviews the same", async ({
  page,
  cli,
}) => {
  test.setTimeout(120_000);
  await page.goto("/scenarios/ui-short");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${id}$`));
  await page.getByRole("group", { name: "Speed" }).getByRole("button", { name: "x10,000" }).click();

  // The live end: the result replaces the game screen, focus on its outcome.
  await expect(page).toHaveURL(new RegExp(`/games/${id}/result$`), { timeout: 90_000 });
  const outcome = page.getByRole("heading", { level: 1 });
  await expect(outcome).toHaveAccessibleName("Won");
  await expect(outcome).toBeFocused();
  await expect(page).toHaveTitle(`Won · ${id} · arch_gm`);
  await expect(page.locator("section[data-region=outcome] p")).toHaveText(
    "Every objective was met at the end of the scenario.",
  );
  for (const name of ["Objectives", "Customers", "Money"]) {
    await expect(page.getByRole("heading", { level: 2, name })).toBeVisible();
  }
  await expect(page.getByRole("link", { name: "See the final game screen" })).toBeVisible();
  // The tab forgot its lease; no leave was needed.
  expect(
    await page.evaluate((key) => sessionStorage.getItem(key), `archgm.lease.${id}`),
  ).toBeNull();

  // Every figure is the server's: customers lost by cause and not won.
  const result = json(await cli("result", "--game", id, "--json"));
  expect(result.outcome).toBe("won");
  expect(result.failures).toEqual([]);
  const [segment] = result.segments;
  expect(await customers(page)).toEqual([
    ["At the start", String(segment!.customers_start)],
    ["At the end", String(segment!.customers_end)],
    ["Won", String(segment!.won)],
    ["Won by organic acquisition", String(segment!.won_acquisition)],
    ["Won from marketing pushes", String(segment!.won_push)],
    ["Won through offers", String(segment!.won_offer)],
    ["Lost, unhappy with the service", String(segment!.lost_unhappy)],
    ["Lost for other reasons", String(segment!.lost_other)],
    ["Not won", segment!.not_won.toFixed(1)],
    // A self-serve segment has no accounts: not applicable.
    ["Accounts renewed", "–not applicable"],
    ["Accounts lost", "–not applicable"],
    ["Accounts pending", "–not applicable"],
    ["MRR at the start", expect.stringMatching(/^\$[\d,]+\.\d{2}$/)],
    ["MRR at the end", expect.stringMatching(/^\$[\d,]+\.\d{2}$/)],
  ]);
  // A segment's column head stands over its figures, right-aligned with them.
  const edges = await page
    .getByRole("table", { name: "Customers, accounts and MRR by segment" })
    .evaluate((table) => {
      // The right edge of what a cell shows: its text, words only read
      // aloud (.visually-hidden, clipped) left out.
      const right = (el: Element | null) => {
        const walker = document.createTreeWalker(el!, NodeFilter.SHOW_TEXT);
        let edge = -Infinity;
        for (let node = walker.nextNode(); node !== null; node = walker.nextNode()) {
          if (node.parentElement?.closest(".visually-hidden") || !node.textContent?.trim()) {
            continue;
          }
          const range = document.createRange();
          range.selectNodeContents(node);
          edge = Math.max(edge, range.getBoundingClientRect().right);
        }
        return Math.round(edge);
      };
      return {
        head: right(table.querySelector("thead th")),
        figures: [...table.querySelectorAll("tbody td.num")].map(right),
      };
    });
  for (const figure of edges.figures) expect(figure).toBe(edges.head);
  await expectAccessible(page);
  const live = await shown(page);

  // The result replaced the game screen in the history.
  await page.goBack();
  await expect(page).toHaveURL(/\/scenarios\/ui-short$/);
  await page.goForward();
  await expect(page).toHaveURL(new RegExp(`/games/${id}/result$`));

  // The final game screen: read-only, its Ended banner leading back.
  await page.getByRole("link", { name: "See the final game screen" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${id}$`));
  await expect(page.locator(".banner-ended")).toBeVisible();
  await expect(page.locator("[data-region=map]")).toBeVisible();
  await expect(page.getByRole("group", { name: "Speed" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Leave game" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Acknowledge", exact: true })).toHaveCount(0);
  await expectAccessible(page);
  await page.getByRole("link", { name: "See the result" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${id}/result$`));
  await expect(page.getByRole("heading", { level: 1 })).toBeFocused();

  // Reviewing from the games list shows the same result.
  await page.getByRole("link", { name: "Back to games" }).click();
  await expect(page).toHaveURL(/\/$/);
  await page.getByRole("link", { name: `Review ${id}` }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${id}/result$`));
  await expect(page.getByRole("heading", { level: 1 })).toBeFocused();
  expect(await shown(page)).toEqual(live);

  // A reload reads it again, the same.
  await page.reload();
  await expect(page.getByRole("heading", { level: 1, name: "Won" })).toBeVisible();
  expect(await shown(page)).toEqual(live);
});

// @test-link [[rule_ui_shows_result_at_end]]
test("a renewal's result: each segment's column, its accounts, the period's objective", async ({
  page,
  cli,
}) => {
  test.setTimeout(120_000);
  const game = "ui-renewal-1";
  await page.goto("/scenarios/ui-renewal");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}$`));
  await page.getByRole("group", { name: "Speed" }).getByRole("button", { name: "x10,000" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}/result$`), { timeout: 90_000 });
  await expect(page.getByRole("heading", { level: 1 })).toHaveAccessibleName("Won");

  // The period's objective, worded with its period, met.
  const objectives = page.locator("[data-region=result-objectives] li");
  await expect(objectives.nth(1)).toContainText(
    "Keep at least 8 of your 10 customers in Bakeries from Tue 2027-01-05 to Wed 2027-01-06",
  );
  await expect(objectives.nth(1).locator(".chip")).toHaveText("● Met", { ignoreCase: true });

  // Every figure is the server's, a contract segment's in accounts.
  const result = json(await cli("result", "--game", game, "--json"));
  const firms = result.segments.find((s) => s.id === "firms")!;
  expect(firms.accounts?.find((a) => a.id === "oakwood")).toMatchObject({
    outcome: "lost",
    cause: "other",
  });
  await expect(page.locator("thead th")).toHaveText([
    "Bakeries, self-serve",
    "Accounting firms, contract, in accounts",
  ]);
  // Two columns fit the page: the table's wrapper is no tab stop.
  await expect(page.locator(".table-scroll")).not.toHaveAttribute("tabindex");
  const table = await columns(page);
  expect(table).toContainEqual(["Accounts lost", "–not applicable", String(firms.lost_accounts)]);
  expect(table).toContainEqual(["Accounts pending", "–not applicable", String(firms.pending)]);
  expect(table).toContainEqual(["At the end", expect.any(String), String(firms.customers_end)]);

  // The accounts, each with its outcome; the lost one with its cause.
  await expect(page.getByRole("heading", { level: 3 })).toHaveText("Accounts in Accounting firms");
  const accounts = page.locator("li.account-item");
  await expect(accounts).toHaveCount(firms.accounts!.length);
  const labels = await accounts.locator(".account-name").allTextContents();
  expect(labels).toEqual(firms.accounts!.map((a) => a.label));
  const oakwood = accounts.filter({ hasText: "Oakwood Partners" });
  await expect(oakwood).toContainText("Oakwood Partners · for other reasons");
  await expect(oakwood.locator(".chip")).toHaveText("◆ Lost", { ignoreCase: true });
  await expect(accounts.filter({ hasText: "Northwind Books" }).locator(".chip")).toHaveText(
    "– Pending",
    { ignoreCase: true },
  );
  await expect(accounts.filter({ hasText: "Brightbooks" }).locator(".chip")).toHaveText(
    "– In term",
    { ignoreCase: true },
  );
  await expectAccessible(page);
});

// @test-link [[rule_end_of_game_result]]
test("a game not ended has no result yet", async ({ page }) => {
  await page.goto("/scenarios/ui-quiet");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(/\/games\/ui-quiet-1$/);
  await page.goto("/games/ui-quiet-1/result");
  await expect(page.locator(".empty-state")).toHaveText(
    "This game has not ended yet, so it has no result.",
  );
  await expect(page.getByRole("link", { name: "Open the game" })).toHaveAttribute(
    "href",
    "/games/ui-quiet-1",
  );
  await expectAccessible(page);
});
