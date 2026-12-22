// The game screen without a game (screens/game, Without a Game; ux D102):
// Game not found and the opening read's Error show the bare frame, no
// rail, notices strip, banners or alert strip, the top bar with the
// product mark only, the message's first line the page's only h1, and
// their document titles; Error's Try again goes back to Loading.
// @test-link [[req_ui_game_screen]]
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "../src/App.vue";

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

const refusal = (code: string, status: number) => json({ api: 1, code, message: code }, status);

// The hello of a golden stream: the stream accepted, the opening read made.
const hello = readFileSync(
  resolve(process.cwd(), "tests/golden/alert-lifecycle.ndjson"),
  "utf8",
).split("\n")[0]!;

/** A stream answer that sends hello and stays open. */
function openStream(): Response {
  const body = new ReadableStream<Uint8Array>({
    start(c) {
      c.enqueue(new TextEncoder().encode(`data: ${hello}\n\n`));
    },
  });
  return new Response(body, { status: 200, headers: { "Content-Type": "text/event-stream" } });
}

/** Checks the bare frame: the message in the map region, nothing else. */
// @test-link [[ui_game_screen_regions]]
function expectBare(wrapper: VueWrapper, heading: string): void {
  expect(wrapper.find(".layout-game-body").attributes("data-frame")).toBe("bare");
  for (const region of ["rail", "notices-strip", "banners", "alert-strip"]) {
    expect(wrapper.find(`[data-region="${region}"]`).exists(), region).toBe(false);
  }
  expect(wrapper.find(".skeleton").exists()).toBe(false);
  expect(wrapper.find("h2").exists()).toBe(false);
  const h1s = wrapper.findAll("h1");
  expect(h1s.map((h) => h.text())).toEqual([heading]);
  expect(h1s[0]!.attributes("tabindex")).toBe("-1");
  expect(wrapper.find('[data-region="map"] h1').exists()).toBe(true);
  // The top bar: the product mark only.
  const bar = wrapper.find('[data-region="topbar"]');
  expect(bar.findAll("a, button").map((e) => e.classes())).toEqual([
    expect.arrayContaining(["brand"]),
  ]);
}

describe("the game screen without a game", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
    document.title = "arch_gm";
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    window.history.replaceState(null, "", "/");
  });

  // @test-link [[ui_game_screen_regions]]
  it("shows Game not found bare, with its h1 and title, focusing nothing after a page load", async () => {
    window.history.replaceState(null, "", "/games/g9");
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => refusal("no_such_game", 404)),
    );
    const wrapper = mount(App, { attachTo: document.body });
    await flushPromises();
    expectBare(wrapper, "Game not found.");
    expect(wrapper.text()).toContain(
      "There is no game g9 on this server. It may have been deleted.",
    );
    expect(document.title).toBe("Game not found · arch_gm");
    expect(document.activeElement).toBe(document.body);
    wrapper.unmount();
  });

  // @test-link [[ui_game_screen_regions]]
  it("shows the opening read's Error bare; Try again goes back to Loading, then focuses the h1", async () => {
    window.history.replaceState(null, "", "/games/g9");
    let stateReads = 0;
    let release: (r: Response) => void = () => {};
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string) => {
        if (path.startsWith("/v1/games/g9/stream")) return openStream();
        if (path === "/v1/games/g9") {
          stateReads++;
          if (stateReads === 1) return refusal("internal_error", 500);
          return new Promise<Response>((r) => (release = r));
        }
        if (path === "/v1/games") return json({ api: 1, games: [] });
        return refusal("internal_error", 500);
      }),
    );
    const wrapper = mount(App, { attachTo: document.body });
    await flushPromises();
    expectBare(wrapper, "Could not load the game.");
    expect(wrapper.find('[data-region="map"] .load-error h1').exists()).toBe(true);
    expect(document.title).toBe("Could not load the game · arch_gm");
    expect(document.activeElement).toBe(document.body);

    await wrapper.find('[data-region="map"] .load-error button').trigger("click");
    await flushPromises();
    // Loading: the whole frame with its skeletons.
    expect(wrapper.find(".layout-game-body").attributes("data-frame")).toBeUndefined();
    expect(wrapper.find('[data-region="rail"]').exists()).toBe(true);
    expect(wrapper.find(".skeleton").exists()).toBe(true);
    expect(wrapper.find('[data-region="map"] .load-error').exists()).toBe(false);

    release(refusal("internal_error", 500));
    await flushPromises();
    expectBare(wrapper, "Could not load the game.");
    expect(document.activeElement).toBe(wrapper.find("h1").element);
    wrapper.unmount();
  });
});
