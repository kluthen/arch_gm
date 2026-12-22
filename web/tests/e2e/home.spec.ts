// Home, the briefing and the start (screens/home, screens/briefing,
// flows/home-to-game), against a real archgm serve: the games list and its
// actions, a briefing backed out of, a start and its refused joins, the
// delete dialog, and home's states (no games, no scenarios, unreachable).
// Each screen is scanned with axe, and the fixtures fail any test whose
// page reports a Content-Security-Policy violation.
// @test-link [[specification_ui_connection_reads]]
import type { APIRequestContext, Page } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

/** The JSON a successful archgm game … --json printed. */
function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

async function gameIds(request: APIRequestContext): Promise<string[]> {
  const { games } = (await (await request.get("/v1/games")).json()) as { games: { id: string }[] };
  return games.map((g) => g.id);
}

const row = (page: Page, id: string) => page.locator(`tr[data-game="${id}"]`);

const refreshFailed = "Could not refresh the games; the list may be out of date.";

test.describe("home", () => {
  test("opens on the scenarios when the server has no game", async ({ page }) => {
    await page.goto("/");
    await expect(page).toHaveTitle("arch_gm");
    await expect(page.getByRole("heading", { level: 1, name: "arch_gm" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Scenarios" })).toBeVisible();
    await expect(page.getByText("Pick a scenario and read its briefing.")).toBeVisible();
    await expect(page.getByRole("heading", { name: "Games" })).toHaveCount(0);
    await expect(page.locator("article.panel h3")).toHaveText([
      "Accounts and cash",
      "Low cash",
      "Ten customers, a backup gone wrong",
      "Ten customers, backed up",
      "A server that crashes",
      "A server in the office, a database in the colo",
      "A locked month",
      "Behind the gateway, with a NAS",
      "Two offices gone quiet",
      "Two offers",
      "A launch for the bakeries",
      "A quiet month",
      "Repairs in the office",
      "Two segments, one renewal",
      "A server in the office, a database in the colo",
      "Three segments",
      "Two short days",
      "A server in the office, a database in the cloud",
      "A server in the office, a database in the colo",
    ]);
    await expect(
      page.locator("article.panel", { hasText: "A quiet month" }).locator("p.ink-2"),
    ).toHaveText(/Mon 2027-01-04\s*→\s*to\s*Mon 2027-02-15/);
    await expectAccessible(page);

    // A term tip: the "Scenarios" heading's term, by keyboard focus.
    await page.getByRole("button", { name: "Scenarios" }).focus();
    await expect(page.locator(".tip")).toContainText("Scenario");
    await page.keyboard.press("Escape");
    await expect(page.locator(".tip")).toHaveCount(0);
  });

  test.describe("on an empty scenarios root", () => {
    test.use({ scenarios: "empty" });

    test("says no scenarios were found, and how an author adds one", async ({ page }) => {
      await page.goto("/");
      await expect(page.locator(".empty-state")).toHaveText(
        "No scenarios found. The server lists the scenarios in its scenarios folder that load.",
      );
      await expect(page.getByText("Authors: put a scenario")).toContainText("archgm validate");
      // Neither games nor scenarios: no first-game sentence.
      await expect(page.getByText("Pick a scenario")).toHaveCount(0);
      await expect(page.getByRole("heading", { name: "Games" })).toHaveCount(0);
      await expectAccessible(page);
    });
  });

  // @test-link [[user_story_learner_resumes_a_game]]
  // @test-link [[rule_watching_is_read_only]]
  test("lists the games with what each allows, and never Delete on one being played", async ({
    page,
    cli,
  }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("new", "ui-locked", "--json"));
    json(await cli("join", "--game", "ui-locked-1", "--json"));
    await page.goto("/");

    await expect(page.locator("tr[data-game]")).toHaveCount(2);
    // Being played first, then waiting.
    await expect(page.locator("tr[data-game]").first()).toHaveAttribute("data-game", "ui-locked-1");
    const played = row(page, "ui-locked-1");
    await expect(played.locator(".chip")).toHaveText("● Being played");
    await expect(played).toContainText("Being played from the command line or by an agent.");
    await expect(played.getByRole("link", { name: "Watch ui-locked-1" })).toHaveAttribute(
      "href",
      "/games/ui-locked-1",
    );
    await expect(played.getByRole("button", { name: /Delete/ })).toHaveCount(0);

    const waiting = row(page, "ui-quiet-1");
    await expect(waiting.locator(".chip")).toHaveText("○ Waiting for its player");
    await expect(waiting).toContainText("Mon 2027-01-04 00:00 UTC");
    await expect(waiting.getByRole("button", { name: "Resume ui-quiet-1" })).toBeVisible();
    await expect(waiting.getByRole("button", { name: "Delete ui-quiet-1" })).toBeVisible();
    await expectAccessible(page);

    // Watch opens the game read-only, with no lease.
    await played.getByRole("link", { name: "Watch ui-locked-1" }).click();
    await expect(page).toHaveURL(/\/games\/ui-locked-1$/);
    expect(await page.evaluate(() => sessionStorage.length)).toBe(0);
  });

  // @test-link [[user_story_learner_resumes_a_game]]
  // @test-link [[rule_tab_holds_its_game_by_lease]]
  // @test-link [[rule_ui_shows_refusals_in_words]]
  test("resumes a waiting game, and words a resume someone else beat", async ({ page, cli }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("new", "ui-locked", "--json"));
    await page.goto("/");
    await expect(page.locator("tr[data-game]")).toHaveCount(2);

    // Another client joins first: the refusal in words, and the row turns to Watch.
    json(await cli("join", "--game", "ui-locked-1", "--json"));
    const beaten = row(page, "ui-locked-1");
    await beaten.getByRole("button", { name: "Resume ui-locked-1" }).click();
    await expect(beaten.locator(".field-error")).toHaveText(
      "Someone else is already playing this game.",
    );
    await expect(beaten.getByRole("link", { name: "Watch ui-locked-1" })).toBeVisible();
    await expectAccessible(page);

    // Resume: joined with a lease, kept for the tab, the game screen at x1.
    await row(page, "ui-quiet-1").getByRole("button", { name: "Resume ui-quiet-1" }).click();
    await expect(page).toHaveURL(/\/games\/ui-quiet-1$/);
    expect(
      await page.evaluate(() => sessionStorage.getItem("archgm.lease.ui-quiet-1")),
    ).not.toBeNull();
    expect(json(await cli("list", "--json"))).toMatchObject({
      games: expect.arrayContaining([
        expect.objectContaining({ id: "ui-quiet-1", status: "running", leased: true }),
      ]),
    });

    // Back is an in-app move away from a game this tab plays: it sends leave
    // first (flows/leave-and-watch), so the game waits for its player again.
    await page.goBack();
    await expect(page).toHaveURL(/\/$/);
    await expect(row(page, "ui-quiet-1")).toContainText("Waiting for its player");
    expect(await page.evaluate(() => sessionStorage.getItem("archgm.lease.ui-quiet-1"))).toBeNull();

    // Home loaded while this tab still holds the lease (nothing is sent on
    // a page load): the game offers Return to the game, and no Delete.
    await row(page, "ui-quiet-1").getByRole("button", { name: "Resume ui-quiet-1" }).click();
    await expect(page).toHaveURL(/\/games\/ui-quiet-1$/);
    await page.goto("/");
    const mine = row(page, "ui-quiet-1");
    await expect(mine.getByRole("link", { name: "Return to the game ui-quiet-1" })).toBeVisible();
    await expect(mine).toContainText("Being played from this tab.");
    await expect(mine.getByRole("button", { name: /Delete/ })).toHaveCount(0);
  });

  // @test-link [[user_story_learner_resumes_a_game]]
  test("deletes a game after confirming, and only one nobody plays", async ({ page, cli }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("new", "ui-quiet", "--json"));
    await page.goto("/");
    await expect(page.locator("tr[data-game]")).toHaveCount(2);

    // Cancel, by Escape: focus back on the row's Delete, nothing deleted.
    const del = page.getByRole("button", { name: "Delete ui-quiet-1" });
    await del.click();
    const dialog = page.getByRole("dialog");
    await expect(dialog).toContainText("Delete game ui-quiet-1?");
    await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
    await expectAccessible(page);
    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await expect(del).toBeFocused();

    // A game that became played meanwhile is not deleted.
    await page.getByRole("button", { name: "Delete ui-quiet-2" }).click();
    json(await cli("join", "--game", "ui-quiet-2", "--json"));
    await dialog.getByRole("button", { name: "Delete", exact: true }).click();
    await expect(dialog.locator(".field-error")).toHaveText(
      "ui-quiet-2 is now being played. A game being played cannot be deleted.",
    );
    await expect(dialog.getByRole("button", { name: "Delete", exact: true })).toHaveAttribute(
      "aria-disabled",
      "true",
    );
    await dialog.getByRole("button", { name: "Cancel" }).click();

    // Confirmed: the row goes, and home says so.
    await page.getByRole("button", { name: "Delete ui-quiet-1" }).click();
    await dialog.getByRole("button", { name: "Delete", exact: true }).click();
    await expect(page.getByRole("status")).toHaveText("Game ui-quiet-1 deleted.");
    await expect(row(page, "ui-quiet-1")).toHaveCount(0);
    expect(json(await cli("list", "--json"))).toMatchObject({
      games: [expect.objectContaining({ id: "ui-quiet-2" })],
    });
  });

  test("keeps the deletion said under Games when the last game goes", async ({ page, cli }) => {
    json(await cli("new", "ui-quiet", "--json"));
    await page.goto("/");
    await page.getByRole("button", { name: "Delete ui-quiet-1" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true }).click();
    const games = page.getByRole("region", { name: "Games" });
    await expect(games.getByRole("status")).toHaveText("Game ui-quiet-1 deleted.");
    await expect(games.getByRole("table")).toHaveCount(0);
    await expect(page.getByText("Pick a scenario and read its briefing.")).toBeVisible();
    await expectAccessible(page);
  });

  test("shows the server unreachable, keeps the list, and says why Resume waits", async ({
    page,
    cli,
    server,
  }) => {
    json(await cli("new", "ui-quiet", "--json"));
    await page.goto("/");
    await expect(row(page, "ui-quiet-1")).toBeVisible();
    await server.stop();

    // The next 5-second refresh gets no answer.
    const banner = page.getByRole("region", { name: "Connection" });
    await expect(banner).toContainText("Server unreachable.", { timeout: 10_000 });
    await expect(banner).toContainText("Is the game server still running?");
    await expect(banner.getByRole("button", { name: "Retry now" })).toBeVisible();
    const resume = page.getByRole("button", { name: "Resume ui-quiet-1" });
    await expect(resume).toHaveAttribute("aria-disabled", "true");
    // aria-disabled, not disabled: activated, it says why.
    await resume.click({ force: true });
    await expect(row(page, "ui-quiet-1").locator(".field-error")).toHaveText(
      "The server cannot be reached right now.",
    );
    await expectAccessible(page);
  });

  // ux D93: the unreachable row error goes when the server answers again.
  test("clears the unreachable row error when the server answers again", async ({ page, cli }) => {
    json(await cli("new", "ui-quiet", "--json"));
    await page.goto("/");
    await expect(row(page, "ui-quiet-1")).toBeVisible();
    // No answer at all: the browser's request fails, as with the server gone.
    await page.route("**/v1/**", (route) => route.abort("connectionrefused"));

    const banner = page.getByRole("region", { name: "Connection" });
    await expect(banner).toContainText("Server unreachable.", { timeout: 10_000 });
    await page.getByRole("button", { name: "Resume ui-quiet-1" }).click({ force: true });
    const unreachableWords = "The server cannot be reached right now.";
    const error = row(page, "ui-quiet-1").locator(".field-error");
    const hidden = page.getByRole("status").locator(".visually-hidden");
    await expect(error).toHaveText(unreachableWords);
    await expect(hidden).toHaveText(unreachableWords);

    await page.unroute("**/v1/**");
    await banner.getByRole("button", { name: "Retry now" }).click();
    await expect(banner).toHaveCount(0);
    await expect(error).toHaveCount(0);
    await expect(hidden).toHaveText("");
    await expect(
      row(page, "ui-quiet-1").getByRole("button", { name: "Resume ui-quiet-1" }),
    ).not.toHaveAttribute("aria-disabled", "true");
  });

  // ux D92: with no game, a failed refresh shows the section for its sentence.
  test("shows Games for a failed refresh when there is no game", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByText("Pick a scenario and read its briefing.")).toBeVisible();
    await expect(page.getByRole("heading", { name: "Games" })).toHaveCount(0);

    await page.route("**/v1/games", (route) =>
      route.fulfill({
        status: 500,
        contentType: "application/json",
        body: JSON.stringify({ api: 1, code: "internal", message: "boom" }),
      }),
    );
    const games = page.getByRole("region", { name: "Games" });
    await expect(games.getByRole("status")).toHaveText(refreshFailed, { timeout: 10_000 });
    await expect(games.getByRole("heading", { name: "Games" })).toBeVisible();
    await expect(games.getByRole("table")).toHaveCount(0);
    await expect(games.locator(".load-error")).toHaveCount(0);
    await expectAccessible(page);

    // The next good refresh clears the sentence, and the section goes.
    await page.unroute("**/v1/games");
    await expect(page.getByRole("heading", { name: "Games" })).toHaveCount(0, { timeout: 10_000 });
  });

  // ux D93: the kept message and Refresh failed share the games message's line.
  test("says a kept message and a failed refresh on one line, each clearing on its own", async ({
    page,
    cli,
  }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("new", "ui-quiet", "--json"));
    await page.goto("/");
    await page.getByRole("button", { name: "Delete ui-quiet-1" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true }).click();
    const status = page.getByRole("region", { name: "Games" }).getByRole("status");
    await expect(status).toHaveText("Game ui-quiet-1 deleted.");

    await page.route("**/v1/games", (route) =>
      route.fulfill({
        status: 500,
        contentType: "application/json",
        body: JSON.stringify({ api: 1, code: "internal", message: "boom" }),
      }),
    );
    await expect(status).toHaveText(`Game ui-quiet-1 deleted. ${refreshFailed}`, {
      timeout: 10_000,
    });

    // The player's next action clears the kept message, not the sentence.
    await page.getByRole("button", { name: "Delete ui-quiet-2" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
    await expect(status).toHaveText(refreshFailed);

    // The next good refresh clears the sentence.
    await page.unroute("**/v1/games");
    await expect(status).toHaveText("", { timeout: 10_000 });
  });

  // ux D93: a row error's hidden words go with the row a refresh removes.
  test("drops a row error's words from the games message when its row goes", async ({
    page,
    cli,
    request,
  }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("new", "ui-quiet", "--json"));
    await page.route("**/v1/games/*/join", (route) =>
      route.fulfill({
        status: 503,
        contentType: "application/json",
        body: JSON.stringify({ api: 1, code: "shutting_down", message: "shutting down" }),
      }),
    );
    await page.goto("/");
    const words = "The server is shutting down. Start it again, then reload this page.";
    await page.getByRole("button", { name: "Resume ui-quiet-1" }).click();
    await expect(row(page, "ui-quiet-1").locator(".field-error")).toHaveText(words);
    const hidden = page.getByRole("status").locator(".visually-hidden");
    await expect(hidden).toHaveText(words);

    expect((await request.delete("/v1/games/ui-quiet-1")).ok()).toBe(true);
    await expect(row(page, "ui-quiet-1")).toHaveCount(0, { timeout: 10_000 });
    await expect(hidden).toHaveText("");
  });

  test("gives way to Wrong address on a refused origin", async ({ page }) => {
    // The server's answer to a page served from another address (a browser
    // cannot be made to send another Origin on the page's own requests).
    await page.route("**/v1/**", (route) =>
      route.fulfill({
        status: 403,
        contentType: "application/json",
        body: JSON.stringify({
          api: 1,
          code: "forbidden_origin",
          message: "the Origin is not the server's",
        }),
      }),
    );
    await page.goto("/");
    await expect(page.getByRole("heading", { name: "Wrong address" })).toBeVisible();
    await expect(page).toHaveTitle("Wrong address · arch_gm");
    await expectAccessible(page);
  });
});

test.describe("the briefing", () => {
  // @test-link [[rule_game_created_only_on_start]]
  test("shows a scenario's briefing, and backing out of it leaves no game", async ({
    page,
    request,
  }) => {
    await page.goto("/");
    await page.getByRole("link", { name: "Read the briefing: A quiet month" }).click();
    await expect(page).toHaveURL(/\/scenarios\/ui-quiet$/);
    await expect(page).toHaveTitle("A quiet month · Briefing · arch_gm");
    await expect(page.getByRole("heading", { level: 1, name: "A quiet month" })).toBeFocused();
    await expect(page.locator("ol.list-numbered li")).toHaveText([
      "Survive to the end without going bankrupt",
      "Keep at least 8 of your 10 customers on Mon 2027-02-15",
    ]);
    await expect(page.getByRole("button", { name: "Start the game" })).toBeVisible();
    await expectAccessible(page);

    await page.getByRole("link", { name: "Back" }).click();
    await expect(page).toHaveURL(/\/$/);
    expect(await gameIds(request)).toEqual([]);
  });

  test("opens directly, and says when its scenario is not there", async ({ page }) => {
    await page.goto("/scenarios/ui-short");
    await expect(page.getByRole("heading", { level: 1, name: "Two short days" })).toBeVisible();
    await page.goto("/scenarios/nowhere");
    await expect(page.locator(".empty-state")).toHaveText(
      "No scenario nowhere here. It may have been removed, or it no longer loads.",
    );
    await expect(page.getByRole("link", { name: "Back to games" })).toHaveAttribute("href", "/");
    await expectAccessible(page);
  });

  // @test-link [[rule_objective_on_or_during]]
  test("names several segments and words objectives with their instant or period", async ({
    page,
  }) => {
    await page.goto("/scenarios/ui-renewal");
    const customers = page.locator("section[aria-labelledby='briefing-customers']");
    await expect(customers.getByRole("heading", { level: 2 })).toHaveText("Customers");
    await expect(customers).toContainText("Each segment keeps its own local time.");
    await expect(customers.locator("li")).toHaveText([
      "Bakeries: self-serve, local time UTC+01:00",
      "Accounting firms: contract, local time UTC+10:00",
    ]);
    const objectives = [
      "Survive to the end without going bankrupt",
      "Keep at least 8 of your 10 customers in Bakeries from Tue 2027-01-05 to Wed 2027-01-06",
      "At most 1 account lost in Accounting firms throughout the game",
    ];
    await expect(page.locator("ol.list-numbered li")).toHaveText(objectives);
    await expectAccessible(page);

    // In game, the rail words them the same, the period's status as the frames give it.
    await page.getByRole("button", { name: "Start the game" }).click();
    await expect(page).toHaveURL(/\/games\/ui-renewal-1$/);
    const rail = page.locator("[data-region=rail-objectives] li");
    await expect(rail).toHaveCount(3);
    await expect(rail.nth(1)).toContainText(objectives[1]!);
    await expect(rail.nth(1).locator(".chip")).toHaveText("○ Pending", { ignoreCase: true });
  });

  // @test-link [[rule_objective_push_prospects_lost_at_most]]
  test("names a push by its segment, over the launch until it is announced, then its dates", async ({
    page,
  }) => {
    await page.goto("/scenarios/ui-push");
    const before =
      "Lose at most 10 of the Bakeries marketing push's prospects to poor service over the launch";
    await expect(page.locator("ol.list-numbered li").nth(1)).toHaveText(before);

    await page.getByRole("button", { name: "Start the game" }).click();
    await expect(page).toHaveURL(/\/games\/ui-push-1$/);
    const push = page.locator("[data-region=rail-objectives] li").nth(1);
    await expect(push).toContainText(before);
    // Run until two hours past the announcement (Tue 10:00 UTC, a day ahead
    // of the push), before the next 00:00 UTC read: the announcement's own
    // state read dates the objective.
    await page
      .getByRole("group", { name: "Speed" })
      .getByRole("button", { name: "Run until", exact: true })
      .click();
    const popover = page.getByRole("dialog", { name: "Run until" });
    await popover.getByRole("radio", { name: "A chosen instant" }).check();
    await popover.getByLabel("Date (UTC)").fill("2027-01-05");
    await popover.getByLabel("Time (UTC)").fill("12:00");
    await popover.getByRole("button", { name: "Run", exact: true }).click();
    await expect(page.locator(".speed-reason")).toHaveText(/^Run until reached /, {
      timeout: 30_000,
    });
    await expect(push).toContainText(
      "Lose at most 10 of the Bakeries marketing push's prospects to poor service " +
        "from Wed 2027-01-06 10:00 UTC to Wed 2027-01-06 12:00 UTC",
    );
    await expect(push).not.toContainText("over the launch");
  });

  // @test-link [[rule_tab_holds_its_game_by_lease]]
  test("starts a game: created, joined with a lease, at x1", async ({ page, cli }) => {
    await page.goto("/scenarios/ui-quiet");
    await page.getByRole("button", { name: "Start the game" }).click();
    await expect(page).toHaveURL(/\/games\/ui-quiet-1$/);
    expect(
      await page.evaluate(() => sessionStorage.getItem("archgm.lease.ui-quiet-1")),
    ).not.toBeNull();
    expect(json(await cli("list", "--json"))).toMatchObject({
      games: [expect.objectContaining({ id: "ui-quiet-1", status: "running", leased: true })],
    });
  });

  // @test-link [[rule_game_created_only_on_start]]
  // @test-link [[rule_ui_shows_refusals_in_words]]
  test("deletes the game it created when the join is refused", async ({ page, request }) => {
    await page.route("**/v1/games/*/join", (route) =>
      route.fulfill({
        status: 503,
        contentType: "application/json",
        body: JSON.stringify({ api: 1, code: "shutting_down", message: "shutting down" }),
      }),
    );
    await page.goto("/scenarios/ui-quiet");
    const start = page.getByRole("button", { name: "Start the game" });
    await start.click();
    await expect(page.getByRole("alert")).toHaveText(
      "The server is shutting down. Start it again, then reload this page.",
    );
    await expect(start).toBeFocused();
    await expect(page).toHaveURL(/\/scenarios\/ui-quiet$/);
    expect(await gameIds(request)).toEqual([]);
    await expectAccessible(page);
  });

  // @test-link [[rule_game_created_only_on_start]]
  test("leaves the game to the client that joined it first", async ({ page, cli, request }) => {
    await page.route("**/v1/games/*/join", async (route) => {
      const id = /\/v1\/games\/([^/]+)\/join$/.exec(new URL(route.request().url()).pathname)![1]!;
      json(await cli("join", "--game", id, "--json"));
      await route.continue();
    });
    await page.goto("/scenarios/ui-quiet");
    await page.getByRole("button", { name: "Start the game" }).click();
    await expect(page.getByRole("alert")).toHaveText(
      "Someone else joined the game ui-quiet-1 before you could, so it is theirs. You can watch it from your games.",
    );
    expect(await gameIds(request)).toEqual(["ui-quiet-1"]);
  });
});
