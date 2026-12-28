import { useState } from "react";
import { dateLabel, hourLabel, type Dispatch } from "./fixtures";
import styles from "./App.module.css";

type Props = {
  records: Dispatch[];
  selected: string | null;
  onSelect: (id: string) => void;
  onUpdate: (record: Dispatch) => void;
  onCompose: () => void;
};

const views = ["Combined", "Received", "Drafts", "Outgoing"] as const;

export function Correspondence({ records, selected, onSelect, onUpdate, onCompose }: Props) {
  const [view, setView] = useState<typeof views[number]>("Combined");
  const [search, setSearch] = useState("");
  const [correspondent, setCorrespondent] = useState("");
  const [date, setDate] = useState("");
  const [status, setStatus] = useState("");
  const record = records.find(({ id }) => id === selected);
  const matches = records.filter((item) =>
    (view === "Combined" || (view === "Received" && item.status === "Received") ||
      (view === "Drafts" && item.status === "Draft") ||
      (view === "Outgoing" && !["Received", "Draft"].includes(item.status))) &&
    (!correspondent || item.correspondent === correspondent) &&
    (!date || date === item.date) &&
    (!status || item.status === status) &&
    `${item.correspondent} ${item.text}`.toLowerCase().includes(search.trim().toLowerCase()));

  return <>
    <div className={styles.actions}>
      <button onClick={onCompose}>Compose dispatch</button>
      {views.map((name) => <button key={name} aria-pressed={name === view} onClick={() => setView(name)}>{name}</button>)}
    </div>
    <div className={styles.filters}>
      <label>Search correspondence <input value={search} onChange={(event) => setSearch(event.target.value)} /></label>
      <label>Correspondent <select value={correspondent} onChange={(event) => setCorrespondent(event.target.value)}>
        <option value="">All</option>
        {[...new Set(records.map((item) => item.correspondent).filter(Boolean))].map((name) => <option key={name}>{name}</option>)}
      </select></label>
      <label>Date <input type="date" value={date} onChange={(event) => setDate(event.target.value)} /></label>
      <label>Status <select value={status} onChange={(event) => setStatus(event.target.value)}>
        <option value="">All</option>
        {[...new Set(records.map((item) => item.status))].map((name) => <option key={name}>{name}</option>)}
      </select></label>
    </div>
    <ul className={styles.recordList}>
      {matches.map((item) => <li key={item.id}>
        <button aria-pressed={item.id === selected} onClick={() => onSelect(item.id)}>
          {item.correspondent || "New correspondent"} · {dateLabel(item.date)} · {hourLabel(item.hour)} · {item.status}
        </button>
      </li>)}
      {!matches.length && <li>No matching correspondence.</li>}
    </ul>
    {record && <DispatchReview key={record.id} record={record} onUpdate={onUpdate} onSelect={onSelect} />}
  </>;
}

function DispatchReview({ record, onUpdate, onSelect }: {
  record: Dispatch;
  onUpdate: (record: Dispatch) => void;
  onSelect: (id: string) => void;
}) {
  const [override, setOverride] = useState(false);
  const editable = record.status === "Draft" || record.status === "Approved · revisable";

  function revise(change: Partial<Dispatch>) {
    setOverride(false);
    onUpdate({ ...record, ...change, status: "Draft" });
  }

  return <section className={styles.review} aria-label="Dispatch review">
    <h2>{record.status === "Received" ? "Received original" : "Dispatch review"}</h2>
    <p className={styles.eyebrow}>{record.status}</p>
    {editable ? <>
      <label>Recipient <input value={record.correspondent}
        onChange={(event) => revise({ correspondent: event.target.value })} /></label>
      <label>Exact dispatch text <textarea rows={4} value={record.text}
        onChange={(event) => revise({ text: event.target.value })} /></label>
      <label>Priority <select value={record.priority} onChange={(event) => revise({ priority: event.target.value })}>
        <option>Routine</option><option>Urgent</option>
      </select></label>
    </> : <>
      <p>Correspondent · {record.correspondent}</p>
      <p className={styles.literal}>{record.text}</p>
      <p>Priority · {record.priority}</p>
    </>}
    <p>{record.status === "Received" ? "Received" : "Intended hour"} · {dateLabel(record.date)} · {hourLabel(record.hour)}</p>
    {record.status !== "Received" && <p>{record.revisable ? "Revisable or withdrawable before fixture dispatch." : "Irrevocable."}</p>}
    {record.estimate && <p>Estimate · {record.estimate}</p>}
    {record.warning && <p className={styles.warning}>Warning · {record.warning}</p>}
    {record.status === "Draft" && <>
      {record.warning && <label><input type="checkbox" checked={override}
        onChange={(event) => setOverride(event.target.checked)} /> Explicitly override this warning</label>}
      <button disabled={!record.correspondent.trim() || !record.text.trim() || (!!record.warning && !override)}
        onClick={() => {
          onUpdate({ ...record, status: record.revisable ? "Approved · revisable" : "Approved · irrevocable" });
          setOverride(false);
        }}>Approve exact dispatch</button>
    </>}
    {record.status === "Approved · revisable" &&
      <button onClick={() => onUpdate({ ...record, status: "Withdrawn" })}>Withdraw approval</button>}
    {record.evidence && <button onClick={() => { if (record.evidence) onSelect(record.evidence); }}>Inspect separate receipt evidence</button>}
  </section>;
}
