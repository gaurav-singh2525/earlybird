// ESLint flat config shared by the TypeScript packages (worker/, later web/).
// Formatting is Prettier's job; ESLint only reports likely bugs.
import js from "@eslint/js";
import tseslint from "typescript-eslint";

export default tseslint.config(
  { ignores: ["**/node_modules/**", "**/dist/**", "**/.wrangler/**", "pipeline/**", "agent/**"] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
);
