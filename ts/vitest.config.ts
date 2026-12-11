import { defineConfig } from "vitest/config";

// tests/testdata holds the checked fixture trees; only tests/*.test.ts are tests.
export default defineConfig({
  test: { include: ["tests/*.test.ts"] },
});
