// ESLint flat config shared by the TypeScript packages (worker/, web/).
// Formatting is Prettier's job; ESLint only reports likely bugs.
import js from "@eslint/js";
import { defineConfig } from "eslint/config";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";

export default defineConfig(
  { ignores: ["**/node_modules/**", "**/dist/**", "**/.wrangler/**", "pipeline/**", "agent/**"] },
  js.configs.recommended,
  tseslint.configs.recommended,
  {
    // Rules of Hooks (e.g. no useState inside an `if`) apply to the React app only.
    files: ["web/**/*.{ts,tsx}"],
    extends: [reactHooks.configs.flat.recommended],
  },
);
