# Brand guidelines

The Autobudget 2 logo, icons, colors and type, and how to use them. Everything here comes from what the app and the site already use (`public/favicon.svg`, `resources/js/components/Logo.tsx`, `resources/css/app.css`, `site/src/styles/marketing.css`). Nothing was redesigned; the files just make it usable outside the code.

![The Autobudget 2 logo on light and dark backgrounds, the one-color versions, and the mark at four sizes](../brand/preview.png)

## The mark and the logo

- **The mark** is a teal tile with rounded corners and a white glyph: three bars rising from a baseline, the set-asides filling up. It stands in for the name wherever space is short (favicons, app icons, avatars).
- **The logo** is the mark followed by the name "Autobudget 2" in Instrument Sans at weight 650. The name's cap height is centred on the mark, and the gap between them is about a third of the mark's width. Use the files; don't rebuild the logo by typing the name next to the mark.

## Files

The files live in [`brand/`](../brand/) in the repository. All files have transparent backgrounds. SVGs have their text turned into outlines, so they look the same without the font installed.

| File | Use it for |
| --- | --- |
| [`svg/logo-light-mode.svg`](../brand/svg/logo-light-mode.svg) | The logo on white or light backgrounds (dark text) |
| [`svg/logo-dark-mode.svg`](../brand/svg/logo-dark-mode.svg) | The logo on dark backgrounds (light text) |
| [`svg/logo-mono-black.svg`](../brand/svg/logo-mono-black.svg), [`svg/logo-mono-white.svg`](../brand/svg/logo-mono-white.svg) | One-color printing, engraving, embroidery, or a photo where the teal clashes |
| [`svg/mark.svg`](../brand/svg/mark.svg) | The mark alone, rounded |
| [`svg/mark-square.svg`](../brand/svg/mark-square.svg) | Full-bleed square, for platforms that round the corners themselves (iOS home screen, Android adaptive icons, GitHub and social avatars) |
| [`svg/mark-mono-black.svg`](../brand/svg/mark-mono-black.svg), [`svg/mark-mono-white.svg`](../brand/svg/mark-mono-white.svg) | The mark in one color, with the glyph cut out |
| `png/logo-*-{48,96,192}h.png` | Each logo at 48, 96 and 192 px tall (1x, 2x and 4x of a 48 px header) |
| `png/mark-{16...1024}.png`, `png/mark-square-{16...1024}.png` | The mark from 16 to 1024 px, including 180 (Apple touch icon) and 192 and 512 (web app manifest) |
| `png/mark-mono-*-512.png` | The one-color marks at 512 px |

The app's icon (`public/favicon.svg`), the header mark (`resources/js/components/Logo.tsx`) and the site's (`site/public/favicon.svg`, `site/src/assets/mark.svg`) are the same mark. In the app, `Logo.tsx` draws the tile in the theme's primary color, so in dark mode it shows as bright teal with dark bars; everywhere else the tile is `#0F766E`.

## Colors

| Name | Hex | Where |
| --- | --- | --- |
| Teal | `#0F766E` | The tile, links, primary buttons and focus rings in light mode. The brand color. |
| Bright teal | `#2DD4BF` | Links, primary buttons and the app's header tile in dark mode, where `#0F766E` is too dim. The fixed brand files keep `#0F766E`. |
| Ink | `#1C1917` | Text in light mode, dark bands on the site, the light-mode logo text |
| Paper | `#FAFAF9` | Page background in light mode, text in dark mode, the dark-mode logo text |
| Night | `#0C0A09` | Page background in dark mode |
| Muted | `#57534E` | Secondary text in light mode |
| Line | `#E7E5E4` | Borders and dividers in light mode |
| White | `#FFFFFF` | The glyph on the tile, cards in light mode |

Status colors (on track or success `#15803D`, short or destructive `#B91C1C`, warning `#B45309`) are for the account's state, never decoration. The full token list, with the dark mode values, is in `resources/css/app.css`. The neutrals are Tailwind's stone scale and the teals are Tailwind's teal 700 and 400, so Tailwind classes match.

Contrast: white on teal `#0F766E` is 5.5:1, so it passes WCAG AA for normal text. Bright teal on ink is 9.4:1.

## Type

- **Instrument Sans** (variable, SIL Open Font License) for the wordmark, the site and anything printed, from `@fontsource-variable/instrument-sans` on the site and Google Fonts elsewhere.
- Body text at 400, headings at 650 with tight letter spacing (`-0.02em`), the wordmark at 650 with none.
- The app itself uses the system font (`ui-sans-serif, system-ui, -apple-system, 'Segoe UI', sans-serif`) so it loads nothing extra and numbers look native. That's deliberate; don't add Instrument Sans to the app for the sake of matching.

## Using the logo

- **Pick the file by background.** Light backgrounds take `logo-light-mode`, dark backgrounds take `logo-dark-mode`. On a photo or a busy color, use a one-color version in whichever of black or white reads best, or put the logo on a plain area of the image.
- **Clear space.** Keep at least half the mark's height clear on every side of the logo, and a quarter of it around the mark alone. Nothing else (text, edges, other logos) goes in that space.
- **Minimum size.** The logo at 20 px tall on screen and 6 mm (a quarter inch) in print. Below that, use the mark alone. The mark holds up at 16 px.
- **Next to the HDF logo.** Autobudget 2 is made by Hudsonville Digital Foundry. When both appear, keep them apart at the same height with the clear space between, and don't merge them into one lockup.

## Do and don't

Do:

- Scale the files evenly (lock the aspect ratio).
- Use the mark alone where the name is already on screen, such as a favicon or the app's header on a phone.
- Write the product name as "Autobudget 2" in titles, headers and the logo. Running prose can say "Autobudget".

Don't:

- Recolor the mark, the glyph or the name, or put the teal tile on a teal background.
- Stretch, rotate, outline, add shadows or gradients, or put the logo in a box or panel. The files are transparent on purpose.
- Rearrange the parts (name above the mark, name on the left) or change the font of the name.
- Use the light-mode logo on a dark background or the reverse.
- Write "AutoBudget", "Auto Budget", "Autobudget2" or "Autobudget v2".
- Use the version 1 look. Version 1 (Hudsonville-Digital-Foundry/autobudget-v1) is archived and its screenshots and icons aren't this brand.

## Writing

Autobudget 2 is open source under the AGPL-3.0. Anything a person reads uses plain words (set-aside, cushion, catch-up, on track), no em dashes and no "not X, but Y" phrasing. Debt pages say the numbers are not financial advice.

## Rebuilding the files

`brand/source/build.py` draws every SVG and PNG in `brand/` and `brand/preview.png` from the mark's path and the font. To change the mark or the colors, change them in the app first, then here, and rebuild:

```sh
pip install fonttools skia-pathops cairosvg pillow
mkdir -p /tmp/fonts && curl -sSLo '/tmp/fonts/InstrumentSans[wdth,wght].ttf' 'https://raw.githubusercontent.com/google/fonts/main/ofl/instrumentsans/InstrumentSans%5Bwdth,wght%5D.ttf'
python3 brand/source/build.py /tmp/fonts
```
