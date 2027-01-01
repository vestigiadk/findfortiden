import { createHash } from "node:crypto";
import { readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { brotliCompressSync, gzipSync } from "node:zlib";
import react from "@vitejs/plugin-react";
import { defineConfig, type Plugin } from "vite";

const backend = process.env.BACKEND ?? "http://127.0.0.1:8080";

const mapTiles = "https://findfortiden-kort.s3.fr-par.scw.cloud";

const outDir = "../internal/web/dist";

/** Laver /sw.js med listen over de filer, guiden skal bruge uden net. */
const serviceWorker: Plugin = {
  name: "service-worker",
  apply: "build",
  generateBundle(_, bundle) {
    // Skrifttegn til andre alfabeter hentes kun, hvis de bruges.
    const files = Object.keys(bundle).filter((f) => f.startsWith("assets/") && !/cyrillic|vietnamese/.test(f)).sort();
    const shell = ["/favicon.svg", ...files.map((f) => `/${f}`)];
    const source = readFileSync("src/sw.js", "utf8");
    const build = createHash("sha256").update(source + shell.join() + readFileSync("index.html", "utf8") + readFileSync("public/favicon.svg", "utf8")).digest("hex").slice(0, 12);
    this.emitFile({ type: "asset", fileName: "sw.js", source: `const BUILD = "${build}";\nconst SHELL = ${JSON.stringify(shell)};\n${source}` });
  },
};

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
  plugins: [react(), serviceWorker, precompress],
  server: { port: 5173, proxy: {
    "/api": backend,
    // Bucketen svarer kun findfortiden.dk, så ved udvikling går kortet gennem Vite.
    "/kort": { target: mapTiles, changeOrigin: true, rewrite: (path) => path.replace("/kort", "") },
  } },
  // Browsertestene kører her og må ikke nå en rigtig server.
  preview: { proxy: {} },
  optimizeDeps: { exclude: ["maplibre-gl"] },
  // Vites egne grænser, men fra iOS 16.0 som appen. Ellers kan kortets fil ikke læses før iOS 16.4.
  build: { target: ["chrome111", "edge111", "firefox114", "safari16.0", "ios16.0"], outDir, emptyOutDir: true, assetsInlineLimit: 0, license: { fileName: "licenses.txt" }, chunkSizeWarningLimit: 1200 },
});
