---
name: Pocket CFO
colors:
  background: '#f3f6f6'
  surface: '#ffffff'
  on-surface: '#142124'
  surface-container: '#e9efef'
  on-surface-variant: '#4d6064'
  outline: '#72868a'
  outline-variant: '#d9e2e2'
  primary: '#0b6175'
  primary-hover: '#084d5e'
  primary-pressed: '#063c4a'
  on-primary: '#ffffff'
  primary-container: '#d9edf2'
  on-primary-container: '#0a4b5b'
  success: '#2c6a12'
  success-container: '#e6f2dd'
  error: '#b3261e'
  on-error: '#ffffff'
  error-container: '#fbe8e6'
  warning: '#815000'
  warning-container: '#faf0d9'
colors-dark:
  background: '#0f1719'
  surface: '#172124'
  on-surface: '#e8eff0'
  surface-container: '#212d31'
  on-surface-variant: '#9db0b4'
  outline: '#708689'
  outline-variant: '#2b383c'
  primary: '#74cbe0'
  primary-hover: '#8fd8ea'
  primary-pressed: '#a8e2f0'
  on-primary: '#06252d'
  primary-container: '#12343e'
  on-primary-container: '#9cdcec'
  success: '#93d36e'
  success-container: '#20301a'
  error: '#ff9088'
  on-error: '#2b0b0b'
  error-container: '#3d1e1b'
  warning: '#e9c46e'
  warning-container: '#342a18'
typography:
  page-title:
    fontFamily: system-ui
    fontSize: 1.625rem
    fontWeight: '700'
    lineHeight: 2rem
    letterSpacing: -0.01em
  panel-title:
    fontFamily: system-ui
    fontSize: 1.0625rem
    fontWeight: '700'
    lineHeight: 1.5rem
  section-label:
    fontFamily: system-ui
    fontSize: 0.8125rem
    fontWeight: '600'
    lineHeight: 1rem
    letterSpacing: 0.06em
    textTransform: uppercase
  body:
    fontFamily: system-ui
    fontSize: 1rem
    fontWeight: '400'
    lineHeight: 1.5rem
  figure:
    fontFamily: system-ui
    fontSize: 1rem
    fontWeight: '500'
    lineHeight: 1.5rem
    fontFeature: tabular-nums
  caption:
    fontFamily: system-ui
    fontSize: 0.75rem
    fontWeight: '400'
    lineHeight: 1rem
rounded:
  sm: 0.375rem
  md: 0.5rem
  lg: 0.875rem
  full: 999rem
spacing:
  unit: 0.25rem
  page-x: 1.25rem
  page-y: 2rem
  panel: 1.5rem
  stack: 1.75rem
---

# Design System: Pocket CFO

## 1. Visual Theme & Atmosphere

Pocket CFO is a private finance cockpit for a one-person company: the books,
invoices, hours and spending of a freelancer, read every day and edited rarely.
The look is **calm, quiet and precise**. Soft cool-grey canvas, white panels
with hairline borders, one confident petrol for action, and colour otherwise
reserved for meaning: green for money in, red for money out or danger, amber
for "look at this soon". Nothing decorates; every pixel either carries a figure
or helps you find one.

It is information-dense but never cramped: generous panel padding, a single
readable column on phones, and numbers that line up in tabular figures so a
column of amounts can be scanned like a ledger. Light and dark modes are equal
citizens and follow the system setting unless the user picks one.

## 2. Color Palette & Roles

### Primary Foundation
- **Cool Paper Grey** (`#f3f6f6` / dark `#0f1719`): page background.
- **Panel White** (`#ffffff` / dark `#172124`): cards, panels, dialogs.
- **Soft Well** (`#e9efef` / dark `#212d31`): hover rows, zebra stripes, input wells.
- **Hairline** (`#d9e2e2` / dark `#2b383c`): panel borders and dividers.

### Accent & Interactive
- **Petrol** (`#0b6175` / dark `#74cbe0`): primary buttons, links, focus
  rings, the active nav pill. The only saturated colour without a semantic meaning.
- **Deep Petrol** (`#0a4b5b`): text on petrol-tinted containers (issued badges).

### Typography & Text Hierarchy
- **Ink** (`#142124` / dark `#e8eff0`): body text and figures.
- **Slate Muted** (`#4d6064` / dark `#9db0b4`): labels, captions, secondary text.

### Functional States
- **Profit Green** (`#2c6a12` / dark `#93d36e`): income, positive net, success.
- **Loss Red** (`#b3261e` / dark `#ff9088`): expenses over plan, errors, destructive actions.
- **Amber Notice** (`#815000` on `#faf0d9` / dark `#e9c46e`): warnings, expiring keys, drafts that need attention.

Semantic colours appear as tinted containers with the full colour as text or border, never as
large solid fills.

### Contrast
Text has a contrast of at least 4.5:1 against what is behind it, large text, borders of controls
and the focus ring at least 3:1, in both modes. Text is never made lighter with opacity. Nothing
is shown by colour alone.

## 3. Typography Rules

### Hierarchy & Weights
- One family: the platform **system-ui** sans (no web-font download), which
  keeps the app instant and native on every device.
- Page titles 1.625rem bold; panel titles 1.0625rem bold; section labels 0.8125rem semibold,
  UPPERCASE with 0.06em tracking in Slate Muted; body 1rem regular; captions 0.75rem.
- **All figures use `font-variant-numeric: tabular-nums`**, right-aligned in
  tables, so decimals line up.

### Spacing Principles
- Body line height 1.5; titles tighter (1.2).
- Labels sit close above their content (0.375rem) and far from the previous block (1.5rem).

## 4. Component Stylings

### Buttons
- **Primary**: Petrol fill, white text, 0.5rem radius, 0.5rem × 1rem padding,
  at least 2.75rem tall, semibold. Hover and pressed have their own colours, 150ms transitions,
  visible 0.125rem focus ring offset by 0.125rem.
- **Secondary**: panel background, Outline border, ink text; hover fills Soft Well, pressed
  is darker with a thicker Slate Muted border.
- **Ghost**: no border, muted text, hover Soft Well.
- **Danger**: Loss Red text and border; hover and pressed stay tinted, pressed with a
  thicker border; solid red only inside a confirm step.
- **Provider buttons** (e.g. "Continue with GitHub"): full-width, ink fill
  (`#142124`, dark `#e8eff0` with dark text), provider mark on the left.

### Cards & Panels
- Panel White, 0.0625rem hairline border, **0.875rem radius**, 1.5rem padding, no shadow at
  rest. Panels stack with 1.75rem gaps. A panel title row holds the title left and
  quiet controls right.
- Text and controls without a panel start where the content of the panels starts, not at the
  panels' outer edge.

### Navigation
- A top bar on every page after the login: product name left, which leads to the start; initials
  (2rem circle, Deep Petrol on its container) and "Log out" right. It scrolls away with the page.
- **Log out** is a secondary button with icon and text. Below 37.5rem only the icon is shown, and
  the text comes as a tooltip: Panel White on Ink, 0.25rem corners.
- The menu is in the bar on wide screens: **pill links**, Slate Muted; the active one gets Soft
  Well background and Ink text. Below 37.5rem it is a bar at the bottom of the screen, where the
  active entry is Petrol with a line above it; no hamburger.
- The login page has no bar.
- Icons come from Lucide, in the colour of the text beside them.

### Inputs & Forms
- 0.5rem radius, 0.0625rem Outline border, transparent background, 0.625rem × 0.75rem padding,
  1rem text (avoids iOS zoom). Focus: Petrol border plus a 0.1875rem ring.
- The label is above the field in Slate Muted, a help text below it as a caption.
- Errors: Loss Red border, and Loss Red text below the field with a small exclamation icon. With the
  keyboard, a small gap separates the red border from the Petrol ring.
- Switched off: Soft Well, dashed Slate Muted border, muted text, as for buttons.

### Ledger rows (domain-specific)
- A three-column grid: label, plan/hours (muted), amount (tabular, right). Group
  headers are bold and collapsible; child rows are indented 2rem in Slate Muted.
  Net rows carry a tinted green or red container.

### Status badges
- Pill-shaped, 0.75rem semibold text on the container of their colour: draft (slate),
  issued (petrol), paid (green), overdue (red).

### Flash / toast
- Floating one below the other. On desktop at the top right: below the top bar, and at the top of the
  screen when the page is scrolled. On phones at the bottom of the screen, as wide as it. They take no
  place in the page. Panel surface with a 0.25rem left accent in the semantic colour, an icon and a
  close button (no border on phones). Fades in 150ms, unless the system asks for less motion.
- A soft shadow, the exception to "no shadow": only a floating message has it.
- Ideally nothing lies under a message. This is not enforced. The empty area beside them can be
  clicked, and a stack higher than 60% of the screen scrolls.
- A success disappears by itself after 8 seconds, but not while the mouse is on it or the keyboard is
  in it. Its place is then given up, but not while any message is used, so nothing moves under the
  mouse or the keyboard. Warnings and errors stay until they are closed.
- **A message that disappears is never the only place for its information.** What it says must also
  be seen on the page, for example in the saved record.

## 5. Layout Principles

### Grid & Structure
- Four kinds of page, extended as needed: **single card** (login, errors), **form** (one medium
  column), **list** (full width) and **overview** (full width with a side column). After the login
  each starts with its title left and its main button right; only the not found page and the page for a
  refused form are centred. The refused form has no top bar.
- Max content width **77.5rem**, centred. Auth and other single-task pages use a
  narrow **26.25rem** card centred on the page.
- Desktop dashboards: main column plus a 16.25rem side column from 53.75rem up.

### Whitespace Strategy
- 0.25rem base unit. Page padding 2rem × 1.25rem, shrinking to 4% of the width on narrow screens.

### Alignment & Visual Balance
- Text left-aligned; numbers right-aligned; titles never centred except on auth pages, the
  not found page and the page for a refused form.

### Responsive Behavior & Touch
- Mobile-first breakpoints at 37.5rem and 56.25rem. Tables collapse into stacked
  rows below 37.5rem; touch targets at least 2.5rem tall.

### Paper
- Printing has its own stylesheet, the only one with fixed sizes. A4 with 15mm margins, text about
  10 points.
- Always light on white. Nothing depends on a background colour.
- No bar, buttons or other controls, and no boxes around panels. Link addresses are not printed.
- A table repeats its headings on each page and keeps rows whole. The total stays with the last row,
  a heading with what follows it.

## 6. Design System Notes for Stitch Generation

### Language to Use
"Calm private-banking dashboard, cool grey canvas, white rounded panels with
hairline borders, one clear petrol accent, tabular figures, no decoration."

### Color References
Cool Paper Grey `#f3f6f6`, Panel White `#ffffff`, Petrol `#0b6175`,
Profit Green `#2c6a12`, Loss Red `#b3261e`, Amber Notice `#815000`, Ink `#142124`,
Slate Muted `#4d6064`.

### Component Prompts
- "A centred 26.25rem login card on a cool grey page: app name, a short line of
  muted text, a full-width black 'Continue with GitHub' button, a divider
  reading 'or', and an email field with a petrol 'Send me a login link' button."
- "A finance panel titled 'Profit & loss 2026' with a ledger of income and
  expense groups, amounts right-aligned in tabular figures, net row tinted green."

### Incremental Iteration
Change one panel at a time; keep the palette fixed and express new states only
through the semantic colours above.
