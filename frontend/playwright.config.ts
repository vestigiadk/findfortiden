import { defineConfig } from "@playwright/test";

// Testene bruger faste svar fra tests/api.ts og kræver hverken database eller netværk.
export default defineConfig({
  testDir: "tests",
  fullyParallel: true,
  workers: 4,
  retries: process.env.CI ? 1 : 0,
  use: {
    baseURL: "http://127.0.0.1:4173",
    channel: "chrome",
    locale: "da-DK",
    launchOptions: { args: ["--use-angle=swiftshader", "--enable-unsafe-swiftshader"] },
  },
  // Porten er lukket, så testene heller ikke rammer en server, der kører lokalt.
  webServer: { command: "npx vite preview --host 127.0.0.1 --port 4173", url: "http://127.0.0.1:4173", reuseExistingServer: false, env: { BACKEND: "http://127.0.0.1:9" } },
  projects: [
    { name: "desktop", use: { viewport: { width: 1280, height: 800 } } },
    { name: "mobil", use: { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } },
  ],
});
