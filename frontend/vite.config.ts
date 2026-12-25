import { readFileSync } from "node:fs";
import { fileURLToPath, URL } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";
import { VitePWA } from "vite-plugin-pwa";

const goServer = "http://127.0.0.1:8484";

// The light theme's value of a token, so the manifest carries no colour of its own (R3-13).
function lightToken(name: string): string {
  const tokens = readFileSync(
    new URL("./src/shared/ui/tokens.css", import.meta.url),
    "utf8",
  );
  const value = new RegExp(`${name}:\\s*([^;]+);`).exec(tokens)?.[1];
  if (!value) throw new Error(`tokens.css has no ${name}`);
  return value.trim();
}

// Relative asset URLs resolve against the <base href> the server sets (06, "Request lifecycle").
export default defineConfig({
  base: "./",
  plugins: [
    vue(),
    tailwindcss(),
    // ADR-0007: main.ts registers the worker itself, at the base path, and decides when it takes over.
    VitePWA({
      strategies: "injectManifest",
      srcDir: "src/app/sw",
      filename: "sw.ts",
      injectRegister: null,
      injectManifest: { globPatterns: ["**/*.{js,css,html,svg,woff2}"] },
      manifest: {
        name: "WTrain",
        short_name: "WTrain",
        start_url: "./",
        scope: "./",
        display: "standalone",
        theme_color: lightToken("--wt-accent"),
        background_color: lightToken("--wt-bg"),
        icons: [
          { src: "icons/icon-192.png", sizes: "192x192", type: "image/png" },
          { src: "icons/icon-512.png", sizes: "512x512", type: "image/png" },
        ],
      },
    }),
  ],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  build: {
    outDir: fileURLToPath(new URL("../internal/web/dist", import.meta.url)),
    emptyOutDir: true,
  },
  server: {
    proxy: { "/api": goServer, "/healthz": goServer },
  },
});
