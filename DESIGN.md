# Design System

## Philosophy

The interface should feel like **scientific tooling rather than conventional SaaS**.

The visual language combines:

- Scientific visualization
- Unix / terminal tooling
- Technical documentation
- Editorial minimalism
- Restrained cyberpunk aesthetics

The core principle is:

> **The interface should visually behave like the software it describes.**

---

## Color

| Token | Value | Purpose |
|-------|-------|---------|
| `--bg` | `#14161C` | Primary background |
| `--surface` | `#1C1F28` | Elevated surface |
| `--surface-2` | `#232732` | Secondary surface |
| `--text` | `#ECE8DE` | Primary text |
| `--text-dim` | `#9A9CAA` | Secondary text |
| `--line` | `#2C3040` | Borders and dividers |
| `--hot` | `#E38B4A` | Unsettled / active state |
| `--cool` | `#4FC7B0` | Stable / successful state |

### Semantic Usage

**Hot (orange):** unsettled states, activity, pending, energy, attention, initial states, stage indicators.

**Cool (teal):** stable states, success, convergence, active links, positive states, confirmed information.

---

## Typography

Two typefaces:

- **IBM Plex Sans** — body text, descriptions, long-form content
- **IBM Plex Mono** — headings, labels, navigation, buttons, numbers, technical identifiers, status, code

### Tokens

```css
--font-sans: 'IBM Plex Sans', sans-serif;
--font-mono: 'IBM Plex Mono', monospace;
```

| Style | Font | Size | Line-height |
|-------|------|------|-------------|
| Body | Sans | 17px | 1.6 |
| Lead | Sans | 22px | 1.5 |
| Small | Sans | 14px | 1.5 |
| Metadata | Mono | 12px | — |
| Heading | Mono | varies | — |

---

## Layout

- **Standard content:** 720px (documentation, reading-heavy)
- **Wide content:** 920px (hero, visualizations, grids)
- **Mobile gutter:** 24px

---

## Spacing Scale

```
8px   12px   16px   20px   24px   28px   40px   48px   56px   64px   96px
```

---

## Shape

- Corner radii: 3-4px
- Prefer borders over shadows
- Elevation via background changes, not drop shadows

---

## Components

### Eyebrow

Section introducer with gradient line:

```
────────  SECTION NAME
```

### Buttons

Compact, monospace, 13px/22px padding, 3px radius.

- **Primary:** bg=text, color=bg
- **Ghost:** transparent, border on hover → cool

### Panel

Technical instrument feel:

```css
background: rgba(20, 22, 28, 0.72);
backdrop-filter: blur(6px);
border: 1px solid var(--line);
border-radius: 4px;
```

### Grids

Continuous matrix with gap:1px + background:var(--line):

```css
.grid {
  display: grid;
  gap: 1px;
  background: var(--line);
  border: 1px solid var(--line);
}
.grid-item { background: var(--bg); }
```

### Stages (Sequential)

```
01   Write
     Description

02   Settle
     Description
```

Number color: `--hot`.

### Comparison

Two columns, product side uses `--surface` + `--cool` accents.

---

## Visualization

- Small points, thin lines, low-opacity contours
- Orange = unsettled/moving, Teal = settled/converged
- Respect `prefers-reduced-motion`
- Scientific instrument aesthetic

---

## Motion

- Default duration: 150ms
- Subtle, physically motivated
- No decorative animation

---

## Responsive

At ~640px, collapse multi-column to single column.

---

## Identity

```
TECHNICAL + SCIENTIFIC + LOCAL + RESTRAINED + SEMANTIC
```

Core relationship:

```
HOT (unsettled) ────── searching ──────→ COOL (stable)
    energy                                    recall
    activity                                  success
```
