---
name: freehire
description: A job search drawn like a technical sheet — drafting-paper canvas, ink hairlines, square corners, and one signal-orange voice for the action that matters (the roockio brand).
colors:
  background: "#ece8dd"
  foreground: "#14161b"
  card: "#f5f2ea"
  card-foreground: "#14161b"
  popover: "#f5f2ea"
  popover-foreground: "#14161b"
  primary: "#14161b"
  primary-foreground: "#f5f2ea"
  secondary: "#e2ddcf"
  secondary-foreground: "#14161b"
  muted: "#e2ddcf"
  muted-foreground: "#4a4c52"
  accent: "#dad4c4"
  accent-foreground: "#14161b"
  border: "#c9c4b6"
  input: "#7c796f"
  ring: "#e8480f"
  brand: "#e8480f"
  brand-foreground: "#14161b"
  brand-strong: "#a02805"
  brand-muted: "#f7d8c8"
  brand-ring: "#14161b"
  destructive: "oklch(0.577 0.245 27.325)"
  destructive-foreground: "oklch(0.985 0 0)"
  destructive-strong: "oklch(0.52 0.22 27.325)"
  warning: "oklch(0.769 0.188 70.08)"
  warning-foreground: "oklch(0.279 0.077 45.635)"
  warning-strong: "oklch(0.555 0.163 48.998)"
  warning-muted: "oklch(0.962 0.059 95.617)"
  success: "oklch(0.62 0.15 155)"
  success-foreground: "oklch(0.25 0.06 155)"
  success-strong: "oklch(0.48 0.13 155)"
  success-muted: "oklch(0.95 0.05 155)"
  chart-1: "#2a78d6"
  chart-2: "#eb6834"
  chart-3: "#1baf7a"
  chart-4: "#eda100"
  chart-5: "#e87ba4"
typography:
  display:
    fontFamily: "Instrument Serif, Times New Roman, Georgia, serif"
    fontSize: "3.75rem"
    fontWeight: 400
    lineHeight: 1.25
  headline:
    fontFamily: "Instrument Serif, Times New Roman, Georgia, serif"
    fontSize: "1.5rem"
    fontWeight: 400
    lineHeight: 1.25
  section:
    fontFamily: "Hanken Grotesk, ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif"
    fontSize: "1.25rem"
    fontWeight: 600
    lineHeight: 1.25
  card-title:
    fontFamily: "Hanken Grotesk, ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.25
  body:
    fontFamily: "Hanken Grotesk, ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  body-sm:
    fontFamily: "Hanken Grotesk, ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
  label:
    fontFamily: "JetBrains Mono, ui-monospace, Cascadia Mono, Consolas, monospace"
    fontSize: "0.75rem"
    fontWeight: 500
    lineHeight: 1.5
  mono:
    fontFamily: "JetBrains Mono, ui-monospace, Cascadia Mono, Consolas, monospace"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.5
rounded:
  sm: "0px"
  md: "0px"
  lg: "0px"
  xl: "0px"
  full: "9999px"
spacing:
  "1": "4px"
  "2": "8px"
  "3": "12px"
  "4": "16px"
  "5": "20px"
  "6": "24px"
  "8": "32px"
  "10": "40px"
  "12": "48px"
  "16": "64px"
  "20": "80px"
  "24": "96px"
components:
  button-primary:
    backgroundColor: "{colors.brand}"
    textColor: "{colors.brand-foreground}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-cta:
    backgroundColor: "{colors.brand}"
    textColor: "{colors.brand-foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "0 24px"
    height: "44px"
  button-secondary:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-secondary-hover:
    backgroundColor: "{colors.accent}"
  button-outline:
    backgroundColor: "{colors.background}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-ghost:
    textColor: "{colors.foreground}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  button-ghost-hover:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent-foreground}"
  button-destructive:
    backgroundColor: "{colors.destructive}"
    textColor: "{colors.destructive-foreground}"
    rounded: "{rounded.md}"
    padding: "0 16px"
    height: "36px"
  input:
    textColor: "{colors.foreground}"
    typography: "{typography.body}"
    rounded: "{rounded.lg}"
    padding: "0 12px"
    height: "36px"
  card:
    backgroundColor: "{colors.card}"
    textColor: "{colors.card-foreground}"
    rounded: "{rounded.lg}"
  badge:
    backgroundColor: "{colors.secondary}"
    textColor: "{colors.secondary-foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  badge-brand:
    backgroundColor: "{colors.brand-muted}"
    textColor: "{colors.brand-strong}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    padding: "2px 8px"
  chip:
    backgroundColor: "{colors.muted}"
    textColor: "{colors.foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "2px 10px"
  chip-brand:
    backgroundColor: "{colors.brand-muted}"
    textColor: "{colors.brand-strong}"
    typography: "{typography.label}"
    rounded: "{rounded.full}"
    padding: "2px 10px"
  alert:
    typography: "{typography.body-sm}"
    rounded: "{rounded.lg}"
    padding: "16px"
---

# Design System: freehire

> **This file is a summary, not the source of truth.** Token values come from
> `design-system/tokens/*.tokens.json` (compiled to `design-system/dist/`), and component
> styles come from the primitives in `design-system/src/*.svelte`. When they disagree with
> this file, they win — fix this file in the same change. The frontmatter mirrors the
> **light** theme; dark overrides live under `.dark` (see Colors).

## Overview

**Creative North Star: "The Drafting Sheet"** — the roockio brand (https://www.roockio.io/).

freehire is drawn like a technical sheet from an architect's practice: warm drafting paper,
ink hairlines, square corners, mono capitals for labels, and a condensed serif for the
titles. It is still a tool people use for long sessions — scanning hundreds of listings,
tracking applications — so the drawing stays behind the work: the grid lives in heroes, not
behind lists, and body text is a plain grotesque.

Colour is scarce and therefore meaningful. Paper and ink carry almost everything; roockio's
signal orange (`brand`) marks the action that moves the user forward, rust (`brand-strong`)
is its readable text tone and the italic accent of a display headline, and the status
colours (`success`, `warning`, `destructive`) appear only when they carry a state.

**Key Characteristics:**
- Paper and ink, high-contrast, information-dense; light and dark themes with identical structure.
- One brand voice: signal orange for the primary action, rust for brand text and the headline accent.
- Square corners, ink hairlines, hard unblurred offset shadows — no soft elevation.
- Three faces, each with one job: serif titles, grotesque body, mono labels and figures.
- Every value comes from a token; WCAG contrast is measured, not assumed.

## Colors

Warm paper neutrals, one orange accent with a rust text tone, and a small, semantic status
palette. Values are hex except the status families (OKLCH). Each status colour comes as four
roles: the **fill**, the **-foreground** text on that fill, the **-strong** tone for text and
borders on the page, and the **-muted** soft tint behind `-strong` text.

### Primary
- **Signal Orange** (`brand`, #e8480f): the fill of the primary and CTA buttons, the active-tab
  marker, the focus ring (`ring`, 3.2:1 on the paper). Text on it is **ink** (4.6:1) — never
  white, which measures 2.9:1.
- **Rust** (`brand-strong`, #a02805): brand-coloured text and links, the italic second line of a
  display headline, and the sheet numbers in the header nav. 6.1:1 on the paper.
- **Orange Wash** (`brand-muted`, #f7d8c8): soft tint behind rust text in brand badges and chips.
- **Ink Edge** (`brand-ring`, #14161b): the outline on brand surfaces — roockio's orange buttons
  carry an ink border.

### Neutral
- **Drafting Paper** (`background`, #ece8dd): the single page fill.
- **Sheet** (`card`, `popover`, #f5f2ea): a lighter sheet of the same paper for cards and popovers.
- **Ink** (`foreground`, `primary`, #14161b): body text and the high-contrast neutral fill.
- **Graphite** (`muted-foreground`, #4a4c52): captions, placeholders, labels. 7.0:1 on the paper.
- **Tracing** (`secondary`, `muted`, #e2ddcf) and **Smudge** (`accent`, #dad4c4): quiet fills and
  hover states.
- **Hairline** (`border`, #c9c4b6): dividers and container edges.
- **Field Edge** (`input`, #7c796f): input borders — 3.6:1 on the paper, so an empty field reads
  as a control (WCAG 1.4.11).

### Status
- **Destructive** (oklch(0.577 0.245 27.325)) / **destructive-strong**: irreversible actions,
  errors, "missing" badges.
- **Warning** (oklch(0.769 0.188 70.08)) with `-strong` / `-muted`: something needs attention.
- **Success** (oklch(0.62 0.15 155)) with `-strong` / `-muted`: a gain, a pass, a connected state.

### Charts
`chart-1` … `chart-5` (blue, orange, aqua, yellow, magenta) are categorical slots used **in
fixed order, never cycled**. They are validated as a set for colour-vision deficiency. On light,
slots 3–5 fall under 3:1, so a chart that uses them also carries a legend and a table of its
figures.

### Dark theme
`.dark` on `<html>` overrides only the colour tokens (`design-system/dist/tokens-dark.css`): the
sheet turns to ink — background #14161b, cards #1b1d23, text in paper #ece8dd, hairlines in paper
at 12% — and the orange lifts to #ff6a2b (the orange roockio uses on dark) with ink text on it
(6.3:1). Shadows are drawn in `var(--foreground)`, so on dark they become paper-coloured.

### Named Rules
**The One Voice Rule.** Signal orange is for the action that moves the user forward and for
small brand tints. It is not decoration and not a section background. Rust is the one brand
colour allowed in a heading, and only as the italic accent of a display headline.

**The Ink-on-Orange Rule.** Text and icons on the orange fill are ink. White on orange fails
contrast in light mode.

**The Four Roles Rule.** Text on a status fill uses `-foreground`; status text on the page or
on a tint uses `-strong`. Never put the fill colour itself on the page as text.

## Typography

**Display Font:** Instrument Serif (`font-display`), regular and italic only.
**Body Font:** Hanken Grotesk (`font-sans`), variable.
**Mono Font:** JetBrains Mono (`font-mono`), variable.

All three are self-hosted from `@fontsource` packages imported in `design-system/src/theme.css`
— no third-party font host. Each declares `font-display: swap` and per-subset `unicode-range`,
so the system stack paints first and only the subsets a page uses are fetched.

**Character:** a condensed serif for titles gives the drawing its voice; the grotesque keeps
long reading calm; mono capitals, widely tracked, are the labels of a technical sheet.

### Hierarchy
- **Display** (Instrument Serif 400, 48px → 60px from `sm`, 1.0): the hero headline. Second line
  in rust italic.
- **Headline** (Instrument Serif 400, 24px+): page titles. Every `h1` is set in the display face
  by the base layer in `app.css`, with `font-synthesis: none` so a leftover `font-bold` renders
  the real weight instead of a fake bold.
- **Section** (Hanken Grotesk 600, 20px, 1.25): section headings. Opt into the serif with
  `font-display` where a section is a page-level statement.
- **Card title** (Hanken Grotesk 600, 18px, 1.25): card titles.
- **Body** (Hanken Grotesk 400, 16px, 1.5): body text; 1.75 line-height for long-form reading.
- **Body small** (Hanken Grotesk 400, 14px, 1.5): secondary text, buttons, and input text from `sm` up.
- **Label** (JetBrains Mono, 12px, uppercase, `tracking-widest`): section labels (`SectionLabel`),
  eyebrows, the header nav, the CTA. The markup stays sentence case — `uppercase` is presentation.
- **Figures** (JetBrains Mono, `tabular-nums`): counts and statistics.

### Named Rules
**The One Job Rule.** Serif for titles, grotesque for reading, mono for labels and figures.
Never serif for body, buttons or data; never mono for running text.

**The 16px Field Rule.** Inputs are 16px below `sm` and 14px above it, set once in `app.css`.
Mobile Safari zooms into any focused field under 16px.

## Layout

A 4px spacing scale (`--spacing-1` … `--spacing-24`): 4px icon gaps, 8–12px compact padding,
16px base padding inside cards and inputs, 24px between sections, 32px between stacked cards,
48px between page sections, 96px for hero spacing. Mobile-first with Tailwind's breakpoints;
the main responsive switch is at `sm`. Scrolling strips (tab bars, board columns) scroll
horizontally with the scrollbar hidden. Bars pinned to the bottom edge use `pb-safe` /
`pt-safe` to clear the home indicator and status bar.

**The drafting grid.** Landing heroes opt into `dot-grid` (`app.css`): a major ink line every
120px over a minor one every 24px, at 14% opacity, faded out by a radial mask so it frames the
copy without crossing it. It is drawn in `var(--foreground)`, so it flips with the theme. It
never sits behind lists or forms.

## Elevation & Depth

Flat. Depth comes from an ink hairline and the lighter sheet of a card over the paper. Where
something does rise, it casts roockio's hard, unblurred offset shadow in the ink colour.

### Shadow Vocabulary
- **sm** (none): cards, dropdown triggers. The border carries it.
- **md** (`3px 3px 0 var(--foreground)`): popovers, menus, tooltips.
- **lg** (`6px 6px 0 var(--foreground)`): the CTA button, the hero search box, dialogs.
- **xl** (`8px 8px 0 var(--foreground)`): overlays and toasts.

Stacking uses the z-index tokens: dropdown 1000, sticky 1100, modal 1200, popover 1300,
toast 1400. Motion: 150ms for hover and focus, 250ms for colour and opacity, 400ms for a dialog
or panel opening; `ease-in-out` by default.

## Shapes

Square. Every radius token is 0, and `theme.css` maps Tailwind's unnamed steps (`rounded-xs`,
`rounded-2xl` … `rounded-4xl`) to the same base, so a stray soft corner squares off too.
`rounded-full` is the one exception: avatars, status dots, toggles and chips stay round.
Borders are 1px hairlines; the one 2px stroke is the active-tab underline.

## Components

App code imports every primitive from `#lib/ui`, never from `freehire-design-system` directly.

### Buttons
- **Shape:** square; 14px medium label; heights 32 / 36 / 44px (`sm` / `md` / `lg`), 32px square
  icon button.
- **Secondary (default):** sheet fill with a hairline border; hover fills with `accent`. The one
  look for every non-primary action.
- **Primary:** orange fill, ink text, ink border; hover drops to 90% opacity.
- **CTA:** roockio's signature button — orange fill, ink border, mono capitals, and a hard 6px ink
  shadow it presses into on hover (and fully on click). **One per view**: create the account,
  show the results, pay, apply.
- **Outline / Ghost:** for tertiary actions and toolbars; hover fills with `accent`.
- **Destructive:** red fill, only for an irreversible action (account deletion). A reversible
  remove is a ghost button with destructive text.
- **Focus:** 2px `ring` (orange) with a 2px offset in the page colour. Disabled is 50% opacity.

### Badges and Chips
- **Badge:** square, 12px medium. `secondary` (tracing fill), `outline`, `brand` (orange wash
  with rust text), `missing` (faint destructive tint).
- **Chip:** fully round, 12px medium. `default`, `primary`, `secondary`, `brand`, `destructive`.

### Cards / Containers
- Square, sheet `card` fill, hairline `border`, flat. Padding comes from the call site,
  typically 16px.
- **Alert:** square, bordered, 16px padding, icon beside the text.

### Inputs / Fields
- 36px high, square, `input`-coloured border, transparent fill (`input / 30%` in dark), 12px
  horizontal padding, muted placeholder. Text is 16px below `sm` and 14px from `sm` up, set
  globally in `app.css`; don't add a `text-sm` to an input.
- **Focus:** the border turns `ring` and a 2px ring appears. Wrap a control in `FormField` for its
  label, description, error and ARIA wiring.

### Navigation
- **Header nav:** mono capitals with a rust two-digit sheet number (`01 JOBS`), the number
  `aria-hidden` so the accessible name stays the label.
- **TabStrip:** a row of 14px medium labels over a hairline; the active tab gets a 2px orange
  underline and `foreground` text, inactive tabs are `muted-foreground`. Scrolls horizontally on
  narrow screens. **Breadcrumbs** and **Pager** cover hierarchy and paging.

### Dialogs
- **Dialog** is a centred modal: `title` and `description` form the header, children the body,
  the action row is the last child. `ConfirmDialog` and `NoticeDialog` cover the common cases.
- There is no Sheet primitive yet: the job drawer, filter modal and cookie banner are hand-built.

### Icons
One icon set: `@lucide/svelte`, usually at 16px (`size-4`). Inline SVG only for a brand mark
or a chart.

## Do's and Don'ts

### Do:
- **Do** use a semantic token (`bg-brand`, `text-muted-foreground`, `border-border`) for every
  colour, radius and spacing value, so the dark theme and future changes reach it.
- **Do** reach for an existing primitive from `#lib/ui` before building markup by hand.
- **Do** put ink text on the orange fill, and use `-strong` for status text on the page and
  `-foreground` for text on a status fill.
- **Do** keep one CTA per view and make every other action `secondary`, `outline` or `ghost`.
- **Do** keep each face to its job: `font-display` for titles, `font-sans` for reading,
  `font-mono` for labels and figures.
- **Do** check new or moved primitives visually (Storybook, `pnpm storybook`): Tailwind drops
  unknown classes without failing the build.
- **Do** give charts a legend and a data table when they use chart slots 3–5.

### Don't:
- **Don't** use Tailwind's own palette (`text-amber-600`, `bg-blue-500`), colour literals
  (`#fff`, `rgb()`), or arbitrary values (`p-[13px]`) — `pnpm check:tokens` holds `web/src` to
  a per-file baseline and the package to zero.
- **Don't** use orange as decoration or a background panel; rust is the only brand colour in a
  heading, and only as the italic accent of a display headline.
- **Don't** put white text on the orange fill.
- **Don't** add a fourth typeface, load a font from a third-party host, or ask Instrument Serif
  for a bold.
- **Don't** soften corners or blur shadows; elevation is a hard ink offset or nothing.
- **Don't** put the drafting grid behind lists, forms or long text.
- **Don't** use a filled destructive button for a reversible action.
- **Don't** set input text under 16px on mobile.
- **Don't** cycle chart colours or reorder the slots.
- **Don't** hand-edit `design-system/dist/`; edit `tokens/*.tokens.json` and run `pnpm build`.
