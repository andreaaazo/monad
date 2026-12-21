<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Reference systems, 2026-12-19

- Skill: none (preliminary study outside the design skills)
- Commit: `0571be449dd1476dd6f580661c2e21ca4c9693ef` (Monad)

The question for Armorer is how a recognisable identity can also support quiet
working windows and dense technical reports. These are proposed trials based on
official guidance read on 2026-12-19. Each suggestion has a check that can
change the decision.

## Colour and appearance

| Reference | Practice | Trial in Armorer |
| --- | --- | --- |
| [Material 3](https://developer.android.com/develop/ui/compose/designsystems/material3) | A fill has a corresponding foreground role, such as primary and on-primary. | Test the run selector label against every fill it can sit on. Do not assume the brand primary is a usable fill. |
| [IBM Carbon](https://www.carbondesignsystem.com/building-blocks/foundations/color/overview) | Light and dark themes have different rules for stacking neutral surfaces. | Compare a page, a panel and its open menu. Remove a level if it communicates no extra depth. |
| [Radix Colors](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale) | Steps in a scale have intended uses, including hover and press. | List the interactions before choosing how many steps to create. Keep a step only when a state needs it. |
| [USWDS](https://designsystem.digital.gov/design-tokens/color/theme-tokens/) | A theme can leave grades unused. | Check whether a single warm accent serves the cover. Avoid filling a whole scale just to match the other families. |
| [Apple HIG](https://developer.apple.com/design/human-interface-guidelines/color) | Test appearance, increased contrast, lighting and display differences. | Inspect a working window on the target displays. Check that the active control is easy to locate against both light and dark content. |
| [Adobe Spectrum](https://spectrum.adobe.com/page/color-system/) | Colour use follows a hierarchy of attention. | Take the violet out of a comparison table. Can the reader still identify the result and its baseline? |

## Naming and ownership

| Reference | Practice | Trial in Armorer |
| --- | --- | --- |
| [Microsoft Fluent 2](https://fluent2.microsoft.design/design-tokens) | Aliases give raw values a purpose. | Change the surface behind a measurement through its role. The mark should remain unchanged. |
| [Atlassian](https://atlassian.design/foundations/color/) | Property, role, emphasis and state distinguish similar uses. | Write down the difference between a selected row and a focused row before naming either colour. |
| [GitHub Primer](https://primer.style/product/getting-started/foundations/color-usage/) | Base, functional and component tokens describe different scopes. | Start with shared roles. Add a component-specific name only when a control needs to change independently. |
| [GOV.UK](https://design-system.service.gov.uk/community/contribution-criteria/) | A proposal needs evidence of usefulness and a distinct purpose. | Compare a proposed data row with the existing table and selector. Record what a shared component would solve and who will maintain it. |

## Interchange

The [DTCG colour format 2025.10](https://www.designtokens.org/tr/2025.10/color/)
can express OKLCH components and an optional sRGB HEX fallback. The
[format specification](https://www.designtokens.org/tr/2025.10/format/) also
defines references. Before choosing a format, try the [five brand colours](../../topics/colour.md)
and one foreground role on two surfaces. Check that an export preserves the
coordinates, resolves each reference and reproduces the expected fallback.
