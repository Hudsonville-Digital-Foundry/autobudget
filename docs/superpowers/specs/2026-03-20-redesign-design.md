# Autobudget Redesign — Design Spec

## Overview

Redesign the Autobudget marketing site and app interior for commercial launch. The current site feels like a generic HTML template. The new design uses the **Kinetic Mono** design system generated in Stitch, creating a bold, modern, premium SaaS experience.

**Stitch Project:** "Autobudget - Marketing Site Redesign" (project ID: `12573668641288322418`)

## Design Direction

- **Approach:** "Outcomes + Glimpses" — lead with emotional payoffs and cropped product UI, not method explanations
- **Vibe:** Bold and modern (Linear/Ramp energy), not safe corporate fintech
- **Design system:** Kinetic Mono — dark-mode-first, sharp corners, tonal layering, glassmorphism

## Kinetic Mono Design System

### Color Palette

Dark-mode-first. All paths below are relative to `src/`.

The app launches as dark-mode-only. The `:root` (light) block in `globals.css` should mirror the `.dark` values so the app renders correctly regardless of system preference. A light theme can be designed later as a follow-up.

#### Kinetic Mono → shadcn Token Mapping

| Kinetic Mono Token | Hex | shadcn CSS Variable | Purpose |
|--------------------|-----|---------------------|---------|
| `surface` | `#0e0e0e` | `--background` | Base background (super-black) |
| `surface_container_low` | `#131313` | `--sidebar`, `--muted` | Navigation, layout panels |
| `surface_container` | `#1a1919` | `--card`, `--secondary` | Cards, active content |
| `surface_container_high` | `#201f1f` | `--accent` | Elevated cards |
| `surface_container_highest` | `#262626` | `--popover` | Popovers, modals |
| `surface_bright` | `#2c2c2c` | (custom: `--surface-bright`) | Hover states |
| `surface_variant` | `#262626` | (custom: `--surface-variant`) | Glass effect base (60% opacity) |
| `surface_container_lowest` | `#000000` | (custom: `--surface-lowest`) | Input field backgrounds |
| `primary` | `#e9ffb9` | `--primary` | Primary text/accents (electric lime) |
| `primary_container` | `#bbfd00` | `--ring` | Intense primary (CTAs, focus rings) |
| `primary_dim` | `#b0ed00` | (custom: `--primary-dim`) | Gradient endpoint for CTAs |
| `on_primary` | `#4a6600` | `--primary-foreground` | Text on primary backgrounds |
| `on_surface` | `#ffffff` | `--foreground`, `--card-foreground`, `--popover-foreground` | Primary text on dark surfaces |
| `on_surface_variant` | `#adaaaa` | `--muted-foreground` | Secondary/muted text |
| `secondary_container` | `#474746` | `--secondary` (alt) | Secondary buttons |
| `error` | `#ff7351` | `--destructive` | Errors, shortfall warnings |
| `tertiary` | `#fff7d4` | `--chart-1` | Tertiary accents |
| `tertiary_container` | `#ffea52` | `--chart-2` | Amber highlights |
| `outline_variant` | `#484847` | `--border`, `--input` | Ghost borders (use at 15% opacity) |

Custom CSS properties (`--surface-bright`, `--surface-variant`, `--surface-lowest`, `--primary-dim`) should be added to `globals.css` alongside the standard shadcn variables. Chart colors `--chart-3` through `--chart-5` should be derived from the primary palette at varying luminance levels.

Hex values will be converted to oklch during implementation to match the existing format in `globals.css`.

### Typography

- **Font:** Inter (all weights) — replaces Figtree for body and display
- **Keep:** Geist Mono for financial figures (`.font-financial`)

| Token | Size | Weight | Letter-spacing | Usage |
|-------|------|--------|----------------|-------|
| `display-lg` | 3.5rem / 56px | 700 | -0.04em | Marketing hero headlines |
| `display` | 2.5rem / 40px | 700 | -0.04em | Marketing section headlines |
| `headline-lg` | 2rem / 32px | 700 | -0.03em | Page titles |
| `headline` | 1.5rem / 24px | 600 | -0.02em | Section headers, card titles |
| `title-lg` | 1.25rem / 20px | 600 | -0.01em | Monetary values, data points |
| `title` | 1rem / 16px | 600 | normal | Subsection headers |
| `body-lg` | 1rem / 16px | 400 | normal | Marketing body text |
| `body` | 0.875rem / 14px | 400 | normal | App body text |
| `body-sm` | 0.75rem / 12px | 400 | normal | Secondary text |
| `label` | 0.75rem / 12px | 500 | 0.02em | Form labels |
| `micro` | 0.6875rem / 11px | 500 | 0.05em | All caps metadata, status tags |

### Layout Principles

- **No-line rule:** No 1px borders for sectioning. Use background color shifts between surface tiers
- **Spacing:** 8px base grid (spacing scale: 2). Section gaps of 3-4rem
- **Corners:** Sharp — `sm` (0.125rem) radius max. No pill buttons
- **Shadows:** Tonal layering, not drop shadows. Ambient glow for modals: `box-shadow: 0 20px 40px rgba(0, 0, 0, 0.4), 0 0 1px rgba(255, 255, 255, 0.1)`
- **Glass effect:** `--surface-variant` (`#262626`) at 60% opacity + 20px backdrop-blur for floating elements
- **CTA gradients:** Linear gradient from `--primary` to `--primary-dim` at 135deg
- **Transitions:** 150ms cubic-bezier(0.4, 0, 0.2, 1) on interactive elements (keep current). No page-level scroll animations for now — can be added later

### Component Patterns

- **Primary button:** Primary gradient background, `on_primary` text, `sm` radius
- **Secondary button:** `secondary_container` background, sharp corners
- **Tertiary button:** No background, primary underline on hover
- **Input fields:** `--surface-lowest` (`#000000`) background, 1px primary bottom border on focus
- **Cards:** No dividers. Separated by whitespace or alternating surface tiers. Hover shifts to `surface_bright`
- **Progress bars:** Primary accent color fill
- **Financial data:** Monospace tabular-nums treatment

## Screens Designed in Stitch

### Marketing Site

1. **Landing page** (winning variant: `807570e64fb641e798d338c928474b12`)
   - Hero with outcome-driven headline + product UI glimpse
   - 3 pain-point/solution pairs with cropped feature views
   - Social proof section
   - Final CTA
   - Minimal footer

2. **The Method page** (`b94662d392a14312b22414aaa0fa4dce`)
   - Explains two-account method in approachable language
   - Visual money flow explainer
   - Benefits in plain language
   - "How Autobudget helps" section
   - CTA

3. **Pricing page** (updated: `9bd31fb588b84ff7971c838435e810af`)
   - Free tier (available at launch) — prominent "Get started free" CTA
   - Premium tier with "Coming Soon" badge — "Join waitlist" CTA
   - Bank syncing listed as upcoming premium feature
   - FAQ including bank linking question
   - Feature comparison

### App Interior

4. **Dashboard** (rethemed to Kinetic Mono)
   - Summary cards: per-paycheck deposit, bills balance, buffer, next payday
   - Bills overview list
   - Escrow projection mini-chart
   - Savings goals progress

5. **Bills page** — bill management table with stats, add/edit actions
6. **Escrow Projection page** — 12-month chart (hero element), shortfall warnings, monthly breakdown
7. **Savings Goals page** — goal cards grid with progress bars, motivating feel
8. **Settings page** — payroll config, account settings, direct deposit summary

## Migration Scope

### What Changes

**globals.css:** Full color token replacement — map Kinetic Mono palette to shadcn CSS custom properties. Reduce border-radius. Update shadow definitions. Switch from Figtree to Inter.

**Root layout (`layout.tsx`):** Update font imports (Inter replaces Figtree). Keep Geist Mono.

**Marketing layout + pages:**
- `(marketing)/layout.tsx` — add new header/footer components matching Stitch designs
- `(marketing)/page.tsx` — complete rewrite to match winning landing page variant
- New: `(marketing)/method/page.tsx`
- New: `(marketing)/pricing/page.tsx`

**App layout + pages:**
- `app/app/layout.tsx` — update to dark surface background, new nav component
- `app/app/page.tsx` — restyle dashboard to Kinetic Mono
- `app/app/bills/page.tsx` — restyle bills list
- `app/app/bills/new/page.tsx` — restyle new bill form
- `app/app/bills/bulk/page.tsx` — restyle bulk bill entry
- `app/app/bills/[id]/edit/page.tsx` — restyle edit form
- `app/app/bills/[id]/payments/page.tsx` — restyle payments view
- `app/app/bills/_components/BillsListClient.tsx` — restyle client component
- `app/app/escrow/page.tsx` — restyle, potentially add chart
- `app/app/goals/page.tsx` — restyle with goal cards
- `app/app/settings/page.tsx` — restyle

**App navigation:** Use a top nav bar (not sidebar) as the primary navigation pattern. The existing `app-sidebar.tsx` will be replaced by a redesigned `top-nav.tsx` matching the Stitch dashboard screens. On mobile, the nav collapses to a hamburger menu with a sheet/drawer.

**Shared components:**
- `components/top-nav.tsx` — redesign to match Stitch nav (consistent across all app pages)
- `components/ui/button.tsx` — update variants for sharp corners, gradient primary
- `components/ui/card.tsx` — update for tonal layering, no borders
- `components/ui/progress.tsx` — primary accent fill
- Other UI components — audit and update radius, colors

**Auth pages:** Restyle `app/(auth)/sign-in/page.tsx` and `app/(auth)/sign-up/page.tsx` to match dark theme. Centered card on `surface` background, primary accent on CTA button, `surface_container` card background. No Stitch screen — follow the same patterns as app interior cards.

### Responsive Behavior

- **Marketing pages:** Mobile-first responsive. Stacked single-column on mobile, multi-column grids on desktop. Hero text scales down. Nav collapses to hamburger.
- **App interior:** Top nav collapses to hamburger + sheet on mobile. Dashboard cards stack vertically. Tables become scrollable or switch to card layout on mobile. Charts remain full-width.
- The existing `hooks/use-mobile.ts` hook should continue to be used for mobile detection.

### What Stays

- All backend logic (server actions, database, schema, auth)
- Route structure and data flow
- Geist Mono for financial figures
- shadcn/ui component architecture (just restyled)
- next-themes setup (though dark-mode-first now)

### Known Issues to Address During Build

- Button text contrast (noted in landing page review) — ensure `on_primary` (`#4a6600`) passes WCAG AA on primary backgrounds
- Footer consistency — use one shared footer component across all marketing pages
- Logo color consistency — use `primary` (`#e9ffb9`) for the Autobudget wordmark on dark backgrounds
- SEO metadata (page titles, descriptions, OG images) — address during marketing page implementation
- Light theme — deferred to a follow-up. Launch as dark-mode-only

## Launch Content Notes

- Premium tier: "Coming Soon" — not available at launch
- Bank syncing: "Coming Soon" — listed as future premium feature
- Free tier is the only option at launch — CTAs should emphasize "Get started free"
- The Method explanation moves to dedicated `/method` page and/or onboarding wizard
- Landing page leads with product + outcomes, not method education
