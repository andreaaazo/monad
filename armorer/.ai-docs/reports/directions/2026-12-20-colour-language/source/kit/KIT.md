<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Kit shared by every route of the colour language of Armorer

## The signed brief

Read `/home/andreaaazo/Dev/monad/armorer/.ai-docs/reports/briefs/2026-12-19-colour-language.md` whole. It is the contract. In short:

- Proposition: a technical reader finds what matters first, and trusts it, because Monad's colour never points anywhere else.
- Idea of the brief: Hold the field, light the crest. A field held by neutrals and structure; a crest that marks the one thing that matters. Outside artwork the crest is a mark at full Signal Violet (a node, a marker, a rule) beside what matters, never its text, never a fill.
- Principles: one meaning for the violet per view; a mark over a fill or a text in violet; state colours below the violet's share of its sRGB maximum, recognised by shape, icon and words too; one set of roles dosed by context; neutrals with a trace of the brand hue (never pure grey).
- The five colours are immutable: Signal Violet `oklch(0.709587963 0.176901996 298.81)` `#B184FF`; Flux Blue `oklch(0.619587963 0.072021312 273.81)` `#7883B2`; Resonance Ember `oklch(0.664587963 0.094639557 58.81)` `#BF8557`; Void Black `oklch(0.1015 0.0087 273.81)` `#030306`; Paper White `oklch(0.9934 0.00448 314.81)` `#FEFCFF`. The three chromatic colours never carry error, warning, success or information. Flux Blue is never a focal signal nor the default chart series. Ember is never an automatic interface token, never a large or repeated field.
- Glow and gradients only in artwork (wallpapers, covers, hero images); the logo, text, icons, controls, status indicators and charts stay flat.
- Contexts and appearances: Brand dark; Evidence light first, and dark; Product light and dark. In light mode the surface under body text is darker than the brightest element of the page (ARC Paper Reading Experience); Paper White may be that brightest element, never the reading surface.
- Accessibility: APCA `apca-w3` 0.1.9 at ARC Gold. Use `check.mjs` on every pair you use: body text Lc ≥ 90 (16 px, 400); other text by the lookup table of the package; text above 36 px at most Lc 90; spot text ≥ 30; focus indicators, marks and graphical objects ≥ Lc 45 against each adjacent colour. No meaning by hue alone. sRGB only.

## Content: the same in every route

1. Brand moment, 1920 × 1080, dark: a cover for the colour language of Armorer. Title "Controlled Performance". Line: "Complex ideas engineered with critical problem solving and precision into complete, verifiable and performant systems." Label: "Armorer · Colour". The artwork may be used as artwork: `artwork/wallpaper-monogram.png` and `artwork/wallpaper-openfield.png` are the owner's selected art direction, rendered from Figma; recolouring or cropping them is allowed, drawing on them is not.
2. Evidence page, 1440 × 900, light and dark: "Intensity of the brand colours". The result a reader must find first: "Signal Violet uses 100% of the chroma sRGB allows at its lightness and hue." A bar chart of the share of sRGB maximum: Signal Violet 100%, Resonance Ember 60%, Flux Blue 35%. A table: name, L, C, H, sRGB maximum C, share (Signal Violet 0.7096, 0.1769, 298.81, 0.1769, 100%; Resonance Ember 0.6646, 0.0946, 58.81, 0.1577, 60%; Flux Blue 0.6196, 0.0720, 273.81, 0.2058, 35%). Method: "Computed with the CSS Color 4 matrices, by bisection on linear sRGB, 2026-12-19." Limitation: "sRGB only. In Display P3 the violet uses 92%." A long caption to show the worst case.
3. Product controls, 1440 × 900, light and dark: a list of colour roles (`text/primary`, `text/secondary`, `surface/page`, `surface/raised`, `border/hairline`, `focus/ring`, `state/error`, `data/series-1`) with rows at rest, hover, selected, focused, selected and focused, disabled; one row in error: "Pair fails ARC Gold: Lc 41.2, needs 45" with the action "Adjust"; buttons primary, secondary and destructive at rest, hover, pressed, focus and disabled; the four states, error, warning, success, information, each with icon and word; the appearance switch Light, Dark, System.
4. Stylescape, 1920 × 1080: one board of the route in use: its palette with OKLCH values, a type sample, its field and its crest, a strip of components, a fragment of the chart, one line of its voice.
5. Wide sheet: many small versions of the route's deciding choice side by side, before the route grows.

## Type

Renders use only Inter 4.1 and JetBrains Mono 2.304 from `fonts/` (SIL Open Font License 1.1, licences beside them), by `@font-face` from these files. Never a font of the machine: DIN Next W1G and Tiempos Text are the brand's faces, but their licences for this use could not be verified. Type is not the subject: keep it plain and the same in spirit across routes.

## Tools

- `python3 -I color.py L,C,H ...`: hex, sRGB gamut, the sRGB maximum chroma at L and H, and the share.
- `node apca.mjs FG:BG ...` and `node check.mjs pairs.json`: APCA 0.1.9 values and the Gold check; `pairs.json` is a list of `{name, fg, bg, use: body|text|large|spot|nontext, size, weight}`.
- `./render.sh /abs/path/page.html /abs/path/out.png 1440,900`: Chromium headless at scale 1. Pages must live under `/home/andreaaazo/snap/chromium/common/armorer-routes/` so Chromium can read them.

## Rules

- No web at all, no Figma, nothing written under `/home/andreaaazo/Dev/monad`. Never read `/home/andreaaazo/Dev/monad/assets/`.
- `refs/` holds the 8 reference images of Controlled Performance in the owner's Figma, and three Figma frames (strategic foundations, visual alignment, colour cards): references of level and intent, never forms to copy, never placed in a render.
- Look at every render you make, at its size, before you keep it.
