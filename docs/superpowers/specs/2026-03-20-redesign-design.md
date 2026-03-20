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

Dark-mode-first with hex values from Stitch:

| Token | Hex | Purpose |
|-------|-----|---------|
| `surface` | `#0e0e0e` | Base background (super-black) |
| `surface_container_low` | `#131313` | Navigation, layout panels |
| `surface_container` | `#1a1919` | Cards, active content |
| `surface_container_high` | `#201f1f` | Elevated cards |
| `surface_container_highest` | `#262626` | Popovers, modals |
| `surface_bright` | `#2c2c2c` | Hover states |
| `primary` | `#e9ffb9` | Primary text/accents (electric lime) |
| `primary_container` | `#bbfd00` | Intense primary (CTAs) |
| `primary_dim` | `#b0ed00` | Gradient endpoint for CTAs |
| `on_primary` | `#4a6600` | Text on primary backgrounds |
| `on_surface` | `#ffffff` | Primary text on dark surfaces |
| `on_surface_variant` | `#adaaaa` | Secondary/muted text |
| `secondary_container` | `#474746` | Secondary buttons |
| `error` | `#ff7351` | Errors, shortfall warnings |
| `tertiary` | `#fff7d4` | Tertiary accents |
| `tertiary_container` | `#ffea52` | Amber highlights |
| `outline_variant` | `#484847` | Ghost borders (15% opacity) |

### Typography

- **Font:** Inter (all weights) — replaces Figtree for body, replaces display font
- **Keep:** Geist Mono for financial figures (`.font-financial`)
- **Headlines:** 700 weight, letter-spacing `-0.04em`, sizes up to 3.5rem (display-lg)
- **Body:** 400/500 weight, standard tracking
- **Micro-labels:** 0.6875rem, all caps, letter-spacing `0.05em`
- **Data points:** title-lg weight for monetary values

### Layout Principles

- **No-line rule:** No 1px borders for sectioning. Use background color shifts between surface tiers
- **Spacing:** 8px base grid (spacing scale: 2). Section gaps of 3-4rem
- **Corners:** Sharp — `sm` (0.125rem) radius max. No pill buttons
- **Shadows:** Tonal layering, not drop shadows. Ambient glow for modals: `box-shadow: 0 20px 40px rgba(0, 0, 0, 0.4), 0 0 1px rgba(255, 255, 255, 0.1)`
- **Glass effect:** `surface_variant` at 60% opacity + 20px backdrop-blur for floating elements
- **CTA gradients:** Linear gradient from `primary` to `primary_dim` at 135deg

### Component Patterns

- **Primary button:** Primary gradient background, `on_primary` text, `sm` radius
- **Secondary button:** `secondary_container` background, sharp corners
- **Tertiary button:** No background, primary underline on hover
- **Input fields:** `surface_container_lowest` background, 1px primary bottom border on focus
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
- `app/layout.tsx` — update to dark surface background, new nav component
- `app/page.tsx` — restyle dashboard to Kinetic Mono
- `app/bills/page.tsx` and sub-pages — restyle
- `app/escrow/page.tsx` — restyle, potentially add chart
- `app/goals/page.tsx` — restyle with goal cards
- `app/settings/page.tsx` — restyle

**Shared components:**
- `components/top-nav.tsx` — redesign to match Stitch nav (consistent across all app pages)
- `components/app-sidebar.tsx` — restyle or replace depending on nav pattern chosen
- `components/ui/button.tsx` — update variants for sharp corners, gradient primary
- `components/ui/card.tsx` — update for tonal layering, no borders
- `components/ui/progress.tsx` — primary accent fill
- Other UI components — audit and update radius, colors

**Auth pages:** Restyle sign-in/sign-up to match dark theme.

### What Stays

- All backend logic (server actions, database, schema, auth)
- Route structure and data flow
- Geist Mono for financial figures
- shadcn/ui component architecture (just restyled)
- next-themes setup (though dark-mode-first now)

### Known Issues to Address During Build

- Button text contrast (noted in landing page review)
- Inconsistent sidebar treatment across Stitch screens — standardize to one pattern
- Footer consistency — use one shared footer component
- Logo color consistency — define one treatment

## Launch Content Notes

- Premium tier: "Coming Soon" — not available at launch
- Bank syncing: "Coming Soon" — listed as future premium feature
- Free tier is the only option at launch — CTAs should emphasize "Get started free"
- The Method explanation moves to dedicated `/method` page and/or onboarding wizard
- Landing page leads with product + outcomes, not method education
