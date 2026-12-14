import { fileURLToPath, URL } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";

const goServer = "http://127.0.0.1:8484";

// Relative asset URLs resolve against the <base href> the server sets (06, "Request lifecycle").
export default defineConfig({
  base: "./",
  plugins: [vue(), tailwindcss()],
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
