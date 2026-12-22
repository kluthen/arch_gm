// Acting on a box (flows/act-on-a-box; screens/box-details), against a
// real archgm serve: the Box tab's details, restart sent on one click with
// its progress, the resize confirmation showing both sizes' specs and
// prices before anything is sent (Cancel sends nothing), the resize sent
// and completed, a refused action shown in words and never resent, focus
// following a refusal's words when the listing drops and returns its
// control, a firing alert carried into the confirmation (an Acknowledge
// there that gets no answer saying it was not sent), and no actions while
// watching. Each screen is scanned with axe; the fixtures fail any test
// whose page reports a Content-Security-Policy violation.
// @test-link [[rule_ui_reads_player_view_only]]
import type { Page, Request } from "@playwright/test";
import { expect, expectAccessible, test, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<void> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

async function select(page: Page, label: string): Promise<void> {
  await page
    .locator('[data-region="map"]')
    .getByRole("button", { name: new RegExp(`^${label},`) })
    .click();
  await expect(tab(page).locator("h2")).toHaveText(label);
}

const tab = (page: Page) => page.locator('[data-box-tab="details"]');

/** The scan, once the dialog's and the rows' entering motion has ended. */
async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

/** Counts the actions the page sends. */
function countActions(page: Page): { count: () => number; bodies: unknown[] } {
  const bodies: unknown[] = [];
  page.on("request", (r: Request) => {
    if (r.method() === "POST" && new URL(r.url()).pathname.endsWith("/actions")) {
      bodies.push(r.postDataJSON());
    }
  });
  return { count: () => bodies.length, bodies };
}

test.describe("the Box tab", () => {
  // @test-link [[req_ui_game_screen]]
  test("shows the selected box's details, and none once deselected", async ({ page }) => {
    await start(page, "ui-quiet");
    await select(page, "App server");
    await expect(tab(page).locator(".kind-tag")).toHaveText("server");
    await expect(tab(page).locator('[data-part="size"] .panel-figure')).toHaveText("$15.00/mo");
    await expect(tab(page).locator("dl.facts")).toContainText("vm-1");
    await expect(tab(page).locator('[data-part="share"] p')).toHaveText(
      /^\$15\.00 of \$[\d,]+\.\d\d a month$/,
    );
    await expect(tab(page).getByRole("img", { name: /^CPU / })).toBeVisible();
    await expect(tab(page).getByText("No alert rules on this box.")).toBeVisible();
    await expect(tab(page).getByRole("figure")).toHaveCount(2);
    await scan(page);
    await tab(page).getByRole("button", { name: "Deselect App server" }).click();
    await expect(page.locator('[data-box-tab="none"]')).toContainText("No box selected.");
    const mapBox = page.locator('[data-region="map"] [data-box="app"] .map-box-hit');
    await expect(mapBox).toBeFocused();
    await expect(mapBox).toHaveAttribute("aria-pressed", "false");

    // A second click on the selected box deselects it too.
    await select(page, "App server");
    await mapBox.click();
    await expect(page.locator('[data-box-tab="none"]')).toBeVisible();
  });

  // @test-link [[req_ui_game_screen]]
  test("sends restart on one click and shows its progress", async ({ page }) => {
    await start(page, "ui-quiet");
    const sent = countActions(page);
    await select(page, "App server");
    const restart = tab(page).getByRole("button", { name: "Restart App server" });
    await expect(restart).toHaveAccessibleDescription("The box is down while it restarts.");
    await restart.click();
    const line = tab(page).locator('[data-part="progress"] p');
    await expect(line).toHaveText(/^Restarting · up at \d\d:\d\d:\d\d UTC$/);
    await expect(line).toBeFocused();
    await expect(tab(page).getByRole("progressbar")).toBeVisible();
    await expect(tab(page).locator('[data-part="actions-none"]')).toHaveText(
      "Actions return when the box is up.",
    );
    expect(sent.bodies).toEqual([{ kind: "restart", target: "app", params: {} }]);
    await scan(page);
  });

  // @test-link [[rule_resize_price_shown_first]]
  test("shows both sizes before a resize, sends nothing on Cancel, then resizes", async ({
    page,
  }) => {
    await start(page, "ui-quiet");
    const sent = countActions(page);
    await select(page, "App server");
    const select_ = tab(page).getByRole("combobox", { name: "New size" });
    await expect(select_.locator("option")).toContainText(["vm-2 · 2 vCPU · 4 GB · $30.00/mo"]);
    await select_.selectOption("vm-2");
    const review = tab(page).getByRole("button", { name: "Review resize…" });
    await review.click();

    const dialog = page.getByRole("dialog", { name: "Resize App server" });
    await expect(dialog).toBeVisible();
    await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
    const rows = dialog.locator("tbody tr");
    await expect(rows).toHaveText([
      /^Size\s*vm-1\s*vm-2$/,
      /^vCPU\s*1\s*2$/,
      /^Memory\s*2 GB\s*4 GB$/,
      /^Disk\s*40 GB\s*80 GB$/,
      /^Monthly price\s*\$15\.00\s*\$30\.00$/,
    ]);
    await expect(dialog).toContainText(
      "The box will be down while it restarts at its new size. It is billed at the new size from now.",
    );
    await scan(page);

    await dialog.getByRole("button", { name: "Cancel" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(review).toBeFocused();
    expect(sent.count()).toBe(0);

    // Escape closes it too, sending nothing.
    await review.click();
    await expect(dialog).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await expect(review).toBeFocused();
    await expect(tab(page).locator("h2")).toHaveText("App server");
    expect(sent.count()).toBe(0);

    await review.click();
    await dialog.getByRole("button", { name: "Resize", exact: true }).click();
    await expect(dialog).toHaveCount(0);
    const line = tab(page).locator('[data-part="progress"] p');
    await expect(line).toHaveText(/^Resizing to vm-2 · up at \d\d:\d\d:\d\d UTC$/);
    await expect(line).toBeFocused();
    expect(sent.bodies).toEqual([{ kind: "resize", target: "app", params: { size: "vm-2" } }]);

    // Completed: the progress leaves, the new size and price show, the actions return.
    await page
      .getByRole("group", { name: "Speed" })
      .getByRole("button", { name: "x100", exact: true })
      .click();
    await expect(tab(page).locator('[data-part="progress"]')).toHaveCount(0, { timeout: 15_000 });
    await expect(tab(page).locator('[data-part="size"] .panel-figure')).toHaveText("$30.00/mo");
    await expect(tab(page).locator("dl.facts")).toContainText("vm-2");
    await expect(tab(page).getByRole("button", { name: "Restart App server" })).toBeVisible();
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  test("shows a refused action in words and never resends it", async ({ page }) => {
    await start(page, "ui-quiet");
    const sent = countActions(page);
    await select(page, "App server");
    await page.route("**/v1/games/*/actions", (route) =>
      route.request().method() === "POST"
        ? route.fulfill({
            status: 409,
            contentType: "application/json",
            body: JSON.stringify({
              api: 1,
              code: "already_pending",
              message: "an action on app is already pending",
            }),
          })
        : route.continue(),
    );
    const restart = tab(page).getByRole("button", { name: "Restart App server" });
    await restart.click();
    const words =
      "Another action on App server was accepted in this same game second. Wait for it to show, then try again if you still need to.";
    await expect(tab(page).locator('[data-kind="restart"] .field-error')).toHaveText(words);
    await expect(restart).toBeFocused();
    await expect(restart).toHaveAccessibleDescription(new RegExp(words.replace(/\./g, "\\.")));
    await page.waitForTimeout(1500);
    expect(sent.count()).toBe(1);
    await scan(page);
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  // @test-link [[rule_ui_offers_exactly_the_listing]]
  test("moves focus to a refusal's words when its control leaves, and back when it returns", async ({
    page,
  }) => {
    await start(page, "ui-quiet");
    await select(page, "App server");
    // The server refuses the restart as no longer offered, and the re-read
    // listing drops it, until the route leaves.
    let refused = false;
    let headers: Record<string, string> = {};
    await page.route("**/v1/games/*/actions", async (route) => {
      const request = route.request();
      if (request.method() === "POST") {
        headers = await request.allHeaders();
        refused = true;
        return route.fulfill({
          status: 409,
          contentType: "application/json",
          body: JSON.stringify({
            api: 1,
            code: "action_unavailable",
            message: "restart is not offered on app",
          }),
        });
      }
      const response = await route.fetch();
      const body = (await response.json()) as { actions: { kind: string; target: string }[] };
      if (refused) {
        body.actions = body.actions.filter((a) => !(a.kind === "restart" && a.target === "app"));
      }
      return route.fulfill({ response, json: body });
    });

    const restart = tab(page).getByRole("button", { name: "Restart App server" });
    await restart.click();
    const words = tab(page).locator('[data-part="actions"] > .field-error[data-refusal="restart"]');
    await expect(words).toBeVisible();
    await expect(restart).toHaveCount(0);
    await expect(words).toHaveAttribute("tabindex", "-1");
    await expect(words).toBeFocused();
    await scan(page);

    // A later re-read offers it again (an action on the database changes
    // the listing): focus follows to the returned control, the words under it.
    await page.unroute("**/v1/games/*/actions");
    const accepted = await page.request.post(
      new URL("/v1/games/ui-quiet-1/actions", page.url()).href,
      {
        headers: Object.fromEntries(
          Object.entries(headers).filter(([k]) => !["content-length", "host"].includes(k)),
        ),
        data: { kind: "restart", target: "db", params: {} },
      },
    );
    expect(accepted.ok(), await accepted.text()).toBe(true);
    await expect(restart).toBeFocused();
    await expect(words).toHaveCount(0);
    await expect(tab(page).locator('[data-kind="restart"] .field-error')).toBeVisible();
  });

  test("carries a firing alert into the resize confirmation", async ({ page, cli }) => {
    await start(page, "ui-alert");
    await select(page, "App server");
    await tab(page).getByRole("button", { name: "Review resize…" }).click();
    const dialog = page.getByRole("dialog", { name: "Resize App server" });
    await expect(dialog).toBeVisible();
    json(await cli("alert", "set", "low", "cash<100.00", "--game", "ui-alert-1", "--json"));
    const row = dialog.locator(".dialog-alert-slot .alert-row");
    await expect(row).toHaveCount(1);
    await expect(row).toContainText("low");
    await expect(row).toContainText("cash<100.00");
    await expect(row).toContainText(/observed \$[\d,]+\.\d\d/);
    await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
    await scan(page);

    // An Acknowledge that gets no answer: once the rules are read again
    // (a rule set elsewhere), the alert still firing says it was not sent.
    const ackRoute = "**/v1/games/*/alerts/*/ack";
    await page.route(ackRoute, (route) => route.abort("internetdisconnected"));
    const ack = dialog.getByRole("button", { name: "Acknowledge low" });
    await ack.click();
    await expect(ack).not.toHaveAttribute("aria-busy", "true");
    await expect(row.locator(".field-error")).toHaveCount(0);
    json(await cli("alert", "set", "cpu-high", "app.cpu>99", "--game", "ui-alert-1", "--json"));
    await expect(dialog.locator('[data-rule="low"] .field-error')).toHaveText(
      "Not sent: the connection dropped. Try again.",
    );
    await page.unroute(ackRoute);

    await ack.click();
    await expect(dialog.locator('[data-rule="low"]')).toHaveCount(0);
    await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
    await expect(dialog).toBeVisible();
  });

  // @test-link [[rule_ui_offers_exactly_the_listing]]
  test("offers no actions while watching", async ({ page, cli }) => {
    json(await cli("new", "ui-quiet", "--json"));
    json(await cli("join", "--game", "ui-quiet-1", "--json"));
    await page.goto("/games/ui-quiet-1");
    await expect(page.locator('[data-region="banners"]')).toContainText("Watching.");
    await select(page, "App server");
    await expect(tab(page).locator('[data-part="actions"]')).toHaveCount(0);
    await expect(tab(page).getByRole("button", { name: "Restart App server" })).toHaveCount(0);
    await expect(tab(page).getByRole("figure")).toHaveCount(2);
  });
});
