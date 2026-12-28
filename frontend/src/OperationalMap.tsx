import { select } from "d3-selection";
import { zoom, zoomIdentity, type ZoomBehavior } from "d3-zoom";
import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import { hourLabel, illustrations, intelligence, places, routes, type Reference } from "./fixtures";
import styles from "./App.module.css";

const width = 800;
const height = 465;
const mapHexes = Array.from({ length: 17 * 10 }, (_, index) => {
  const x = (index % 17) * 48 + (Math.floor(index / 17) % 2) * 24;
  const y = Math.floor(index / 17) * 48;
  return `M${x - 24} ${y} l12 -24 h24 l12 24 -12 24 h-24 Z`;
});

type Props = {
  hour: number;
  selection: Reference | null;
  onSelect: (reference: Reference) => void;
  onAttach: (reference: Reference) => void;
  visibleIllustrations: string[];
  dismissIllustration: (id: string) => void;
};

export function OperationalMap({ hour, selection, onSelect, onAttach, visibleIllustrations, dismissIllustration }: Props) {
  const svg = useRef<SVGSVGElement>(null);
  const viewport = useRef<SVGGElement>(null);
  const behavior = useRef<ZoomBehavior<SVGSVGElement, unknown> | null>(null);
  const [query, setQuery] = useState("");
  const [hexes, setHexes] = useState(false);
  const [from, setFrom] = useState<string>(places[0].id);
  const [to, setTo] = useState<string>(places[1].id);
  const searchResults = places.filter(({ name }) => name.toLowerCase().includes(query.trim().toLowerCase()));
  const route = routes.find((r) => (r.from === from && r.to === to) || (r.to === from && r.from === to));
  const evidence = intelligence.find(({ id }) => selection?.kind === "evidence" && selection.id === id);
  const place = places.find(({ id }) => selection?.kind === "place" && selection.id === id);

  useEffect(() => {
    if (!svg.current || !viewport.current) return;
    const element = select(svg.current);
    const layer = viewport.current;
    const zoomBehavior = zoom<SVGSVGElement, unknown>()
      .extent([[0, 0], [width, height]])
      .scaleExtent([0.75, 4])
      .on("zoom", (event) => layer.setAttribute("transform", event.transform.toString()));
    behavior.current = zoomBehavior;
    element.call(zoomBehavior);
    return () => {
      element.on(".zoom", null);
      behavior.current = null;
    };
  }, []);

  useEffect(() => {
    const target = evidence ?? place;
    if (!target || !svg.current || !behavior.current) return;
    const scale = 1.35;
    select(svg.current).call(behavior.current.transform,
      zoomIdentity.translate(width / 2 - target.x * scale, height / 2 - target.y * scale).scale(scale));
  }, [evidence, place]);

  function scale(factor: number) {
    if (svg.current && behavior.current) select(svg.current).call(behavior.current.scaleBy, factor);
  }

  function pan(x: number, y: number) {
    if (svg.current && behavior.current) select(svg.current).call(behavior.current.translateBy, x, y);
  }

  function selectWithKey(event: KeyboardEvent<SVGGElement>, reference: Reference) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onSelect(reference);
    }
  }

  return <section className={styles.mapPanel} aria-label="Operational map">
    <div className={styles.mapTools}>
      <form onSubmit={(event) => {
        event.preventDefault();
        const result = searchResults[0];
        if (result) onSelect({ kind: "place", id: result.id });
      }}>
        <label>Find a place <input list="ghq-place-options" value={query} onChange={(event) => setQuery(event.target.value)} /></label>
        <datalist id="ghq-place-options">{searchResults.map(({ id, name }) => <option key={id} value={name} />)}</datalist>
        <button type="submit" disabled={!searchResults.length}>Locate</button>
      </form>
      <label><input type="checkbox" checked={hexes} onChange={(event) => setHexes(event.target.checked)} /> Hex grid</label>
      <button aria-label="Zoom in" onClick={() => scale(1.25)}>+</button>
      <button aria-label="Zoom out" onClick={() => scale(0.8)}>−</button>
    </div>
    <svg ref={svg} viewBox={`0 0 ${width} ${height}`} className={styles.map} tabIndex={0}
      aria-label="Schematic map. Arrow keys pan and plus or minus zoom."
      onKeyDown={(event) => {
        if (event.target !== event.currentTarget) return;
        const offsets: Record<string, [number, number]> = {
          ArrowLeft: [28, 0], ArrowRight: [-28, 0], ArrowUp: [0, 28], ArrowDown: [0, -28],
        };
        if (offsets[event.key]) pan(...offsets[event.key]);
        else if (event.key === "+" || event.key === "=") scale(1.25);
        else if (event.key === "-") scale(0.8);
        else return;
        event.preventDefault();
      }}>
      <g ref={viewport} data-testid="map-viewport">
        <g aria-label="Geography">
          <rect x="-800" y="-500" width="2400" height="1465" fill="#e9e5ce" />
          <path d="M0 68 Q130 0 259 110 T440 127 Q255 194 0 157 Z M522 310 Q682 251 800 320 V465 H551 Z" fill="#cbd2aa" />
          <path d="M422 -40 Q341 98 422 222 T377 502" fill="none" stroke="#719aab" strokeWidth="13" />
          <path d="M0 368 Q161 408 322 356 T800 385 M35 44 Q168 15 232 53" fill="none" stroke="#b2a783" />
          <text x="354" y="125" className={styles.river}>Rivière d’Aube</text>
        </g>
        {hexes && <g aria-label="Hex grid" fill="none" stroke="#887d6570">{mapHexes.map((path) => <path key={path} d={path} />)}</g>}
        <g aria-label="Roads and locations">
          {routes.slice(0, 2).map((item) => <path key={item.path} d={item.path} stroke="#936c43" strokeWidth="4" fill="none" />)}
          {route && <path d={route.path} stroke="#d39747" strokeWidth="8" strokeOpacity=".7" fill="none" />}
          {places.map((item) => <g key={item.id} role="button" tabIndex={0} aria-label={item.name}
            aria-pressed={place?.id === item.id}
            onClick={() => onSelect({ kind: "place", id: item.id })}
            onKeyDown={(event) => selectWithKey(event, { kind: "place", id: item.id })}>
            <circle cx={item.x} cy={item.y} r="11" fill="transparent" />
            <circle cx={item.x} cy={item.y} r="5" fill="#423526" />
            <text x={item.x + 10} y={item.y - 9} className={styles.placeName}>{item.name}</text>
          </g>)}
        </g>
        <g aria-label="Permitted headquarters information">
          <rect x="135" y="325" width="29" height="19" rx="2" fill="#263e38" />
          <text x="140" y="339" fill="#fff" fontSize="11">HQ</text>
          <text x="131" y="360" className={styles.placeName}>Stationary</text>
        </g>
        <g aria-label="Persistent intelligence">
          {intelligence.map((item) => <g key={item.id} role="button" tabIndex={0} aria-label={`Map marker · ${item.source}`}
            aria-pressed={item.id === evidence?.id}
            opacity={item.described !== null && hour - item.described >= 4 ? 0.55 : 1}
            onClick={() => onSelect({ kind: "evidence", id: item.id })}
            onKeyDown={(event) => selectWithKey(event, { kind: "evidence", id: item.id })}>
            <circle cx={item.x} cy={item.y} r={item.kind === "Observation" ? 6 : 15}
              fill={evidence?.id === item.id ? "#c96e5770" : "#b24d3835"} stroke="#983e30"
              strokeDasharray={item.kind === "Observation" ? undefined : "4 3"} />
            <text x={item.x} y={item.y + 4} textAnchor="middle" fill="#562b23" fontSize="11">{item.kind[0]}</text>
          </g>)}
        </g>
        <g aria-label="Temporary illustrations">
          {illustrations.filter((item) => visibleIllustrations.includes(item.id)).map((item) => <path
            key={item.id} aria-label={item.label} d={item.path}
            stroke="#5b538f" strokeWidth="3" strokeDasharray="7 5" fill="none" />)}
        </g>
      </g>
      <g aria-label="Map orientation and schematic scale" className={styles.mapKey}>
        <text x="35" y="42">↑ N</text><path d="M32 415 v8 h80 v-8" /><text x="32" y="441">Schematic scale</text>
      </g>
    </svg>
    <div className={styles.mapTools}>
      <label>Route from <select value={from} onChange={(event) => setFrom(event.target.value)}>{places.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
      <label>to <select aria-label="Route to" value={to} onChange={(event) => setTo(event.target.value)}>{places.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
      <output>{route ? `${route.km} km by road${route.km === 32 ? " via Bellere Bridge" : ""}` : "Same location · 0 km"}</output>
    </div>
    <div className={styles.intel}>
      <nav aria-label="Intelligence evidence">
        {intelligence.map((item) => <button key={item.id} aria-pressed={item.id === evidence?.id}
          onClick={() => onSelect({ kind: "evidence", id: item.id })}>{item.kind} · {item.source}</button>)}
      </nav>
      {evidence && <article>
        <strong>{evidence.kind} · {evidence.source}</strong>
        <p>{evidence.text}</p>
        <small>{places.find((item) => item.id === evidence.place)?.name} · {evidence.uncertainty} · Described {evidence.described === null ? "at unknown time" : `at ${hourLabel(evidence.described)} (${hour - evidence.described} h old)`} · Received {hourLabel(evidence.received)}</small>
      </article>}
      {place && <p>Selected place · <strong>{place.name}</strong></p>}
      {(place || evidence) && selection && <button onClick={() => onAttach(selection)}>Attach to staff message</button>}
      {illustrations.filter(({ id }) => visibleIllustrations.includes(id)).map(({ id, label, expires }) =>
        <button key={id} onClick={() => dismissIllustration(id)}>Dismiss {label}{expires === null ? "" : ` (expires ${hourLabel(expires)})`}</button>)}
    </div>
  </section>;
}
