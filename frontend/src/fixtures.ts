export const places = [
  { id: "valmont", name: "Valmont", x: 160, y: 315 },
  { id: "bellere", name: "Bellere Bridge", x: 420, y: 222 },
  { id: "montreuil", name: "Montreuil", x: 635, y: 139 },
] as const;

export const routes = [
  { from: "valmont", to: "bellere", km: 18, path: "M160 315 L256 280 L420 222" },
  { from: "bellere", to: "montreuil", km: 14, path: "M420 222 L550 190 L635 139" },
  { from: "valmont", to: "montreuil", km: 32, path: "M160 315 L256 280 L420 222 L550 190 L635 139" },
] as const;

export const intelligence = [
  { id: "scout", kind: "Report", source: "Lt. Moreau", described: 5, received: 7, place: "bellere", x: 443, y: 250, uncertainty: "Approximate, east bank", text: "A column was seen crossing east at dawn. Its rear was lost in fog." },
  { id: "rider", kind: "Report", source: "Courier Petit", described: 6, received: 8, place: "bellere", x: 397, y: 199, uncertainty: "Approximate, west approach", text: "The bridge stood empty. I heard wheels on the western road." },
  { id: "watch", kind: "Observation", source: "GHQ watch", described: 8, received: 8, place: "valmont", x: 180, y: 342, uncertainty: "Location confirmed", text: "The Valmont road is passable within sight of headquarters." },
  { id: "assessment", kind: "Estimate", source: "Chief of staff", described: 8, received: 8, place: "bellere", x: 481, y: 221, uncertainty: "Low confidence, either bank possible", text: "One unidentified formation may be near Bellere. Moreau and Petit report conflicting dispositions." },
  { id: "alternative", kind: "Hypothesis", source: "Chief of staff", described: null, received: 8, place: "montreuil", x: 590, y: 110, uncertainty: "Speculative, direction unknown", text: "The sounds might be civilian wagons on the Montreuil road." },
] as const;

export const illustrations = [
  { id: "survey", label: "Background survey area", scope: "background", expires: 10, path: "M267 225 Q348 142 399 181 Q430 237 348 268 Z" },
  { id: "column", label: "Hypothetical column", scope: "conversation", expires: null, path: "M432 238 L468 260 L510 251" },
] as const;

export type Reference = { kind: "place" | "evidence" | "draft" | "illustration"; id: string };
export const reply = {
  text: "The Bellere reports disagree. Keep both originals attached to the assessment.",
  points: ["Ask the watch for confirmation.", "Keep the western approach under observation."],
  rows: [["East bank", "Moreau reported a crossing"], ["West approach", "Petit heard wheels"]],
  references: [
    { kind: "evidence", id: "scout" }, { kind: "place", id: "bellere" },
    { kind: "draft", id: "staff-note" }, { kind: "illustration", id: "column" },
    { kind: "place", id: "unknown-location" },
  ] satisfies Reference[],
};

export const openingHistory: { id: number; messages: Message[] }[] = [{
  id: 0, messages: [{ speaker: "Player", hour: 7, text: "Which road approaches Bellere?", references: [] }],
}];

export type Message = {
  speaker: "Player" | "Chief of staff";
  hour: number;
  text: string;
  references: Reference[];
  detail?: typeof reply;
  cutoff?: number;
};

export type DispatchStatus = "Received" | "Draft" | "Approved · revisable" | "Approved · irrevocable" | "Dispatched" | "Acceptance uncertain" | "Withdrawn";
export const campaignDate = "1809-05-09";

export type Dispatch = {
  id: string;
  correspondent: string;
  date: string;
  text: string;
  hour: number;
  status: DispatchStatus;
  priority: string;
  revisable: boolean;
  estimate?: string;
  warning?: string;
  evidence?: string;
};

export const dispatches: Dispatch[] = [
  { id: "received", date: campaignDate, correspondent: "Lt. Moreau", text: intelligence[0].text, hour: 7, status: "Received", priority: "Routine", revisable: false },
  { id: "yesterday", date: "1809-05-08", correspondent: "Lt. Moreau", text: "Arrived at the Valmont watch post before dusk.", hour: 18, status: "Received", priority: "Routine", revisable: false },
  { id: "receipt", date: campaignDate, correspondent: "Valmont watch", text: "The watch confirms receipt of the road survey order at 08:00.", hour: 8, status: "Received", priority: "Routine", revisable: false },
  { id: "sent", date: campaignDate, correspondent: "Valmont watch", text: "Survey the western road.", hour: 6, status: "Dispatched", priority: "Routine", revisable: false, evidence: "receipt" },
  { id: "uncertain", date: campaignDate, correspondent: "Courier Petit", text: "Confirm the condition of the bridge.", hour: 8, status: "Acceptance uncertain", priority: "Routine", revisable: false },
  { id: "sealed", date: campaignDate, correspondent: "Valmont watch", text: "Hold one courier at headquarters.", hour: 9, status: "Approved · irrevocable", priority: "Routine", revisable: false },
];

export const staffDraft: Dispatch = {
  id: "staff-note", date: campaignDate, correspondent: "Lt. Moreau", text: "Confirm the east bank sighting from your present position.",
  hour: 9, status: "Draft", priority: "Urgent", revisable: true,
  estimate: "About two hours, subject to visibility and road conditions.",
  warning: "The intended courier route crosses an unconfirmed approach.",
};

export const duties = [
  { instruction: "Check the condition of the Bellere approach.", interpretation: "Seek independent reports about the west road and bridge.", status: "Open", deadline: 11 },
  { instruction: "Keep the Valmont watch informed.", interpretation: "Send the latest road survey request to the watch.", status: "Complete", deadline: 8 },
];

export const fixtureClock = {
  start: 8,
  interruption: 10,
  suspension: 12,
  completion: 14,
  notice: "Conflicting patrol traffic at Bellere requires a decision.",
  blocker: "Decide whether the watch should check the western approach.",
};

export function hourLabel(hour: number) {
  return `${String(hour).padStart(2, "0")}:00`;
}

export function dateLabel(date: string) {
  return new Intl.DateTimeFormat("en-GB", {
    day: "numeric", month: "short", year: "numeric", timeZone: "UTC",
  }).format(new Date(date));
}
