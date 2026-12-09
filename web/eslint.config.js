// ESLint with the Vue and TypeScript rules and no formatting rules (MS §11.2):
// Prettier owns the layout. Two rules keep the Content-Security-Policy of
// MS §6 true: no v-html anywhere, no static style attribute in a template.
import js from "@eslint/js";
import { defineConfigWithVueTs, vueTsConfigs } from "@vue/eslint-config-typescript";
import pluginVue from "eslint-plugin-vue";
import globals from "globals";

export default defineConfigWithVueTs(
  {
    // types.gen.ts is make generate's, never edited by hand.
    ignores: [
      "node_modules/",
      "dist/",
      "test-results/",
      "playwright-report/",
      "src/api/types.gen.ts",
    ],
  },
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
    // The UI holds no rule (MS §13): an amount stays the server's decimal
    // string, written by src/format.ts alone, never turned into a number.
    // src/tokens.ts reads the design tokens' CSS lengths and durations,
    // never a server value.
    files: ["src/**/*.ts", "src/**/*.vue"],
    ignores: ["src/format.ts", "src/tokens.ts"],
    rules: {
      "no-restricted-syntax": [
        "error",
        {
          selector: "CallExpression[callee.name=/^(parseFloat|parseInt|Number)$/]",
          message:
            "No number from a server string outside src/format.ts: amounts are not computed.",
        },
        {
          selector: "CallExpression[callee.object.name='Number'][callee.property.name=/^parse/]",
          message:
            "No number from a server string outside src/format.ts: amounts are not computed.",
        },
        {
          selector: "UnaryExpression[operator='+']",
          message:
            "No number from a server string outside src/format.ts: amounts are not computed.",
        },
      ],
    },
  },
  {
    files: ["vite.config.ts", "eslint.config.js", "scripts/**/*.mjs"],
    languageOptions: { globals: { ...globals.node } },
  },
);
