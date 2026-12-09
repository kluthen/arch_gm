// The UI's build (MS §11.1, §11.2): into internal/webui/dist, which
// archgm embeds under the webui build tag, with no asset inlined as a data:
// address (the Content-Security-Policy of MS §6 forbids them). The
// development server binds the loopback only and proxies /v1/ to a running
// archgm serve, rewriting Host and Origin to that server's address.
import { fileURLToPath, URL } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import vue from "@vitejs/plugin-vue";
import { searchForWorkspaceRoot } from "vite";
import { defineConfig } from "vitest/config";

// The address of the archgm serve the development server proxies to.
const server = process.env.ARCHGM_SERVER ?? "127.0.0.1:8765";

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  build: {
    outDir: fileURLToPath(new URL("../internal/webui/dist", import.meta.url)),
    emptyOutDir: true,
    assetsInlineLimit: 0,
  },
  server: {
    host: "127.0.0.1",
    fs: {
      // The design tokens live in ui_ux/, beside web/.
      allow: [
        searchForWorkspaceRoot(process.cwd()),
        fileURLToPath(new URL("../ui_ux", import.meta.url)),
      ],
    },
    proxy: {
      "/v1/": {
        target: `http://${server}`,
        changeOrigin: true,
        configure: (proxy) => {
          proxy.on("proxyReq", (req) => {
            if (req.getHeader("origin") !== undefined) {
              req.setHeader("origin", `http://${server}`);
            }
          });
        },
      },
    },
  },
  preview: {
    host: "127.0.0.1",
  },
  test: {
    environment: "happy-dom",
    include: ["tests/**/*.test.ts"],
  },
});
