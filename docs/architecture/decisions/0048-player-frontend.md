# ADR-0048 — Browser application and operational map

Accepted 28 December 2026 · Amended 28 December 2026 · F1a.1–3 · ARCH-09, UX-01, UX-03–04

## Application

Build a desktop-first React single-page application with strict TypeScript, Vite, CSS Modules and CSS variables. Use browser APIs and React state initially. Defer additional routing, state management and comprehensive component libraries until needed. The map, conversation and correspondence need to update independently while preserving ongoing player work.

Target mouse and keyboard on current Chromium browsers, with Firefox compatibility where practical. Design for a minimum practical viewport around 1366 × 768. Defer dedicated mobile layouts, native clients and offline play.

## Packaging

Keep the frontend in its own repository directory with pinned dependencies and a committed lockfile. During development proxy player API requests through the Vite development server to GHQ. Build static assets before compiling GHQ and include them using Go's embed package. Bundle fonts, icons and other assets locally.

Serve the application and [player API](0049-player-api.md) from one origin through the [launcher tunnel](0027-service-access.md). This keeps compatible assets and backend code together in one GHQ executable without a production Node.js runtime or separate hosting.

## Map

Render SVG layers for geography, roads and named locations, permitted mechanical information, persistent intelligence, temporary illustrations and interaction controls. Follow [ADR-0038](0038-working-knowledge.md) for data ownership. React renders the elements. Attach D3 Zoom to a stable SVG element and give it exclusive control of the viewport transform. Use the same zoom behavior for programmatic navigation. Intelligence updates should preserve the viewport.

SVG supports selectable symbols and explanatory overlays. Measure performance at showcase scale before moving dense static layers to Canvas or a pre-rendered background. Use scenario-relative coordinates. PRE-01 and GEO-01–03 govern mechanical geometry. [ADR-0051](0051-command-workspace.md) and [ADR-0052](0052-operational-map.md) define workspace and map interactions. Defer detailed visual design to prototyping.
