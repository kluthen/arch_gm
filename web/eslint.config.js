// ESLint with the Vue and TypeScript rules and no formatting rules (MS §11.2):
// Prettier owns the layout. Two rules keep the Content-Security-Policy of
// MS §6 true: no v-html anywhere, no static style attribute in a template.
import js from "@eslint/js";
import { defineConfigWithVueTs, vueTsConfigs } from "@vue/eslint-config-typescript";
import pluginVue from "eslint-plugin-vue";
import globals from "globals";

export default defineConfigWithVueTs(
  { ignores: ["node_modules/", "dist/", "test-results/", "playwright-report/"] },
  js.configs.recommended,
  pluginVue.configs["flat/essential"],
  vueTsConfigs.recommended,
  {
    languageOptions: { globals: { ...globals.browser } },
    rules: {
      "vue/no-v-html": "error",
      "vue/no-static-inline-styles": "error",
    },
  },
  {
    files: ["vite.config.ts", "eslint.config.js"],
    languageOptions: { globals: { ...globals.node } },
  },
);
