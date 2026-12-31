---
name: Pocket CFO
colors:
  background: '#f4f5f7'
  on-background: '#1a1a1a'
  surface: '#ffffff'
  on-surface: '#1a1a1a'
  surface-container: '#eef0f3'
  on-surface-variant: '#6b7684'
  outline: '#cccccc'
  outline-variant: '#e3e5e9'
  primary: '#1a73e8'
  on-primary: '#ffffff'
  primary-container: '#e3eefc'
  on-primary-container: '#1a53b0'
  success: '#1a7f37'
  on-success: '#ffffff'
  success-container: '#e3f1e7'
  error: '#dd3333'
  on-error: '#ffffff'
  error-container: '#fbe7e7'
  warning: '#8a5a00'
  warning-container: '#f9efd9'
colors-dark:
  background: '#15171a'
  on-background: '#eaeaea'
  surface: '#1c1f23'
  on-surface: '#eaeaea'
  surface-container: '#24282d'
  on-surface-variant: '#8b96a5'
  outline: '#3d4248'
  outline-variant: '#2a2e33'
  primary: '#8ab0f2'
  on-primary: '#0d1b33'
  primary-container: '#1e2c44'
  on-primary-container: '#8ab0f2'
  success: '#46d369'
  on-success: '#0b2414'
  success-container: '#16301f'
  error: '#f87171'
  on-error: '#2b0b0b'
  error-container: '#3a1c1c'
  warning: '#e8c168'
  warning-container: '#33291a'
typography:
  page-title:
    fontFamily: system-ui
    fontSize: 26px
    fontWeight: '700'
    lineHeight: 32px
    letterSpacing: -0.01em
  panel-title:
    fontFamily: system-ui
    fontSize: 17px
    fontWeight: '700'
    lineHeight: 24px
  section-label:
    fontFamily: system-ui
    fontSize: 13px
    fontWeight: '600'
    lineHeight: 16px
    letterSpacing: 0.06em
    textTransform: uppercase
  body:
    fontFamily: system-ui
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 24px
  figure:
    fontFamily: system-ui
    fontSize: 16px
    fontWeight: '500'
    lineHeight: 24px
    fontFeature: tabular-nums
  caption:
    fontFamily: system-ui
    fontSize: 12px
    fontWeight: '400'
    lineHeight: 16px
rounded:
  sm: 6px
  md: 8px
  lg: 14px
  full: 9999px
spacing:
  unit: 4px
  page-x: 20px
  page-y: 32px
  panel: 24px
  stack: 28px
---

# Design System: Pocket CFO

## 1. Visual Theme & Atmosphere

Pocket CFO is a private finance cockpit for a one-person company: the books,
invoices, hours and spending of a freelancer, read every day and edited rarely.
The look is **calm, quiet and precise**. Soft cool-grey canvas, white panels
with hairline borders, one confident blue for action, and colour otherwise
reserved for meaning: green for money in, red for money out or danger, amber
for "look at this soon". Nothing decorates; every pixel either carries a figure
or helps you find one.

It is information-dense but never cramped: generous panel padding, a single
readable column on phones, and numbers that line up in tabular figures so a
column of amounts can be scanned like a ledger. Light and dark modes are equal
citizens and follow the system setting unless the user picks one.

## 2. Color Palette & Roles

### Primary Foundation
- **Cool Paper Grey** (`#f4f5f7` / dark `#15171a`): page background.
- **Panel White** (`#ffffff` / dark `#1c1f23`): cards, panels, dialogs.
- **Soft Well** (`#eef0f3` / dark `#24282d`): hover rows, zebra stripes, input wells.
- **Hairline** (`#e3e5e9` / dark `#2a2e33`): panel borders and dividers.

### Accent & Interactive
- **Ledger Blue** (`#1a73e8` / dark `#8ab0f2`): primary buttons, links, focus
  rings, the active nav pill. The only saturated colour without a semantic meaning.
- **Ink Blue** (`#1a53b0`): text on blue-tinted containers (issued badges).

### Typography & Text Hierarchy
- **Ink** (`#1a1a1a` / dark `#eaeaea`): body text and figures.
- **Slate Muted** (`#6b7684` / dark `#8b96a5`): labels, captions, secondary text.

### Functional States
- **Profit Green** (`#1a7f37` / dark `#46d369`): income, positive net, success.
- **Loss Red** (`#dd3333` / dark `#f87171`): expenses over plan, errors, destructive actions.
- **Amber Notice** (`#8a5a00` on `#f9efd9` / dark `#e8c168`): warnings, expiring keys, drafts that need attention.

Semantic colours appear as tinted containers (about 12% opacity of the hue) with
the full colour as text or border, never as large solid fills.

## 3. Typography Rules

### Hierarchy & Weights
- One family: the platform **system-ui** sans (no web-font download), which
  keeps the app instant and native on every device.
- Page titles 26px bold; panel titles 17px bold; section labels 13px semibold,
  UPPERCASE with 0.06em tracking at 55% opacity; body 16px regular; captions 12px.
- **All figures use `font-variant-numeric: tabular-nums`**, right-aligned in
  tables, so decimals line up.

### Spacing Principles
- Body line height 1.5; titles tighter (1.2).
- Labels sit close above their content (6px) and far from the previous block (24px).

## 4. Component Stylings

### Buttons
- **Primary**: Ledger Blue fill, white text, 8px radius, 10px × 16px padding,
  semibold. Hover darkens ~8%, active presses 1px down, 150ms transitions,
  visible 2px focus ring offset by 2px.
- **Secondary**: panel background, hairline border, ink text; hover fills Soft Well.
- **Ghost**: no border, muted text, hover Soft Well.
- **Danger**: Loss Red text on transparent; solid red only inside a confirm step.
- **Provider buttons** (e.g. "Continue with GitHub"): full-width, ink fill
  (`#1a1a1a`, dark `#eaeaea` with dark text), provider mark on the left.

### Cards & Panels
- Panel White, 1px hairline border, **14px radius**, 24px padding, no shadow at
  rest. Panels stack with 28px gaps. A panel title row holds the title left and
  quiet controls right.

### Navigation
- A top bar: product name left, a row of **pill links** (UPPERCASE, 13px,
  0.06em tracking, 55% opacity) centre/right; the active pill gets Soft Well
  background and full opacity. User avatar (28px circle) and a log-out ghost
  button at the far right.
- On phones the pills scroll horizontally; no hamburger.

### Inputs & Forms
- 8px radius, 1px Outline border, transparent background, 10px × 12px padding,
  16px text (avoids iOS zoom). Focus: Ledger Blue border plus a 3px 20%-blue ring.
- Errors: Loss Red text below the field with a small exclamation icon.

### Ledger rows (domain-specific)
- A three-column grid: label, plan/hours (muted), amount (tabular, right). Group
  headers are bold and collapsible; child rows are indented 32px at 70% opacity.
  Net rows carry a tinted green or red container.

### Status badges
- Pill-shaped, 12px semibold text on a 12%-tint of their colour: draft (slate),
  issued (blue), paid (green), overdue (red).

### Flash / toast
- Top-right on desktop, top-centre on phones; panel surface with a 4px left
  accent in the semantic colour, an icon, and a close button. Fades in 150ms.

## 5. Layout Principles

### Grid & Structure
- Max content width **1240px**, centred. Auth and other single-task pages use a
  narrow **420px** card centred on the page.
- Desktop dashboards: main column plus a 260px side column from 860px up.

### Whitespace Strategy
- 4px base unit. Page padding 32px × 20px (24px × 16px on tablet, 16px × 12px on phone).

### Alignment & Visual Balance
- Text left-aligned; numbers right-aligned; titles never centred except on auth pages.

### Responsive Behavior & Touch
- Mobile-first breakpoints at 600px and 900px. Tables collapse into stacked
  rows below 600px; touch targets at least 40px tall.

## 6. Design System Notes for Stitch Generation

### Language to Use
"Calm private-banking dashboard, cool grey canvas, white rounded panels with
hairline borders, one clear blue accent, tabular figures, no decoration."

### Color References
Cool Paper Grey `#f4f5f7`, Panel White `#ffffff`, Ledger Blue `#1a73e8`,
Profit Green `#1a7f37`, Loss Red `#dd3333`, Amber Notice `#8a5a00`, Ink `#1a1a1a`,
Slate Muted `#6b7684`.

### Component Prompts
- "A centred 420px login card on a cool grey page: app name, a short line of
  muted text, a full-width black 'Continue with GitHub' button, a divider
  reading 'or', and an email field with a blue 'Send me a login link' button."
- "A finance panel titled 'Profit & loss 2026' with a ledger of income and
  expense groups, amounts right-aligned in tabular figures, net row tinted green."

### Incremental Iteration
Change one panel at a time; keep the palette fixed and express new states only
through the semantic colours above.
