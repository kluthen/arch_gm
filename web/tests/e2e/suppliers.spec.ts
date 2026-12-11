// The Suppliers drawer (screens/suppliers; flows/repair-hardware, Repair
// Tickets), against a real archgm serve on ui-suppliers: the drawer opened
// from the top bar, one card per supplier in the server's words; a repair
// ticket opened on the landlord's line from its card's form, with the
// expected-by instant of the listing it read as it opened and the
// listing's cost, seen open, then closed by the
// supplier's clock, each instant of its thread the server's; a ticket
// notice's Open in Suppliers moving the open drawer to it. Worded as a
// repair ticket to a supplier, never as a customer's support ticket. Each
// screen is scanned with axe; the fixtures fail any test whose page
// reports a Content-Security-Policy violation.
// @test-link [[req_supplier_interface]]
// @test-link [[rule_open_ticket_action]]
// @test-link [[rule_repair_ticket_statuses]]
// @test-link [[rule_supplier_kinds]]
// @test-link [[req_ui_sites_and_hardware]]
// @test-link [[specification_ui_v04_store_slices]]
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test, type Cli, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const game = "ui-suppliers-1";

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

interface Ticket {
  id: string;
  supplier: string;
  part: string;
  opened: string;
  status: string;
  expected_by: string;
  closed: string | null;
}

/** The game's repair tickets, as the server gives them. */
async function tickets(cli: Cli): Promise<Ticket[]> {
  const state = json(await cli("state", "--game", game, "--json")) as { tickets?: Ticket[] };
  return state.tickets ?? [];
}

/** The game's repair ticket that matches, failing the test when there is none. */
async function ticket(cli: Cli, match: (t: Ticket) => boolean): Promise<Ticket> {
  const found = (await tickets(cli)).find(match);
  expect(found).toBeDefined();
  return found as Ticket;
}

/** The listing's open_ticket entry on a part, as the server gives it. */
async function ticketEntry(cli: Cli, part: string) {
  const listing = json(await cli("actions", "--game", game, "--json")) as {
    actions: { kind: string; target: string; expected_by?: string; cost?: string }[];
  };
  return listing.actions.find((a) => a.kind === "open_ticket" && a.target === part);
}

type Listing = { actions: { kind: string; target: string; expected_by?: string }[] };

/**
 * The page's reads of the listing from now on, as they answer, and a
 * part's open_ticket expected-by instants in them: that instant moves with
 * the game's clock, so the form shows the instant of the read it made as
 * it opened (or of a later one), never of one the page made before.
 */
function readsFromNow(page: Page): (part: string) => Promise<string[]> {
  const answers: Promise<Listing>[] = [];
  page.on("response", (r) => {
    const path = new URL(r.url()).pathname;
    if (r.request().method() === "GET" && path === `/v1/games/${game}/actions` && r.ok()) {
      answers.push(r.json() as Promise<Listing>);
    }
  });
  return async (part) =>
    (await Promise.all(answers)).flatMap((l) =>
      l.actions
        .filter((a) => a.kind === "open_ticket" && a.target === part)
        .flatMap((a) => (a.expected_by === undefined ? [] : [a.expected_by])),
    );
}

/** Starts a game of ui-suppliers from its briefing: created and joined with a lease. */
async function start(page: Page): Promise<void> {
  await page.goto("/scenarios/ui-suppliers");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const drawer = (page: Page) => page.locator("#drawer-suppliers");
const card = (page: Page, id: string) => drawer(page).locator(`[data-supplier="${id}"]`);

/** The scan, once every motion has ended. */
async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

test.describe("the Suppliers drawer", () => {
  test("opens a repair ticket on the landlord's line, and follows it open, then closed", async ({
    page,
    cli,
  }) => {
    await start(page);
    await page.getByRole("button", { name: "Suppliers", exact: true }).click();
    await expect(drawer(page)).toBeVisible();
    await expect(drawer(page).locator("h2")).toBeFocused();

    // One card per supplier, in the view's order, in the server's words.
    await expect(drawer(page).locator(".supplier-card h3")).toHaveText([
      "Hartley Properties",
      "Pro internet line",
      "Next-business-day hardware support",
    ]);
    const landlord = card(page, "landlord:colo");
    await expect(landlord.locator('[data-part="supplier-kind"]')).toHaveText("LANDLORD");
    await expect(landlord.locator('[data-part="covers"]')).toHaveText(
      "Repairs the network at The colo",
    );
    await expect(landlord.locator('[data-part="clock"]')).toHaveText("within 1 hour");
    await expect(landlord.locator('[data-part="business-hours"]')).toHaveCount(0);
    await expect(card(page, "isp:isp-pro").locator('[data-part="business-hours"]')).toHaveText(
      "09:00–18:00, Mon–Fri (UTC+01:00)",
    );
    await expect(landlord.locator('[data-part="no-ticket"]')).toBeVisible();
    await scan(page);

    // The form: the landlord's line chosen, the instant of the listing read
    // as it opened, and the listing's cost.
    const formReads = readsFromNow(page);
    await landlord.getByRole("button", { name: "New repair ticket to Hartley Properties" }).click();
    const form = landlord.locator("form.ticket-form");
    const part = form.getByLabel("Part");
    await expect(part).toBeFocused();
    await expect(part.locator("option")).toHaveText(["Internet line line2 · The colo"]);
    const entry = await ticketEntry(cli, "line2");
    expect(entry?.expected_by).toBeDefined();
    const shown = form.locator('[data-part="ticket-expected"] time');
    await expect(shown).toHaveAttribute("datetime", /.+/);
    const read = await formReads("line2");
    expect(read.length).toBeGreaterThan(0);
    expect(read).toContain(await shown.getAttribute("datetime"));
    await expect(form.locator('[data-part="ticket-cost"]')).toHaveText("$0.00 · included");
    await form.getByLabel("What is wrong").selectOption("down");
    await scan(page);

    await form.getByRole("button", { name: "Send repair ticket to Hartley Properties" }).click();
    await expect(form).toHaveCount(0);
    await expect(drawer(page).locator('[data-part="suppliers-status"]')).toHaveText(
      "Repair ticket sent to Hartley Properties for Internet line line2.",
    );

    // Open: the server's ticket, once the re-read view shows it, its
    // instants in the thread.
    const row = landlord.locator('[data-part="open-tickets"] > li');
    await expect(row).toHaveCount(1);
    const opened = await ticket(cli, (t) => t.part === "line2");
    expect(opened.status).toBe("open");
    await expect(row).toHaveAttribute("data-ticket", opened.id);
    await expect(row.locator('[data-part="ticket-status"]')).toHaveText("○ OPEN");
    await expect(row.locator(".repair-ticket-title")).toBeFocused();
    await expect(row.locator(".repair-ticket-title")).toHaveText("Internet line line2 · The colo");
    await expect(row.locator('[data-event="opened"] time')).toHaveAttribute(
      "datetime",
      opened.opened,
    );
    await expect(row.locator('[data-event="opened"]')).toContainText("· Opened · reported down");
    await expect(row.locator('[data-event="expected"] time')).toHaveAttribute(
      "datetime",
      opened.expected_by,
    );
    await expect(row.locator('[data-part="ticket-due"]')).toContainText("expected by");
    await expect(
      landlord.getByRole("button", { name: "New repair ticket to Hartley Properties" }),
    ).toHaveCount(0);
    await scan(page);

    // Closed by the landlord's clock: the line was working, nothing to fix.
    json(await cli("speed", "1000", "--game", game, "--json"));
    const done = landlord.locator('[data-part="closed-tickets"] > li');
    await expect(done.locator('[data-part="ticket-status"]')).toHaveText("● NO FAULT FOUND", {
      timeout: 30_000,
    });
    json(await cli("speed", "1", "--game", game, "--json"));
    const closed = await ticket(cli, (t) => t.id === opened.id);
    expect(closed.status).toBe("no_fault_found");
    expect(closed.closed).not.toBeNull();
    await expect(done).toHaveAttribute("data-ticket", opened.id);
    await expect(row).toHaveCount(0);
    await expect(done.locator('[data-event="closed"] time')).toHaveAttribute(
      "datetime",
      closed.closed ?? "",
    );
    await expect(done.locator('[data-event="closed"]')).toContainText("· Closed: no fault found");
    await expect(done.locator('[data-part="ticket-due"]')).toHaveCount(0);

    // The closing notice's Open in Suppliers moves the open drawer to the ticket.
    await drawer(page).locator("h2").focus();
    await page
      .getByRole("button", { name: /^Open in Suppliers: repair ticket on / })
      .first()
      .click();
    await expect(drawer(page)).toBeVisible();
    await expect(done.locator(".repair-ticket-title")).toBeFocused();
    await scan(page);

    // A repair ticket to a supplier, never a customer's support ticket.
    await expect(drawer(page)).not.toContainText(/support ticket/i);
  });
});
