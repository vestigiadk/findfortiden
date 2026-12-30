import { readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { brotliCompressSync, gzipSync } from "node:zlib";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";

const backend = process.env.BACKEND ?? "http://127.0.0.1:8080";

const outDir = "../internal/web/dist";

/** Komprimerer filerne ved bygningen, så serveren ikke skal gøre det ved hvert besøg. */
const precompress: Plugin = {
  name: "precompress",
  apply: "build",
  closeBundle() {
    for (const name of readdirSync(outDir, { recursive: true, encoding: "utf8" })) {
      const file = join(outDir, name);
      if (!/\.(js|css|svg|txt)$/.test(name) || !statSync(file).isFile()) continue;
      const body = readFileSync(file);
      writeFileSync(`${file}.br`, brotliCompressSync(body));
      writeFileSync(`${file}.gz`, gzipSync(body, { level: 9 }));
    }
  },
};

export default defineConfig({
  plugins: [react(), precompress],
  server: { port: 5173, proxy: { "/api": backend } },
  // Browsertestene kører her og må ikke nå en rigtig server.
  preview: { proxy: {} },
  optimizeDeps: { exclude: ["maplibre-gl"] },
  build: { outDir, emptyOutDir: true, assetsInlineLimit: 0, license: { fileName: "licenses.txt" }, chunkSizeWarningLimit: 1200 },
});
