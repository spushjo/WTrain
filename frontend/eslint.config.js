import prettier from "eslint-config-prettier";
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
      // Steiger resolves imports with TypeScript, which cannot see a .vue file, so it misses these.
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["@/**/*.vue"],
              message:
                "Import another slice through its index.ts, never a .vue file (ADR-0019).",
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
  prettier,
]);
