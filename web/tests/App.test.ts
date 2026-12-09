import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "../src/App.vue";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("App", () => {
  it("mounts", async () => {
    // Home, at /, reads the server's listings.
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string) =>
        Response.json(path === "/v1/scenarios" ? { api: 1, scenarios: [] } : { api: 1, games: [] }),
      ),
    );
    const wrapper = mount(App);
    await flushPromises();
    expect(wrapper.find("main").exists()).toBe(true);
    wrapper.unmount();
  });
});
