// Runs before every test file (see `test.setupFiles` in vite.config.ts).
import "@testing-library/jest-dom/vitest"; // adds matchers like toBeInTheDocument()
import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// Unmount components after each test so tests can't see each other's DOM.
// (Testing Library only does this automatically when Vitest globals are enabled.)
afterEach(cleanup);
