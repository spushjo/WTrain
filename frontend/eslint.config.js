import stylistic from "@stylistic/eslint-plugin";
import { defineConfig, globalIgnores } from "eslint/config";
import vue from "eslint-plugin-vue";
import vueA11y from "eslint-plugin-vuejs-accessibility";
import tseslint from "typescript-eslint";

export default defineConfig([
  globalIgnores([
    "playwright-report/",
    "test-results/",
    "storybook-static/",
    "src/shared/api/generated/",
  ]),
  tseslint.configs.recommended,
  vue.configs["flat/recommended"],
  vueA11y.configs["flat/recommended"],
  {
    files: ["**/*.vue"],
    languageOptions: { parserOptions: { parser: tseslint.parser } },
    rules: {
      // Every user-visible string is a t() key in en-US.json (F-007); the stepper's minus sign is a glyph.
      "vue/no-bare-strings-in-template": ["error", { allowlist: ["−", "+"] }],
      // FormField labels a slotted control by for/id, which WCAG accepts as much as nesting.
      "vuejs-accessibility/label-has-for": [
        "error",
        { required: { some: ["nesting", "id"] } },
      ],
    },
  },
  {
    rules: {
      // A slice's public API is its index.ts: @/<layer>/<slice>, never a path or a .vue file inside it.
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["@/*/*/**", "@/**/*.vue"],
              message:
                "Import another slice through its index.ts, never a file inside it (ADR-0019).",
            },
          ],
        },
      ],
      "no-restricted-syntax": [
        "error",
        {
          selector: "MemberExpression[property.name=/^(only|skip)$/]",
          message:
            'Focused or skipped tests are forbidden (08-git-and-ci.md, "Hooks").',
        },
      ],
    },
  },
  stylistic.configs.customize({
    quotes: "double",
    semi: true,
    arrowParens: true,
    braceStyle: "1tbs",
    quoteProps: "as-needed",
  }),
  {
    // The layout the code was written in: binary operators end a line; ternaries and type unions start one.
    rules: {
      "@stylistic/quotes": [
        "error",
        "double",
        { avoidEscape: true, allowTemplateLiterals: "always" },
      ],
      "@stylistic/operator-linebreak": [
        "error",
        "after",
        { overrides: { "?": "before", ":": "before", "|": "before" } },
      ],
      "@stylistic/list-style": "off",
      "vue/html-indent": "error",
      "vue/max-attributes-per-line": "off",
      "vue/singleline-html-element-content-newline": "off",
      "vue/multiline-html-element-content-newline": "off",
      "vue/html-closing-bracket-newline": "off",
      "vue/html-self-closing": "off",
    },
  },
]);
