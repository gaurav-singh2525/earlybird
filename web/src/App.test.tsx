import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { App } from "./App";

describe("App", () => {
  it("renders the product name as the page heading", () => {
    render(<App />);
    // Query by role, like a screen reader would: this also checks accessibility.
    expect(screen.getByRole("heading", { level: 1, name: "Earlybird" })).toBeInTheDocument();
  });
});
