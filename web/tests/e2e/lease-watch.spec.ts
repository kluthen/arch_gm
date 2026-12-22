// Leaving, the lease and watching (flows/leave-and-watch; screens/game,
// Banners, Controls by Mode), against a real archgm serve: Leave game, a
// move away from a game this tab plays, a reload that keeps playing, a
// closed tab whose lease expires 30 seconds later (the live log says
// lease_expired once), and a game joined from the command line, watched
// read-only, then joined once its player leaves. Each screen is scanned
// with axe; the fixtures fail any test whose page reports a
// Content-Security-Policy violation.
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import type { Page, Request } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

/** The game's status and lease flag, from the command line's listing. */
async function listed(cli: (...a: string[]) => Promise<CliResult>, id: string) {
  const { games } = json(await cli("list", "--json")) as {
    games: { id: string; status: string; leased: boolean }[];
  };
  return games.find((g) => g.id === id);
}

const lease = (page: Page, id: string) =>
  page.evaluate((key) => sessionStorage.getItem(key), `archgm.lease.${id}`);

/** Counts the leaves the page sends. */
function countLeaves(page: Page): () => number {
  let sent = 0;
  page.on("request", (r: Request) => {
    if (r.method() === "POST" && new URL(r.url()).pathname.endsWith("/leave")) sent++;
  });
  return () => sent;
}

const controls = (page: Page) => ({
  speed: page.getByRole("group", { name: "Speed" }),
  leave: page.getByRole("button", { name: "Leave game" }),
});

test.describe("leaving", () => {
  // @test-link [[rule_leave_is_the_only_stop]]
  test("Leave game stops the clock and returns to the games list", async ({ page, cli }) => {
    await start(page, "ui-quiet");
    const leaves = countLeaves(page);
    await controls(page).leave.click();
    await expect(page).toHaveURL(/\/$/);
    await expect(page.getByRole("heading", { name: "Games" })).toBeVisible();
    expect(leaves()).toBe(1);
    expect(await lease(page, "ui-quiet-1")).toBeNull();
    expect(await listed(cli, "ui-quiet-1")).toMatchObject({ status: "stopped", leased: false });
  });

  test("a move away from the game it plays sends leave first", async ({ page, cli }) => {
    await start(page, "ui-quiet");
    const leaves = countLeaves(page);
    await expect(
      page.getByRole("link", { name: "arch_gm, games list. Leaves the game." }),
    ).toBeVisible();
    await page.goBack();
    await expect(page).toHaveURL(/\/scenarios\/ui-quiet$/);
    expect(leaves()).toBe(1);
    expect(await listed(cli, "ui-quiet-1")).toMatchObject({ status: "stopped" });
  });

  // @test-link [[rule_closing_the_browser_leaves_the_game]]
  // @test-link [[rule_tab_holds_its_game_by_lease]]
  test("a closed tab leaves the game 30 seconds later; a reload keeps playing", async ({
    page,
    cli,
    server,
  }) => {
    test.setTimeout(120_000);
    await start(page, "ui-quiet");
    const leaves = countLeaves(page);
    await page.reload();
    await expect(controls(page).leave).toBeVisible();
    await expect(page.locator(".banner")).toHaveCount(0);
    expect(await listed(cli, "ui-quiet-1")).toMatchObject({ status: "running", leased: true });

    await page.close();
    expect(leaves()).toBe(0);
    // The game runs on while the lease waits, then the server leaves it.
    expect(await listed(cli, "ui-quiet-1")).toMatchObject({ status: "running" });
    await expect
      .poll(async () => (await listed(cli, "ui-quiet-1"))?.status, {
        timeout: 60_000,
        intervals: [1000],
      })
      .toBe("stopped");
    const log = await readFile(join(server.dataDir, "games", "ui-quiet-1.live.ndjson"), "utf8");
    const lines = log
      .split("\n")
      .filter((l) => l !== "")
      .map((l) => JSON.parse(l) as { event: string; reason: string });
    expect(lines.filter((l) => l.reason === "lease_expired")).toEqual([
      expect.objectContaining({ event: "leave", reason: "lease_expired" }),
    ]);
  });
});

test.describe("watching", () => {
  // @test-link [[rule_watching_is_read_only]]
  // @test-link [[specification_game_screen_modes]]
  // @test-link [[user_story_teacher_projects_a_game]]
  test("a game joined from the command line opens read-only, then can be joined", async ({
    page,
    cli,
  }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("join", "--game", "ui-quiet-1", "--json"));
    await page.goto("/games/ui-quiet-1");
    const banner = page.locator(".banner");
    await expect(banner).toContainText("This game is being played elsewhere");
    await expect(page.getByRole("button", { name: "Watching" })).toBeVisible();
    // Read-only: every control that changes the game is absent, not disabled.
    await expect(controls(page).speed).toHaveCount(0);
    await expect(controls(page).leave).toHaveCount(0);
    await expect(page.locator(".speed-readout")).toBeVisible();
    await expect(page.getByRole("button", { name: "Terms", exact: true })).toBeVisible();
    await expect(page.getByRole("tab", { name: "Customers" })).toBeVisible();
    await expect(page.getByRole("link", { name: "arch_gm, games list" })).toBeVisible();
    await expectAccessible(page);

    // Its player leaves: Waiting for its player, with Join game.
    const leaves = countLeaves(page);
    json(await cli("leave", "--game", "ui-quiet-1", "--json"));
    await expect(banner).toContainText(
      "Its player left. The clock is stopped; you can join the game and play it from here.",
    );
    await expectAccessible(page);
    await page.getByRole("button", { name: "Join game" }).click();
    await expect(controls(page).leave).toBeVisible();
    await expect(controls(page).speed).toBeVisible();
    await expect(page.locator(".banner")).toHaveCount(0);
    // Focus moves to the speed's pressed option, x1 (ux D211).
    const x1 = controls(page).speed.getByRole("button", { name: "x1", exact: true });
    await expect(x1).toHaveAttribute("aria-pressed", "true");
    await expect(x1).toBeFocused();
    await expect(page.locator(".speed-reason")).toHaveText("Game resumed at x1.");
    expect(await lease(page, "ui-quiet-1")).not.toBeNull();
    expect(await listed(cli, "ui-quiet-1")).toMatchObject({ status: "running", leased: true });
    expect(leaves()).toBe(0);
  });

  // @test-link [[rule_watching_is_read_only]]
  test("a join someone else beat is said in the banner, and the tab watches", async ({
    page,
    cli,
  }) => {
    json(await cli("new", "ui-quiet", "--json"));
    await page.goto("/games/ui-quiet-1");
    await expect(page.locator(".banner")).toContainText(
      "Nobody is playing this game: its clock is stopped.",
    );
    // A join with no answer: its words in the banner, focus kept on the button (ux D211).
    const joinGame = page.getByRole("button", { name: "Join game" });
    await page.route("**/v1/games/*/join", (route) => route.abort());
    await joinGame.focus();
    await page.keyboard.press("Enter");
    await expect(page.locator(".banner .field-error")).toHaveText(
      "The server cannot be reached right now.",
    );
    await expect(joinGame).toBeFocused();
    await page.unroute("**/v1/games/*/join");

    await page.route("**/v1/games/*/join", async (route) => {
      json(await cli("join", "--game", "ui-quiet-1", "--json"));
      await route.continue();
    });
    await joinGame.click();
    await expect(page.locator(".banner .field-error")).toHaveText(
      "Someone else joined this game first. You are watching it.",
    );
    await expect(page.locator(".banner")).toContainText("This game is being played elsewhere");
    // Watching: focus to the new banner's first action (ux D211 keeps the mode change rule).
    await expect(page.getByRole("link", { name: "Back to games" })).toBeFocused();
    await expect(controls(page).leave).toHaveCount(0);
    expect(await lease(page, "ui-quiet-1")).toBeNull();
    // A watching tab sends nothing when it goes.
    const leaves = countLeaves(page);
    await page.getByRole("link", { name: "Back to games" }).click();
    await expect(page).toHaveURL(/\/$/);
    expect(leaves()).toBe(0);
  });
});
