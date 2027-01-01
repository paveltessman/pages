import { defineConfig } from "@playwright/test";

const baseURL = "http://127.0.0.1:39771";
export default defineConfig({
  testDir: "./tests",
  use: { baseURL },
  webServer: {
    command:
      'exec ../oneliners -addr 127.0.0.1:39771 -db "$(mktemp -d)/site.sqlite"',
    url: baseURL,
  },
});
