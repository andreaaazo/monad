<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Changelog

Every change to a name, a value or a meaning of the tokens of Armorer. The format is
[Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). No version is released yet.

## [Unreleased]

### Added

- The colour roles, in `tokens/`, each with a value in light and in dark:
  - surfaces: `color.surface.page`, `color.surface.raised`, `color.surface.pressed`,
    `color.surface.highlight`;
  - text: `color.text.primary`, `color.text.secondary`, `color.text.display`,
    `color.text.inverse`, `color.text.disabled`, `color.text.placeholder`;
  - borders: `color.border.structure`, `color.border.control`,
    `color.border.control.hover`, `color.border.control.pressed`;
  - marks: `color.mark.node`, `color.mark.ring`;
  - focus: `color.focus.ring`;
  - actions: `color.action.primary`, `color.action.primary.hover`,
    `color.action.primary.pressed`, `color.action.destructive.pressed`;
  - states: `color.state.error`, `color.state.warning`, `color.state.success`,
    `color.state.info`;
  - data: `color.data.series`, `color.data.series.1`, `color.data.series.2`,
    `color.data.series.3`, `color.data.series.4`.
- The choices: `theme`, light or dark, and `context`, evidence, product or brand. With
  none made, light and evidence. Brand takes the values of dark, with the page and the ring
  of the node on Void Black.
- The primitives under the roles, which no product reads: the brand colours, the chromatic
  steps, and the neutral steps, derived from Void Black and Paper White by a rule. The
  descriptions of the first two say the intent, never a measure; a neutral step is named by
  its place between the two ends.
