import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// One config for the dev server, the production build and the tests.
export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom", // a simulated browser DOM inside Node
    setupFiles: ["./src/test-setup.ts"],
  },
});
