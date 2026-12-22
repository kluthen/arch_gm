// The shell (ui_app_routes): the routes, moves inside the app and the
// browser's Back and Forward, Page not found, the Wrong address page, and
// Projection mode's memory.
// @test-link [[rule_ui_legible_when_projected]]
import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import App from "../src/App.vue";
import Banner from "../src/components/Banner.vue";
import { applyDisplay, display, displayKey, setDisplay, storedDisplay } from "../src/display";
import { matchPath, navigate, pathOf, setLeaveGuard, shell, showWrongAddress } from "../src/router";

// @test-link [[ui_app_routes]]
describe("matchPath", () => {
  it.each([
    ["/", { name: "home" }],
    ["/scenarios/first-server", { name: "briefing", scenario: "first-server" }],
    ["/games/g1", { name: "game", game: "g1" }],
    ["/games/g1/result", { name: "result", game: "g1" }],
    ["/games/a%20b", { name: "game", game: "a b" }],
    ["/foo", { name: "not-found" }],
    ["/games", { name: "not-found" }],
    ["/games/", { name: "not-found" }],
    ["/games/g1/x", { name: "not-found" }],
    ["/games/g1/result/x", { name: "not-found" }],
    ["/scenarios/s/result", { name: "not-found" }],
    ["/games/%E0%A4%A", { name: "not-found" }],
  ])("%s", (path, route) => {
    expect(matchPath(path)).toEqual(route);
  });

  it("is the inverse of pathOf", () => {
    for (const path of ["/", "/scenarios/s1", "/games/a%20b", "/games/g1/result"]) {
      expect(pathOf(matchPath(path))).toBe(path);
    }
  });
});

describe("the app", () => {
  beforeEach(() => {
    window.history.replaceState(null, "", "/");
    // Home, at /, reads the server's listings.
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string) =>
        Response.json(path === "/v1/scenarios" ? { api: 1, scenarios: [] } : { api: 1, games: [] }),
      ),
    );
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("shows Page not found on a path no route matches, with its title", async () => {
    window.history.replaceState(null, "", "/foo");
    const wrapper = mount(App, { attachTo: document.body });
    await flushPromises();
    expect(wrapper.find("main.layout-page h1").text()).toBe("Page not found");
    expect(wrapper.find("p.ink-2").text()).toBe("There is no page at this address in arch_gm.");
    expect(document.title).toBe("Page not found · arch_gm");
    // A first load leaves focus where the browser puts it.
    expect(document.activeElement).not.toBe(wrapper.find("h1").element);
    const back = wrapper.find("a.btn.btn-primary");
    expect(back.text()).toBe("Back to games");
    expect(back.attributes("href")).toBe("/");
    wrapper.unmount();
  });

  // @test-link [[ui_app_routes]]
  it("moves without a page load, and follows Back and Forward", async () => {
    const wrapper = mount(App, { attachTo: document.body });
    await flushPromises();
    expect(shell.route).toEqual({ name: "home" });

    navigate("/games/g1");
    expect(window.location.pathname).toBe("/games/g1");
    expect(shell.route).toEqual({ name: "game", game: "g1" });

    navigate("/nowhere");
    await flushPromises();
    expect(wrapper.find("h1").text()).toBe("Page not found");

    // Back to the game, then Forward to Page not found (the browser moves
    // the address, then says so): its heading takes focus after a move.
    window.history.replaceState(null, "", "/games/g1");
    window.dispatchEvent(new PopStateEvent("popstate"));
    expect(shell.route).toEqual({ name: "game", game: "g1" });
    window.history.replaceState(null, "", "/nowhere");
    window.dispatchEvent(new PopStateEvent("popstate"));
    await flushPromises();
    expect(shell.route).toEqual({ name: "not-found" });
    expect(document.activeElement).toBe(wrapper.find("h1").element);

    // Back to games is a move inside the app.
    await wrapper.find("a").trigger("click", { button: 0 });
    expect(window.location.pathname).toBe("/");
    expect(shell.route).toEqual({ name: "home" });
    wrapper.unmount();
  });

  // @test-link [[ui_app_routes]]
  it("gives way to the Wrong address page on forbidden_origin", async () => {
    window.history.replaceState(null, "", "/foo");
    const wrapper = mount(App);
    showWrongAddress();
    await flushPromises();
    expect(wrapper.find("h1").text()).toBe("Wrong address");
    expect(document.title).toBe("Wrong address · arch_gm");
    expect(wrapper.find("p").text()).toBe(
      "The server refused this page's address. Open the game at the address the server printed when it started.",
    );
    expect(wrapper.find("a").exists()).toBe(false);
    wrapper.unmount();
  });
});

describe("the leave guard", () => {
  afterEach(() => window.history.replaceState(null, "", "/"));

  it("runs once before a move, which waits for it", async () => {
    window.history.replaceState(null, "", "/games/g1");
    let done: () => void = () => {};
    const guard = vi.fn(() => new Promise<void>((r) => (done = r)));
    setLeaveGuard(guard);
    navigate("/");
    expect(guard).toHaveBeenCalledTimes(1);
    expect(window.location.pathname).toBe("/games/g1");
    done();
    await flushPromises();
    expect(window.location.pathname).toBe("/");
    navigate("/scenarios/s");
    expect(guard).toHaveBeenCalledTimes(1);
    expect(window.location.pathname).toBe("/scenarios/s");
  });

  it("does not run once removed", () => {
    const guard = vi.fn(async () => {});
    setLeaveGuard(guard)();
    navigate("/");
    expect(guard).not.toHaveBeenCalled();
  });
});

describe("Projection mode", () => {
  afterEach(() => {
    window.localStorage.clear();
    applyDisplay("default");
  });

  it("is off when nothing is stored", () => {
    expect(storedDisplay()).toBe("default");
  });

  it("is remembered per browser and set on <html>", () => {
    expect(setDisplay("projection")).toBe(true);
    expect(window.localStorage.getItem(displayKey)).toBe("projection");
    expect(document.documentElement.dataset.display).toBe("projection");
    expect(display.value).toBe("projection");
    expect(storedDisplay()).toBe("projection");

    setDisplay("default");
    expect(window.localStorage.getItem(displayKey)).toBe("default");
    expect(document.documentElement.dataset.display).toBeUndefined();
    expect(storedDisplay()).toBe("default");
  });

  it("reads anything else stored as the default", () => {
    window.localStorage.setItem(displayKey, "bright");
    expect(storedDisplay()).toBe("default");
  });
});

describe("Banner", () => {
  it("shows its glyph, lead, text, actions and a refusal", () => {
    const wrapper = mount(Banner, {
      props: {
        tone: "info",
        glyph: "○",
        lead: "Watching.",
        refusal: { text: "The server refused this: x", codeText: "(code: y)" },
      },
      slots: { default: "You cannot change anything.", actions: "<button>Back</button>" },
    });
    expect(wrapper.classes()).toEqual(["banner", "banner-info"]);
    expect(wrapper.find("[aria-hidden]").text()).toBe("○");
    expect(wrapper.find(".banner-lead").text()).toBe("Watching.");
    expect(wrapper.text()).toContain("You cannot change anything.");
    expect(wrapper.find(".banner-actions button").text()).toBe("Back");
    expect(wrapper.find(".field-error").text()).toBe("The server refused this: x (code: y)");
    expect(wrapper.find(".field-error .data").text()).toBe("(code: y)");
  });

  it("has no actions part and no refusal line when it has none", () => {
    const wrapper = mount(Banner, { props: { tone: "warn", lead: "Reconnecting." } });
    expect(wrapper.find(".banner-actions").exists()).toBe(false);
    expect(wrapper.find(".field-error").exists()).toBe(false);
  });
});
