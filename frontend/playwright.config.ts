import { defineConfig } from "@playwright/test";

// Testene bruger faste svar fra tests/api.ts og kræver hverken database eller netværk.
const port = process.env.PORT ?? "4173";

export default defineConfig({
  testDir: "tests",
  fullyParallel: true,
  workers: 4,
  retries: process.env.CI ? 1 : 0,
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    channel: "chrome",
    locale: "da-DK",
    serviceWorkers: "block", // Ellers når kaldene ikke de faste svar. offline.spec.ts slår dem til.
    launchOptions: { args: ["--use-angle=swiftshader", "--enable-unsafe-swiftshader"] },
  },
  webServer: { command: `npx vite preview --host 127.0.0.1 --port ${port} --strictPort`, url: `http://127.0.0.1:${port}`, reuseExistingServer: false },
  projects: [
    { name: "desktop", use: { viewport: { width: 1280, height: 800 } } },
    { name: "mobil", use: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } },
  ],
});
