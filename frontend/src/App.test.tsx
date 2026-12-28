// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";

afterEach(cleanup);

it("renders field notes and preserves keyboard edits across view changes", async () => {
  const user = userEvent.setup();
  render(<App loadBulletin={() => "Bellere bridge is open."} />);
  expect(screen.getByRole("heading", { name: "Eagle in the Fog" })).toBeDefined();

  await user.tab();
  await user.tab();
  const notes = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Field notes" });
  expect(document.activeElement).toBe(notes);
  await user.keyboard("Keep this note");
  await user.tab({ shift: true });
  await user.keyboard("{Enter}");

  expect(screen.getByText("Bellere bridge is open.")).toBeDefined();
  await user.keyboard(" ");
  expect(screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Field notes" }).value)
    .toBe("Keep this note");
});

it("retries a failed bulletin and renders hostile markup literally", async () => {
  const hostile = '<img src="missing" onerror="alert(1)">';
  const loadBulletin = vi.fn<() => string>()
    .mockImplementationOnce(() => { throw new Error("private error sentinel"); })
    .mockReturnValue(hostile);
  const user = userEvent.setup();
  render(<App loadBulletin={loadBulletin} />);
  await user.click(screen.getByRole("button", { name: "Show Bellere bulletin" }));
  expect(screen.getByRole("alert").textContent).toBe("The bulletin could not be loaded.");
  expect(document.body.textContent).not.toContain("private error sentinel");

  await user.tab();
  await user.keyboard("{Enter}");
  expect(screen.queryByRole("alert")).toBeNull();
  expect(screen.getByText(hostile)).toBeDefined();
  expect(document.querySelector("img")).toBeNull();
});
