import fsd from "@feature-sliced/steiger-plugin";
import { defineConfig } from "steiger";

export default defineConfig([
  ...fsd.configs.recommended,
  {
    // Pages-first placement makes single-consumer slices legitimate, such as the app shell (ADR-0019).
    rules: { "fsd/insignificant-slice": "off" },
  },
]);
