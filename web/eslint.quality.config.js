// make quality's ESLint (docs/quality.md), apart from make lint's
// eslint.config.js so that make lint is unchanged: the Vue rules at
// flat/recommended, function complexity above 15 and the coding rules'
// size limits (CLAUDE.md), counted, never fixed. The size rules cover
// src/ only and count every line, blank or comment, as the Go shape
// checker (tools/quality/shape) does.
// Prettier owns the layout (MS §11.2): the layout rules flat/recommended
// carries are off, the list eslint-config-prettier turns off for Vue.
//
// The rule size/measure measures every code file for the size budget
// (v0.6 design §5.1): it reports each file's functions, each relative
// import that leaves web/ and each import from tests/ made by src/, a .vue
// script block's src included. tools/quality/sizes.mjs compares the figures
// with tools/quality/package-sizes.txt, and fails on a report of this rule
// that an ESLint comment suppressed.
import { dirname, resolve, sep } from "node:path";
import js from "@eslint/js";
import { defineConfigWithVueTs, vueTsConfigs } from "@vue/eslint-config-typescript";
import pluginVue from "eslint-plugin-vue";
import globals from "globals";

const WEB = import.meta.dirname;
const SRC = resolve(import.meta.dirname, "src") + sep;
const TESTS = resolve(import.meta.dirname, "tests");

// A function has a name when it is declared, or is what a variable, a
// property or a class member holds. One written inside a call has none.
function isNamed(node) {
  if (node.type === "FunctionDeclaration") return true;
  let parent = node.parent;
  while (["TSAsExpression", "TSSatisfiesExpression", "TSNonNullExpression"].includes(parent.type))
    parent = parent.parent;
  return [
    "VariableDeclarator",
    "Property",
    "MethodDefinition",
    "PropertyDefinition",
    "AssignmentExpression",
    "ExportDefaultDeclaration",
  ].includes(parent.type);
}

// The text an import's source starts with, when it is written in place.
function written(source) {
  if (source?.type === "Literal" && typeof source.value === "string") return source.value;
  if (source?.type === "TemplateLiteral") return source.quasis[0].value.cooked;
  if (source?.type === "BinaryExpression") return written(source.left);
  return undefined;
}

const measure = {
  create(context) {
    let functions = 0;
    const count = (node) => {
      if (isNamed(node)) functions++;
    };
    const imported = (node, source) => {
      const path = written(source);
      if (!path?.startsWith(".") && !path?.startsWith("/")) return;
      // A leading slash is Vite's root, web/.
      const to = path.startsWith("/")
        ? resolve(WEB, `.${path}`)
        : resolve(dirname(context.filename), path);
      if (to !== WEB && !to.startsWith(WEB + sep))
        context.report({ node, message: `imports from outside web: ${path}` });
      if (context.filename.startsWith(SRC) && (to === TESTS || to.startsWith(TESTS + sep)))
        context.report({ node, message: `imports from tests: ${path}` });
    };
    // A .vue file's <script src="..."> is an import too.
    const scriptBlocks = (program) => {
      const document = context.sourceCode.parserServices.getDocumentFragment?.();
      for (const block of document?.children ?? []) {
        if (block.name !== "script") continue;
        for (const { directive, key, value } of block.startTag.attributes)
          if (!directive && key.name === "src" && value)
            imported(program, { type: "Literal", value: value.value });
      }
    };
    const fromSource = (node) => imported(node, node.source);
    return {
      Program: scriptBlocks,
      FunctionDeclaration: count,
      FunctionExpression: count,
      ArrowFunctionExpression: count,
      // A computed value is how a component hides logic.
      "CallExpression[callee.name='computed']": () => functions++,
      ImportDeclaration: fromSource,
      ExportNamedDeclaration: fromSource,
      ExportAllDeclaration: fromSource,
      ImportExpression: fromSource,
      TSImportType: (node) => imported(node, node.source ?? node.argument?.literal),
      // import.meta.glob("...") or a list of patterns.
      "CallExpression[callee.object.type='MetaProperty']": (node) => {
        const [first] = node.arguments;
        for (const source of first?.type === "ArrayExpression" ? first.elements : [first])
          imported(node, source);
      },
      "Program:exit": () =>
        context.report({
          loc: { line: 1, column: 0 },
          // Every line of the file, the one after its last newline included.
          message: `functions ${functions}, lines ${context.sourceCode.lines.length}`,
        }),
    };
  },
};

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
      // An HTML comment's eslint-disable drops reports without a trace in
      // suppressedMessages, size/measure's among them: ignored here.
      "vue/comment-directive": "off",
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
    files: ["**/*.{js,mjs,cjs,ts,mts,cts,vue}"],
    ignores: ["tests/**"],
    plugins: { size: { rules: { measure } } },
    rules: { "size/measure": "warn" },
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
