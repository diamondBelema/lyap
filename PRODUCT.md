# Product

## Register

brand + product (dual — landing page and app are equally important surfaces)

## Platform

web (Go CLI with TUI + web UI modes, static landing page)

## Users

Developers and power users who work across multiple contexts — personal notes, project documentation, AI agent sessions — and need a unified memory layer that both humans and AI agents can read and write to. The primary user runs Lyap locally on their machine and accesses it from their phone on the same network. The secondary user is an AI agent (via MCP) that writes and recalls memories programmatically, with no UI interaction.

## Product Purpose

Lyap replaces scattered note-taking apps, markdown files, and AI agent memory silos with a single self-hosted vault where everything is a markdown file and recall is attention-based rather than folder-based. Notes settle into stable attractors in a Hopfield network — the retrieval mechanism is proven to converge, not drift. The goal is to make memory feel like a natural extension of thinking: write something, find it later when you need it, let unused notes fade without losing them.

## Positioning

Memory that converges, not just stores. The only memory layer where retrieval is mathematically guaranteed to settle on stable attractors rather than drift — and where your data is markdown files you own, not a database you rent.

## Brand Personality

Technical, scientific, local, restrained, semantic. The interface should feel like scientific tooling rather than conventional SaaS — precision, locality, trust, and technical depth without visual noise. The core visual relationship is hot (unsettled/energy) converging to cool (stable/recall): orange represents activity and uncertainty, teal represents stability and success.

## Anti-references

- Hosted memory services (Pinecone, Mem0, Zep) — black boxes you rent, opaque storage, per-call billing, migration lock-in
- Generic SaaS dashboards — card-heavy layouts, decorative gradients, corporate polish that communicates nothing
- AI tool aesthetics — glowing neon, particle effects for entertainment, rainbow gradients, excessive glassmorphism
- Note-taking apps with folder hierarchies (Notion, Obsidian's folder-first UX) — manual filing as the primary organization mechanism
- Enterprise memory tools — heavy shadows, large rounded cards, decorative icons without meaning

## Design Principles

1. **The interface should visually behave like the software it describes.** Hot-to-cool convergence is not just a color scheme — it's the product's core mechanic made visible.
2. **Markdown is the source of truth.** Everything the index does is disposable. The file on disk is canonical. The UI should make this feel like a feature, not a limitation.
3. **Recall over organization.** Tags and clusters are convenience layers, not the retrieval mechanism. The UI should surface recall results prominently, not bury them behind filing workflows.
4. **Local-first, always.** No cloud sync, no remote dependency, no account system. The app runs on your machine, the vault is your files, the network stays on your LAN.
5. **Technical restraint.** Use a small number of visual primitives repeatedly. Borders over shadows, typography over decoration, space over cards. Every visual element should communicate something or not exist.

## Accessibility & Inclusion

- WCAG AA contrast ratios for all text (4.5:1 body, 3:1 large text)
- Visible keyboard focus indicators (2px solid teal, 3px offset)
- `prefers-reduced-motion` respected — all animations have static fallbacks
- Semantic HTML throughout
- No information conveyed solely through color (hot/cool reinforces meaning, never carries it alone)
- Touch targets sized for mobile use (phone access is a first-class feature)
