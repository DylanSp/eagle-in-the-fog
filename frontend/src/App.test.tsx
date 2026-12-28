// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const button = (name: string | RegExp) => screen.getByRole<HTMLButtonElement>("button", { name });
const tab = (name: string) => screen.getByRole("tab", { name });
const textBox = (name: string) => screen.getByRole<HTMLTextAreaElement>("textbox", { name });

function setup() {
  const user = userEvent.setup();
  render(<App />);
  return user;
}

async function advance(user: ReturnType<typeof userEvent.setup>) {
  await user.click(button("Advance one hour"));
  await user.click(button("Process fixture hour"));
  expect(screen.getByText(/Processing · awaiting/)).toBeDefined();
  await user.click(button("Finish fixture hour"));
}

it("locates places with the keyboard, preserves the D3 viewport and inspects both reports", async () => {
  const user = setup();
  const viewport = screen.getByTestId("map-viewport");
  const initial = viewport.getAttribute("transform");
  await user.type(screen.getByRole("combobox", { name: "Find a place" }), "Montreuil{Enter}");
  expect(screen.getByText("Selected place ·")).toBeDefined();
  expect(viewport.getAttribute("transform")).not.toBe(initial);
  const located = viewport.getAttribute("transform");
  tab("Staff").focus();
  await user.keyboard("{ArrowRight}");
  expect(document.activeElement).toBe(tab("Correspondence"));
  expect(viewport.getAttribute("transform")).toBe(located);
  await user.click(button("Report · Lt. Moreau"));
  expect(screen.getByText(/A column was seen crossing east/)).toBeDefined();
  await user.click(button("Report · Courier Petit"));
  expect(screen.getByText(/The bridge stood empty/)).toBeDefined();
  await user.click(button("Report · Lt. Moreau"));
  expect(screen.getByText(/A column was seen crossing east/)).toBeDefined();
  await user.selectOptions(screen.getByRole("combobox", { name: "Route to" }), "montreuil");
  expect(screen.getByText("32 km by road via Bellere Bridge")).toBeDefined();
});

it("keeps pending consultation, correspondence edits and map selection during the urgent decision", async () => {
  const user = setup();
  await user.click(button("Estimate · Chief of staff"));
  await user.click(button("Attach to staff message"));
  expect(button("Remove Chief of staff")).toBeDefined();
  await user.type(textBox("Message to staff"), "Compare the reports");
  await user.click(button("Send message"));
  await user.type(textBox("Message to staff"), "A follow-up");
  expect(button("Send message").disabled).toBe(true);
  await user.click(tab("Correspondence"));
  await user.click(button("Compose dispatch"));
  await user.type(textBox("Recipient"), "Captain Laurent");
  await user.type(textBox("Exact dispatch text"), "Keep the bridge in sight.");
  await advance(user);
  expect(screen.getByText("9 May 1809 · 09:00")).toBeDefined();
  expect(screen.getByText("Paused")).toBeDefined();
  await advance(user);
  expect(screen.getByRole("alert")).toBeDefined();
  expect(textBox("Exact dispatch text").value).toBe("Keep the bridge in sight.");
  expect(screen.getByText(/One unidentified formation/)).toBeDefined();
  expect(button("Resume").disabled).toBe(true);
  await user.click(button("Dismiss urgent banner"));
  expect(button("Resume").disabled).toBe(true);
  await user.click(button("Record fixture decision"));
  expect(screen.getByText("Paused")).toBeDefined();
  expect(button("Resume").disabled).toBe(false);
  await user.click(tab("Staff"));
  expect(textBox("Message to staff").value).toBe("A follow-up");
  expect(screen.getByText("Chief of staff is working.")).toBeDefined();
  await user.click(button("Resume"));
  expect(screen.getByText("Advancing")).toBeDefined();
});

it("renders inert transcript content and structured reply, then clears conversation illustrations independently", async () => {
  const fetch = vi.fn();
  vi.stubGlobal("fetch", fetch);
  const user = setup();
  await user.type(textBox("Message to staff"), "<img src=x onerror=alert(1)>");
  await user.click(button("Send message"));
  await user.click(button("Complete fixture reply"));
  expect(screen.getByText("<img src=x onerror=alert(1)>")).toBeDefined();
  expect(document.querySelector("img")).toBeNull();
  expect(screen.getByRole("table")).toBeDefined();
  expect(screen.queryByText("unknown-location")).toBeNull();
  expect(button("Dismiss Hypothetical column")).toBeDefined();
  await user.click(button("Dismiss Hypothetical column"));
  expect(screen.queryByRole("button", { name: "Dismiss Hypothetical column" })).toBeNull();
  await user.click(button("Hypothetical column"));
  await user.click(button("Review staff draft"));
  expect(textBox("Exact dispatch text").value).toMatch(/Confirm the east bank/);
  await user.click(tab("Staff"));
  await user.click(button("Replace conversation"));
  expect(screen.queryByRole("button", { name: "Dismiss Hypothetical column" })).toBeNull();
  expect(button(/Dismiss Background survey area/)).toBeDefined();
  expect(button("Report · Lt. Moreau")).toBeDefined();
  await advance(user);
  await advance(user);
  expect(screen.queryByRole("button", { name: /Dismiss Background survey area/ })).toBeNull();
  expect(fetch).not.toHaveBeenCalled();
});

it("ignores a late reply and preserves archived unanswered text in read-only history", async () => {
  const user = setup();
  await user.type(textBox("Message to staff"), "Wait for the western watch");
  await user.click(button("Send message"));
  await user.click(button("End conversation"));
  await user.click(button("Start conversation"));
  await user.click(button("Deliver late fixture reply"));
  expect(within(screen.getByLabelText("Active transcript")).queryByText(/Bellere reports disagree/)).toBeNull();
  await user.click(button("Conversation history"));
  await user.type(textBox("Search history"), "western watch");
  await user.click(screen.getByText("Ended consultation 1"));
  const history = within(screen.getByLabelText("Read-only conversation history"));
  expect(history.getByText("Wait for the western watch")).toBeDefined();
  expect(history.queryByRole("button")).toBeNull();
});

it("filters correspondence and requires explicit renewed approval and warning override", async () => {
  const user = setup();
  await user.type(textBox("Message to staff"), "Draft a check");
  await user.click(button("Send message"));
  await user.click(button("Complete fixture reply"));
  await user.click(button("Review staff draft"));
  await user.click(button("Drafts"));
  await user.selectOptions(screen.getByRole("combobox", { name: "Correspondent" }), "Lt. Moreau");
  await user.type(textBox("Search correspondence"), "east bank");
  expect(button("Lt. Moreau · 9 May 1809 · 09:00 · Draft")).toBeDefined();
  expect(button("Approve exact dispatch").disabled).toBe(true);
  await user.click(screen.getByRole("checkbox", { name: "Explicitly override this warning" }));
  await user.click(button("Approve exact dispatch"));
  expect(button("Withdraw approval")).toBeDefined();
  await user.type(textBox("Exact dispatch text"), " Report back.");
  expect(button("Approve exact dispatch").disabled).toBe(true);
  await user.click(screen.getByRole("checkbox", { name: "Explicitly override this warning" }));
  await user.click(button("Approve exact dispatch"));
  await user.click(button("Outgoing"));
  expect(button("Lt. Moreau · 9 May 1809 · 09:00 · Approved · revisable")).toBeDefined();
});

it("requires explicit resumption after technical suspension and stops at completion", async () => {
  const user = setup();
  await advance(user);
  await advance(user);
  await user.click(button("Dismiss urgent banner"));
  await user.click(button("Record fixture decision"));
  await advance(user);
  await advance(user);
  expect(screen.getByText("Suspended")).toBeDefined();
  expect(button("Resume").disabled).toBe(true);
  await user.click(button("Acknowledge fixture recovery"));
  expect(screen.getByText("Paused")).toBeDefined();
  await advance(user);
  await advance(user);
  expect(screen.getByText("Completed")).toBeDefined();
  expect(button("Advance one hour").disabled).toBe(true);
});

it("filters immutable received originals by their individual dates", async () => {
  const user = setup();
  await user.click(tab("Correspondence"));
  await user.click(button("Received"));
  const filter = screen.getByLabelText("Date");
  expect(button("Lt. Moreau · 8 May 1809 · 18:00 · Received")).toBeDefined();
  expect(button("Lt. Moreau · 9 May 1809 · 07:00 · Received")).toBeDefined();
  fireEvent.change(filter, { target: { value: "1809-05-08" } });
  expect(screen.queryByRole("button", { name: "Lt. Moreau · 9 May 1809 · 07:00 · Received" })).toBeNull();
  await user.click(button("Lt. Moreau · 8 May 1809 · 18:00 · Received"));
  expect(screen.getByText("Arrived at the Valmont watch post before dusk.")).toBeDefined();
  expect(screen.getByText("Received · 8 May 1809 · 18:00")).toBeDefined();
});
