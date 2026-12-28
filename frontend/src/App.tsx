import { useRef, useState } from "react";
import { Correspondence } from "./Correspondence";
import { OperationalMap } from "./OperationalMap";
import {
  campaignDate, dateLabel, dispatches, duties, fixtureClock, hourLabel, illustrations, intelligence, openingHistory, places,
  reply, staffDraft, type Dispatch, type Message, type Reference,
} from "./fixtures";
import styles from "./App.module.css";

const tabs = ["Staff", "Correspondence", "Responsibilities"] as const;
type Phase = "Paused" | "Advancing" | "Processing" | "Suspended" | "Completed";
type Conversation = { id: number; messages: Message[] };
type Pending = { id: number; conversation: number; hour: number };

function referenceKey(reference: Reference) {
  return `${reference.kind}:${reference.id}`;
}

function referenceLabel(reference: Reference, records: Dispatch[]) {
  switch (reference.kind) {
    case "place": return places.find(({ id }) => id === reference.id)?.name;
    case "evidence": return intelligence.find(({ id }) => id === reference.id)?.source;
    case "draft": return records.some(({ id }) => id === reference.id) ? "Review staff draft" : undefined;
    case "illustration": return illustrations.find(({ id }) => id === reference.id)?.label;
  }
}

export function App() {
  const [tab, setTab] = useState<typeof tabs[number]>("Staff");
  const [expanded, setExpanded] = useState(false);
  const [hour, setHour] = useState(fixtureClock.start);
  const [phase, setPhase] = useState<Phase>("Paused");
  const [speed, setSpeed] = useState("Normal");
  const [step, setStep] = useState(false);
  const [urgent, setUrgent] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const [noticesOpen, setNoticesOpen] = useState(false);
  const [noticeRecorded, setNoticeRecorded] = useState(false);
  const [selection, setSelection] = useState<Reference | null>(null);
  const [dismissed, setDismissed] = useState<string[]>([]);
  const [column, setColumn] = useState(false);
  const [conversation, setConversation] = useState<Conversation | null>({ id: 1, messages: [] });
  const [pending, setPending] = useState<Pending | null>(null);
  const [retiredPending, setRetiredPending] = useState<Pending | null>(null);
  const [composer, setComposer] = useState("");
  const [references, setReferences] = useState<Reference[]>([]);
  const [history, setHistory] = useState<Conversation[]>(openingHistory);
  const [historyOpen, setHistoryOpen] = useState(false);
  const [historyQuery, setHistoryQuery] = useState("");
  const [records, setRecords] = useState(dispatches);
  const [selectedDispatch, setSelectedDispatch] = useState<string | null>(null);
  const nextID = useRef(2);
  const illustrationIDs = illustrations.filter((item) => !dismissed.includes(item.id) &&
    ((item.scope === "conversation" && column && conversation) ||
      (item.scope === "background" && hour < item.expires))).map(({ id }) => id);

  function startClock(singleHour: boolean) {
    if (phase !== "Paused" || blocked || urgent) return;
    setStep(singleHour);
    setPhase("Advancing");
  }

  function progressClock() {
    if (phase === "Advancing") {
      setPhase("Processing");
      return;
    }
    if (phase !== "Processing") return;
    const nextHour = hour + 1;
    setHour(nextHour);
    setRecords((current) => current.map((item) => item.date === campaignDate && item.hour <= nextHour && item.status.startsWith("Approved")
      ? { ...item, status: "Dispatched" } : item));
    if (nextHour === fixtureClock.interruption) {
      setUrgent(true);
      setBlocked(true);
      setNoticeRecorded(true);
      setPhase("Paused");
    } else if (nextHour === fixtureClock.suspension) {
      setPhase("Suspended");
    } else if (nextHour === fixtureClock.completion) {
      setPhase("Completed");
    } else {
      setPhase(step ? "Paused" : "Advancing");
    }
  }

  function send() {
    if (!conversation || pending || !composer.trim()) return;
    setPending({ id: nextID.current++, conversation: conversation.id, hour });
    setConversation({ ...conversation, messages: [...conversation.messages,
      { speaker: "Player", hour, text: composer, references }] });
    setComposer("");
    setReferences([]);
  }

  function finish(request: Pending) {
    if (pending?.id !== request.id || conversation?.id !== request.conversation) return;
    setConversation({ ...conversation, messages: [...conversation.messages, {
      speaker: "Chief of staff", hour, cutoff: request.hour, text: reply.text, references: reply.references, detail: reply,
    }] });
    setRecords((current) => current.some(({ id }) => id === staffDraft.id) ? current : [...current, staffDraft]);
    setColumn(true);
    setPending(null);
  }

  function endConversation(replace: boolean) {
    if (!conversation) return;
    setHistory((current) => [...current, conversation]);
    setRetiredPending(pending);
    setPending(null);
    setColumn(false);
    setDismissed((current) => current.filter((id) => id !== "column"));
    setConversation(replace ? { id: nextID.current++, messages: [] } : null);
    setComposer("");
    setReferences([]);
  }

  function openReference(reference: Reference) {
    if (!referenceLabel(reference, records)) return;
    if (reference.kind === "draft") {
      setSelectedDispatch(reference.id);
      setTab("Correspondence");
    } else if (reference.kind === "illustration") {
      if (conversation && reference.id === "column") {
        setColumn(true);
        setDismissed((current) => current.filter((id) => id !== reference.id));
      }
    } else {
      setSelection(reference);
    }
  }

  function attach(reference: Reference) {
    setReferences((current) => current.some((item) => referenceKey(item) === referenceKey(reference))
      ? current : [...current, reference]);
    setTab("Staff");
  }

  function showMessage(message: Message, historical: boolean) {
    return <article className={styles.message}>
      <header><strong>{message.speaker}</strong> · {hourLabel(message.hour)}
        {message.cutoff !== undefined && ` · Assessment cutoff ${hourLabel(message.cutoff)}`}</header>
      <p className={styles.literal}>{message.text}</p>
      {message.detail && <>
        <ul>{message.detail.points.map((point) => <li key={point}>{point}</li>)}</ul>
        <table><thead><tr><th scope="col">Area</th><th scope="col">Evidence</th></tr></thead>
          <tbody>{message.detail.rows.map(([area, evidence]) => <tr key={area}><th scope="row">{area}</th><td>{evidence}</td></tr>)}</tbody>
        </table>
      </>}
      <div className={styles.actions}>{message.references.map((reference) => {
        const label = referenceLabel(reference, records);
        if (!label) return null;
        return historical || message.speaker === "Player" ? <span key={referenceKey(reference)}>{label}</span>
          : <button key={referenceKey(reference)} onClick={() => openReference(reference)}>{label}</button>;
      })}</div>
    </article>;
  }

  function compose() {
    const id = `direct-${nextID.current++}`;
    setRecords((current) => [...current, {
      id, date: campaignDate, correspondent: "", text: "", hour: hour + 1, priority: "Routine", status: "Draft", revisable: true,
    }]);
    setSelectedDispatch(id);
  }

  return <div className={styles.workspace}>
    <header className={styles.masthead}>
      <div><h1>Eagle in the Fog</h1><span>Fictional GHQ workspace</span></div>
      <div className={styles.clock} aria-label="Campaign controls">
        <div><strong>{dateLabel(campaignDate)} · {hourLabel(hour)}</strong><span role="status">{phase === "Processing" ? "Processing · awaiting the hourly barrier" : phase}</span></div>
        <div className={styles.actions}>
          <label>Speed <select value={speed} onChange={(event) => setSpeed(event.target.value)}>
            <option>Normal</option><option>Fast</option>
          </select></label>
          <button disabled={phase !== "Paused" || blocked || urgent} onClick={() => startClock(false)}>Resume</button>
          <button disabled={phase !== "Advancing" && phase !== "Processing"} onClick={() => setPhase("Paused")}>Pause</button>
          <button disabled={phase !== "Paused" || blocked || urgent} onClick={() => startClock(true)}>Advance one hour</button>
          {(phase === "Advancing" || phase === "Processing") && <button onClick={progressClock}>
            {phase === "Advancing" ? "Process fixture hour" : "Finish fixture hour"}
          </button>}
          {phase === "Suspended" && <button onClick={() => setPhase("Paused")}>Acknowledge fixture recovery</button>}
        </div>
        <div>Next eligible hour · {phase === "Completed" ? "Campaign completed" : hourLabel(hour + 1)}</div>
      </div>
      <button aria-expanded={noticesOpen} onClick={() => setNoticesOpen(!noticesOpen)}>Notices and decisions</button>
    </header>
    {(urgent || blocked || phase === "Suspended" || noticesOpen) && <section className={styles.notice} aria-label="Campaign notices">
      {urgent && <div role="alert">{fixtureClock.notice} <button onClick={() => setUrgent(false)}>Dismiss urgent banner</button></div>}
      {blocked && <p>{fixtureClock.blocker} <button onClick={() => setBlocked(false)}>Record fixture decision</button></p>}
      {phase === "Suspended" && <p>Technical suspension. Acknowledge fixture recovery before explicitly resuming.</p>}
      {noticesOpen && <p>{noticeRecorded ? fixtureClock.notice : "No notices recorded."}</p>}
    </section>}
    <main className={`${styles.columns} ${expanded ? styles.expanded : ""}`}>
      <OperationalMap hour={hour} selection={selection} onSelect={setSelection} onAttach={attach}
        visibleIllustrations={illustrationIDs} dismissIllustration={(id) => setDismissed((current) => [...current, id])} />
      <section className={styles.side} aria-label="Headquarters desk">
        <div className={styles.deskHeader}>
          <div role="tablist" aria-label="Headquarters activities" className={styles.actions}>
            {tabs.map((name, index) => <button key={name} role="tab" id={`tab-${name}`} aria-selected={name === tab}
              aria-controls={`desk-${name}`} tabIndex={name === tab ? 0 : -1} onClick={() => setTab(name)}
              onKeyDown={(event) => {
                const direction = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : 0;
                if (!direction) return;
                event.preventDefault();
                const next = tabs[(index + direction + tabs.length) % tabs.length];
                setTab(next);
                document.getElementById(`tab-${next}`)?.focus();
              }}>{name}</button>)}
          </div>
          <button aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>{expanded ? "Reduce panel" : "Expand panel"}</button>
        </div>
        <div role="tabpanel" aria-labelledby="tab-Staff" id="desk-Staff" hidden={tab !== "Staff"} className={styles.deskContent}>
          <div className={styles.actions}>
            <button aria-expanded={historyOpen} onClick={() => setHistoryOpen(!historyOpen)}>Conversation history</button>
            {conversation ? <>
              <button onClick={() => endConversation(false)}>End conversation</button>
              <button onClick={() => endConversation(true)}>Replace conversation</button>
            </> : <button onClick={() => setConversation({ id: nextID.current++, messages: [] })}>Start conversation</button>}
          </div>
          {historyOpen && <section aria-label="Read-only conversation history">
            <label>Search history <input value={historyQuery} onChange={(event) => setHistoryQuery(event.target.value)} /></label>
            {history.filter((item) => item.messages.some((message) => message.text.toLowerCase().includes(historyQuery.toLowerCase())))
              .map((item) => <details key={item.id}><summary>Ended consultation {item.id || "· 07:00"}</summary>
                {item.messages.map((message, index) => <div key={index}>{showMessage(message, true)}</div>)}
              </details>)}
          </section>}
          {conversation && <>
            <div aria-label="Active transcript" aria-live="polite">
              {conversation.messages.map((message, index) => <div key={index}>{showMessage(message, false)}</div>)}
              {pending && <p role="status">Chief of staff is working.</p>}
            </div>
            <form onSubmit={(event) => { event.preventDefault(); send(); }} className={styles.composer}>
              <label>Message to staff <textarea rows={4} value={composer} onChange={(event) => setComposer(event.target.value)} /></label>
              <div className={styles.actions}>{references.map((reference) => <button key={referenceKey(reference)} type="button"
                onClick={() => setReferences((current) => current.filter((item) => referenceKey(item) !== referenceKey(reference)))}>
                Remove {referenceLabel(reference, records)}
              </button>)}</div>
              <button disabled={!!pending || !composer.trim()}>Send message</button>
              {pending && <button type="button" onClick={() => finish(pending)}>Complete fixture reply</button>}
            </form>
          </>}
          {retiredPending && <button onClick={() => {
            finish(retiredPending);
            setRetiredPending(null);
          }}>Deliver late fixture reply</button>}
        </div>
        <div role="tabpanel" aria-labelledby="tab-Correspondence" id="desk-Correspondence" hidden={tab !== "Correspondence"} className={styles.deskContent}>
          <Correspondence records={records} selected={selectedDispatch} onSelect={setSelectedDispatch}
            onUpdate={(record) => setRecords((current) => current.map((item) => item.id === record.id ? record : item))}
            onCompose={compose} />
        </div>
        <div role="tabpanel" aria-labelledby="tab-Responsibilities" id="desk-Responsibilities" hidden={tab !== "Responsibilities"} className={styles.deskContent}>
          {duties.map((duty) => <article className={styles.message} key={duty.instruction}>
            <h2>{duty.status} · Deadline {hourLabel(duty.deadline)}</h2>
            <p>Original instruction · {duty.instruction}</p>
            <p>Staff interpretation · {duty.interpretation}</p>
          </article>)}
        </div>
      </section>
    </main>
  </div>;
}
