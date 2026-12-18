import fsd from "@feature-sliced/steiger-plugin";
import { defineConfig } from "steiger";

export default defineConfig([
  ...fsd.configs.recommended,
  {
    // Pages-first placement makes single-consumer slices legitimate, such as the app shell (ADR-0019).
    rules: { "fsd/insignificant-slice": "off" },
  },
  {
    // 06-architecture.md, "Frontend slices", names app/providers/ for the app's plugin setup.
    files: ["./src/app/providers/**"],
    rules: { "fsd/segments-by-purpose": "off" },
  },
  {
    // "analytics" is a mass noun, not the plural of a slice name (06, "Frontend slices", F-042).
    files: ["./src/entities/**"],
    rules: { "fsd/inconsistent-naming": "off" },
  },
]);
