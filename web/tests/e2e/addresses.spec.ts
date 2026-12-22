// The addresses (v0.2 MS §6 "The guards and the UI's files", §12; spec
// D194): the UI opened at http://localhost:<port>/ works throughout, and
// opened at an address the server does not accept it loads and shows
// Wrong address. No mock: the refusal is the server's own.
import { expect, test } from "./fixtures";

test.describe("the UI at http://localhost:<port>/", () => {
  // @test-link [[rule_host_and_origin_checked]]
  // @test-link [[req_browser_ui]]
  test("creates and starts a game", async ({ page, server }) => {
    const port = new URL(server.baseURL).port;
    // The writes' Origin headers, as sent (allHeaders: a request's headers()
    // may omit Origin).
    const writes: Promise<string>[] = [];
    page.on("request", (r) => {
      if (r.method() !== "GET" && new URL(r.url()).pathname.startsWith("/v1/")) {
        writes.push(r.allHeaders().then((h) => h["origin"] ?? ""));
      }
    });
    await page.goto(`http://localhost:${port}/`);
    await expect(page.getByText("Pick a scenario and read its briefing.")).toBeVisible();
    await page.goto(`http://localhost:${port}/scenarios/ui-quiet`);
    await page.getByRole("button", { name: "Start the game" }).click();
    await expect(page).toHaveURL(`http://localhost:${port}/games/ui-quiet-1`);
    await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Wrong address" })).toHaveCount(0);
    // The creation and the join were writes from the localhost origin.
    expect(writes.length).toBeGreaterThanOrEqual(2);
    expect(new Set(await Promise.all(writes))).toEqual(new Set([`http://localhost:${port}`]));
  });
});

test.describe("the UI at an address the server does not accept", () => {
  test.use({ publicAddr: "archgm.example:8765" });

  // @test-link [[rule_host_and_origin_checked]]
  // @test-link [[req_browser_ui]]
  test("shows Wrong address with its document title", async ({ page, server }) => {
    expect(server.baseURL).toMatch(/^http:\/\/127\.0\.0\.1:\d+$/);
    const response = await page.goto(`${server.baseURL}/`);
    expect(response?.status()).toBe(200);
    await expect(page.getByRole("heading", { name: "Wrong address" })).toBeVisible();
    await expect(page).toHaveTitle("Wrong address · arch_gm");
    await expect(
      page.getByText(
        "The server refused this page's address. Open the game at the address the server printed when it started.",
      ),
    ).toBeVisible();
  });
});
