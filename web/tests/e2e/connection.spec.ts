// A cut stream and its reconnection (flows/connection; screens/game,
// Banners, Controls by Mode: Reconnecting), against a real archgm serve
// reached through a proxy the test can cut: the loss shown at once, the
// controls kept in place but disabled, the server shown unreachable with
// its countdown and Retry now, then the connection back, the game still
// played by this tab; and a failed part's Try again, waiting only while a
// connection is on its way (screens/game, A Failed Part's Try Again); the
// screen without a game, Game not found and the opening read's Error
// (screens/game, Without a Game). The fixtures fail any test whose page
// reports a Content-Security-Policy violation.
import { createServer, request, type Server as HttpServer } from "node:http";
import type { AddressInfo, Socket } from "node:net";
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

/**
 * A proxy in front of the server, on its own loopback port: the page's
 * Host and Origin are rewritten to the server's, so its guards pass. The
 * test cuts every open connection (the stream among them), answers new
 * requests with a server error, or drops them unanswered.
 */
class Proxy {
  private readonly http: HttpServer;
  private readonly sockets = new Set<Socket>();
  /** How new requests are answered: passed on, a 500, or no answer at all. */
  mode: "pass" | "error" | "drop" = "pass";

  constructor(private readonly target: URL) {
    this.http = createServer((req, res) => {
      if (this.mode === "drop") {
        req.socket.destroy();
        return;
      }
      if (this.mode === "error" && req.url?.startsWith("/v1/")) {
        res.writeHead(500, { "Content-Type": "text/plain" }).end("proxy error");
        return;
      }
      const headers = { ...req.headers, host: this.target.host };
      if (headers.origin !== undefined) headers.origin = this.target.origin;
      const upstream = request(
        {
          host: this.target.hostname,
          port: this.target.port,
          method: req.method,
          path: req.url,
          headers,
        },
        (answer) => {
          res.writeHead(answer.statusCode ?? 502, answer.headers);
          answer.pipe(res);
        },
      );
      upstream.on("error", () => res.destroy());
      req.pipe(upstream);
    });
    this.http.on("connection", (socket) => {
      this.sockets.add(socket);
      socket.on("close", () => this.sockets.delete(socket));
    });
  }

  async listen(): Promise<string> {
    await new Promise<void>((done) => this.http.listen(0, "127.0.0.1", done));
    return `http://127.0.0.1:${(this.http.address() as AddressInfo).port}`;
  }

  /** Cuts every open connection. */
  cut(): void {
    for (const socket of this.sockets) socket.destroy();
  }

  async close(): Promise<void> {
    this.cut();
    await new Promise<void>((done) => this.http.close(() => done()));
  }
}

const leaveGame = (page: Page) => page.getByRole("button", { name: "Leave game" });
const option = (page: Page, name: string) =>
  page.getByRole("group", { name: "Speed" }).getByRole("button", { name, exact: true });

test.describe("the connection", () => {
  // @test-link [[rule_ui_shows_connection_loss]]
  // @test-link [[specification_game_screen_modes]]
  // @test-link [[rule_tab_holds_its_game_by_lease]]
  test("is shown lost at once, retried, and back with the game still played", async ({
    page,
    server,
    cli,
  }) => {
    const proxy = new Proxy(new URL(server.baseURL));
    const base = await proxy.listen();
    try {
      await page.goto(`${base}/scenarios/ui-quiet`);
      await page.getByRole("button", { name: "Start the game" }).click();
      await expect(page).toHaveURL(/\/games\/ui-quiet-1$/);
      await expect(leaveGame(page)).toBeEnabled();

      // Cut: the stream drops, every attempt is answered with an error.
      proxy.mode = "error";
      proxy.cut();
      const banner = page.locator(".banner-warn");
      await expect(banner).toContainText("Reconnecting. The connection to the server dropped.");
      await expect(banner).toContainText(
        "The game keeps running on the server. If the connection is not back within 30 seconds, the server leaves the game.",
      );
      // The controls stay in place, disabled, saying why.
      await expect(leaveGame(page)).toHaveAttribute("aria-disabled", "true");

      await expect(leaveGame(page)).toHaveAccessibleDescription("Reconnecting…");
      await expect(option(page, "x100")).toHaveAttribute("aria-disabled", "true");
      await expect(option(page, "x100")).toHaveAccessibleDescription("Reconnecting…");
      await option(page, "x100").click({ force: true });
      await expect(option(page, "x1")).toHaveAttribute("aria-pressed", "true");
      // After --stale-after, the data shown is marked not current.
      await expect(banner).toContainText(/What you see is from \w{3} 2027-01-04 · [\d:]{8} UTC\./);
      await expect(page.locator(".stat").first()).toHaveAttribute("data-stale", "true");
      await expectAccessible(page);

      // No answer at all: Server unreachable, with its countdown.
      proxy.mode = "drop";
      const unreachable = page.locator(".banner-crit");
      await expect(unreachable).toContainText(
        `Server unreachable. Cannot reach the server at ${new URL(base).host}. Is the game server still running?`,
        { timeout: 15_000 },
      );
      await expect(unreachable).toContainText(/Next try in \d+ s\.|Trying again…/);
      await expect(leaveGame(page)).toHaveAttribute("aria-disabled", "true");

      // Back: Retry now reconnects, and the tab still plays the game.
      proxy.mode = "pass";
      await unreachable.getByRole("button", { name: "Retry now" }).click();
      await expect(page.locator(".banner")).toHaveCount(0);
      await expect(page.locator("[data-region=banners]")).toContainText("Connected again.");
      await expect(leaveGame(page)).toBeEnabled();
      await expect(leaveGame(page)).not.toHaveAttribute("aria-disabled", "true");
      await expect(page.locator(".stat").first()).not.toHaveAttribute("data-stale", "true");
      await option(page, "x100").click();
      await expect(option(page, "x100")).toHaveAttribute("aria-pressed", "true");
      const { games } = json(await cli("list", "--json")) as {
        games: { id: string; status: string; leased: boolean }[];
      };
      expect(games).toEqual([
        expect.objectContaining({ id: "ui-quiet-1", status: "running", leased: true }),
      ]);
    } finally {
      await proxy.close();
    }
  });

  // @test-link [[specification_game_screen_modes]]
  test("lets a failed part's Try again wait only for a connection on its way", async ({
    page,
    server,
    cli,
  }) => {
    const proxy = new Proxy(new URL(server.baseURL));
    const base = await proxy.listen();
    let failLedger = true;
    await page.route("**/v1/games/*/ledger*", (route) =>
      failLedger
        ? route.fulfill({
            status: 500,
            json: { api: 1, error: { code: "internal_error", message: "boom" } },
          })
        : route.continue(),
    );
    try {
      await page.goto(`${base}/scenarios/ui-quiet`);
      await page.getByRole("button", { name: "Start the game" }).click();
      await expect(leaveGame(page)).toBeEnabled();
      await page.getByRole("tab", { name: "Costs" }).click();
      const error = page.locator(".load-error", { hasText: "Could not load the ledger." });
      const retry = error.getByRole("button", { name: "Try again" });
      // Connected: enabled, with no hint.
      await expect(retry).not.toHaveAttribute("aria-disabled", "true");
      await expect(retry).toHaveAccessibleDescription("");
      await expect(error.locator(".field-hint")).toHaveCount(0);

      // Reconnecting: disabled, described by its hint.
      proxy.mode = "error";
      proxy.cut();
      await expect(retry).toHaveAttribute("aria-disabled", "true");
      await expect(retry).toHaveAccessibleDescription("Reconnecting…");
      await expect(error.locator(".field-hint")).toHaveText("Reconnecting…");
      await expectAccessible(page);

      // Back: the connection read the ledger again (failing still); enabled.
      proxy.mode = "pass";
      await expect(page.locator(".banner")).toHaveCount(0, { timeout: 20_000 });
      await expect(retry).not.toHaveAttribute("aria-disabled", "true");
      await expect(retry).toHaveAccessibleDescription("");

      // Game left: another client leaves it; no connection comes, so it reads.
      json(await cli("leave", "--game", "ui-quiet-1", "--json"));
      await expect(page.locator(".banner")).toContainText("Game left.");
      await expect(retry).not.toHaveAttribute("aria-disabled", "true");
      await expect(retry).toHaveAccessibleDescription("");
      failLedger = false;
      await retry.click();
      await expect(page.getByText("No money has moved yet.", { exact: false })).toBeVisible();
      await expectAccessible(page);
    } finally {
      await proxy.close();
    }
  });

  // @test-link [[specification_game_screen_modes]]
  test("reads the state again from a failed opening read's Try again", async ({ page }) => {
    let failState = true;
    await page.route(/\/v1\/games\/ui-quiet-1$/, (route) =>
      failState && route.request().method() === "GET"
        ? route.fulfill({
            status: 500,
            json: { api: 1, error: { code: "internal_error", message: "boom" } },
          })
        : route.continue(),
    );
    await page.goto("/scenarios/ui-quiet");
    await page.getByRole("button", { name: "Start the game" }).click();
    const error = page.locator("[data-region=map] .load-error");
    await expect(error).toContainText("Could not load the game.");
    // Without a game (ux D102): the bare frame, the message's h1, its title.
    await expectWithoutGame(page, "Could not load the game.");
    await expect(page).toHaveTitle("Could not load the game · arch_gm");
    await expectAccessible(page);
    const retry = error.getByRole("button", { name: "Try again" });
    await expect(retry).not.toHaveAttribute("aria-disabled", "true");
    await expect(retry).toHaveAccessibleDescription("");
    failState = false;
    await retry.click();
    await expect(page.locator("[data-region=map] .load-error")).toHaveCount(0);
    await expect(leaveGame(page)).toBeEnabled();
  });
});

/** The game screen without a game (screens/game, Without a Game; ux D102). */
async function expectWithoutGame(page: Page, heading: string): Promise<void> {
  await expect(page.locator(".layout-game-body")).toHaveAttribute("data-frame", "bare");
  for (const region of ["rail", "notices-strip", "banners", "alert-strip"]) {
    await expect(page.locator(`[data-region="${region}"]`)).toHaveCount(0);
  }
  await expect(page.locator(".skeleton")).toHaveCount(0);
  await expect(page.locator("h1")).toHaveText([heading]);
  await expect(page.locator("[data-region=map] h1")).toHaveAttribute("tabindex", "-1");
  await expect(page.locator("h2")).toHaveCount(0);
  await expect(page.locator("[data-region=topbar]").locator("a, button")).toHaveCount(1);
}

test.describe("without a game", () => {
  test("shows Game not found bare at an address naming no game", async ({ page }) => {
    await page.goto("/games/ui-quiet-9");
    await expectWithoutGame(page, "Game not found.");
    await expect(page.getByText("There is no game ui-quiet-9 on this server.")).toBeVisible();
    await expect(page).toHaveTitle("Game not found · arch_gm");
    // After a full page load nothing is focused.
    await expect(page.locator("h1")).not.toBeFocused();
    await expectAccessible(page);
    await page.getByRole("link", { name: "Back to games" }).click();
    await expect(page).toHaveURL(/\/$/);
  });

  test("gives way to Game not found when the game shown is deleted, closing its drawer", async ({
    page,
    cli,
    request,
  }) => {
    json(await cli("new", "ui-quiet", "--json"));
    await page.goto("/games/ui-quiet-1");
    await expect(page.locator("[data-region=rail]")).toBeVisible();
    await page.getByRole("button", { name: "Terms" }).click();
    await expect(page.locator("#drawer-glossary")).toBeVisible();
    expect((await request.delete("/v1/games/ui-quiet-1")).ok()).toBe(true);
    await expectWithoutGame(page, "Game not found.");
    await expect(page.locator("#drawer-glossary")).toHaveCount(0);
    await expect(page).toHaveTitle("Game not found · arch_gm");
    await expect(page.locator("h1")).toBeFocused();
    await expectAccessible(page);
  });
});
