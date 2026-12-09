// The end of a game (flows/game-end; screens/result), against a real
// archgm serve: the short test scenario played at x10,000 to its end, the
// result replacing the game screen with the server's figures, the final
// game screen read-only behind its Ended banner, and the same result
// reviewed from the games list. Each screen is scanned with axe; the
// fixtures fail any test whose page reports a Content-Security-Policy
// violation.
// @test-link [[rule_ui_shows_result_at_end]]
// @test-link [[rule_end_of_game_result]]
// @test-link [[rule_customers_not_won_tracked]]
// @test-link [[user_story_learner_resumes_a_game]]
// @test-link [[specification_game_screen_modes]]
// @test-link [[ui_app_routes]]
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const id = "ui-short-1";

interface ServerResult {
  outcome: string;
  failures: string[];
  cash: string;
  segments: {
    customers_start: number;
    customers_end: number;
    won: number;
    lost_unhappy: number;
    lost_other: number;
    not_won: number;
  }[];
}

function json(r: CliResult): ServerResult {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as ServerResult;
}

/** The result page's customers table, row label to value. */
async function customers(page: Page): Promise<string[][]> {
  const rows = page
    .getByRole("table", { name: "Customers and MRR by segment" })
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
    ["Lost, unhappy with the service", String(segment!.lost_unhappy)],
    ["Lost for other reasons", String(segment!.lost_other)],
    ["Not won", segment!.not_won.toFixed(1)],
    ["MRR at the start", expect.stringMatching(/^\$[\d,]+\.\d{2}$/)],
    ["MRR at the end", expect.stringMatching(/^\$[\d,]+\.\d{2}$/)],
  ]);
  // A segment's column head stands over its figures, right-aligned with them.
  const edges = await page
    .getByRole("table", { name: "Customers and MRR by segment" })
    .evaluate((table) => {
      const right = (el: Element | null) => {
        const range = document.createRange();
        range.selectNodeContents(el!);
        return Math.round(range.getBoundingClientRect().right);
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
