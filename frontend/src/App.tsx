import { useState } from "react";
import styles from "./App.module.css";

type Bulletin = { text: string } | { failed: true };

export function App({ loadBulletin }: { loadBulletin: () => string }) {
  const [notes, setNotes] = useState("");
  const [showBulletin, setShowBulletin] = useState(false);
  const [bulletin, setBulletin] = useState<Bulletin>();

  function refreshBulletin() {
    try {
      setBulletin({ text: loadBulletin() });
    } catch {
      setBulletin({ failed: true });
    }
  }

  function toggleView() {
    if (!showBulletin && !bulletin) refreshBulletin();
    setShowBulletin(!showBulletin);
  }

  return (
    <main className={styles.workspace}>
      <h1>Eagle in the Fog</h1>
      <button type="button" onClick={toggleView}>
        {showBulletin ? "Show field notes" : "Show Bellere bulletin"}
      </button>
      {showBulletin ? (
        <section aria-labelledby="bulletin-title">
          <h2 id="bulletin-title">Bellere bulletin</h2>
          {bulletin && ("text" in bulletin ? <p>{bulletin.text}</p> : (
            <>
              <p role="alert">The bulletin could not be loaded.</p>
              <button type="button" onClick={refreshBulletin}>Retry</button>
            </>
          ))}
        </section>
      ) : (
        <div className={styles.editor}>
          <label htmlFor="notes">Field notes</label>
          <textarea id="notes" rows={6} value={notes}
            onChange={(event) => setNotes(event.currentTarget.value)} />
        </div>
      )}
    </main>
  );
}
