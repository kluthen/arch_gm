// make quality's ESLint (docs/quality.md), apart from make lint's
// eslint.config.js so that make lint is unchanged: the Vue rules at
// flat/recommended, function complexity above 15 and the coding rules'
// size limits (CLAUDE.md), counted, never fixed. The size rules cover
// src/ only and count every line, blank or comment, as the Go shape
// checker (tools/quality/shape) does.
// Prettier owns the layout (MS §11.2): the layout rules flat/recommended
// carries are off, the list eslint-config-prettier turns off for Vue.
import js from "@eslint/js";
import { defineConfigWithVueTs, vueTsConfigs } from "@vue/eslint-config-typescript";
import pluginVue from "eslint-plugin-vue";
import globals from "globals";

export default defineConfigWithVueTs(
  {
    ignores: [
      "node_modules/",
      "dist/",
      "coverage/",
      "test-results/",
      "test-results-whole-game/",
      "playwright-report/",
      "src/api/types.gen.ts",
    ],
  },
  js.configs.recommended,
  pluginVue.configs["flat/recommended"],
  vueTsConfigs.recommended,
  {
    languageOptions: { globals: { ...globals.browser } },
    rules: {
      complexity: ["warn", 15],
      ...Object.fromEntries(
        [
          "first-attribute-linebreak",
          "html-closing-bracket-newline",
          "html-closing-bracket-spacing",
          "html-end-tags",
          "html-indent",
          "html-quotes",
          "html-self-closing",
          "max-attributes-per-line",
          "multiline-html-element-content-newline",
          "mustache-interpolation-spacing",
          "singleline-html-element-content-newline",
        ].map((rule) => [`vue/${rule}`, "off"]),
      ),
    },
  },
  {
    files: ["src/**/*.{ts,vue}"],
    rules: {
      "max-lines": ["warn", { max: 600, skipBlankLines: false, skipComments: false }],
      "max-lines-per-function": [
        "warn",
        { max: 200, skipBlankLines: false, skipComments: false, IIFEs: true },
      ],
      "max-depth": ["warn", 5],
    },
  },
  {
    files: ["vite.config.ts", "eslint.config.js", "eslint.quality.config.js", "scripts/**/*.mjs"],
    languageOptions: { globals: { ...globals.node } },
  },
);
