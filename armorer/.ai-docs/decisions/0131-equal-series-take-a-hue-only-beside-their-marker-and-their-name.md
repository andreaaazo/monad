<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0131. Equal series take a hue only beside their marker and their name

- Status: Accepted. The user confirmed it, 2026-12-31 (ADR 0170)
- Date: 2026-12-25
- Area: `design`
- Decided by: the manager session on the user's delegation, to be confirmed by the user

## Context

- The four greys of ADR 0018 go from strongest to faintest: right when one series is the subject, and a false order when none is.
- No signed component draws several series in one chart today: a trend gives each its own small chart, on one scale (ADRs 0103, 0108, signed by the user). The one signed page that does, that of the colours, has a subject.
- **It completes ADR 0018 and takes nothing from it**: the greys stay the first choice, and the only one for a subject with its context.
- The analysis: `.ai-docs/reports/systems/2026-12-25-full-palette.md`, "Categories" and "The guard"; the plan, `.ai-docs/reports/systems/2026-12-25-full-palette-2.md`.

## Drivers

1. The reader reads the right thing: no ramp that reads as an order, no hue that means a state (the brief of the colour).
2. Everyone can tell the series apart, with no colour too (principle 21).
3. A fault is seen, never silent (principle 11).

## Options

| Option | Right reading | Told apart | Fault seen |
| --- | --- | --- | --- |
| Status quo: the greys alone | equal series get an order they do not have | 0.080 light, 0.048 dark with no colour, in OKLab | nothing to see |
| Four roles that a product reads like any other | no ramp; one line is still the strongest | 0.055 light, 0.041 dark with no colour: worse than the greys | no: a line with a colour alone looks right |
| Four roles that the sheet gives only beside a marker and a name (chosen) | the same | the same, and the marker and the name always | the series is grey among hues |
| The hues of the states | red, ochre and green read as states | close to it | no |

## Decision

- **When**: the roles enter with a signed chart of two to four equal series, and not before (principle 10). Until then they are chosen, drawn and tried in the report, and no file of `tokens/` holds them. The test of the distances between series waits with them: on the greys of today it catches nothing.
- Chosen: `color.data.category.1` to `.4`, hues 245, 110, 340 and 195, which no state has. A product reads one property, `--color-data-category`. The style sheet fills it only in an element with `data-category`, whose direct children are the marker of that place and a name, neither empty nor hidden. Without them it is the grey of that place, `color.data.series.<n>`.
- On paper the four take the four greys; where the system forces its colours, its ink. The resolved views in JSON leave them out.
- They are not equally strong: Lc 27.0 between the strongest and the faintest in light, 25.1 in dark, and the strongest is not the same in the two themes. With no colour only lightness tells them, so equal strength and four that everyone tells apart exclude each other.
- From the states they are clear in typical sight. For a reader with no blue cones rose is 0.020 from the warning in light, and azure 0.014 from the success in dark: the icon and the word tell a state, as today, when the states are as near each other.
- Any two are at least 0.04 apart in OKLab, twice the just noticeable difference, for typical sight, three deficiencies and no colour.
- Why it wins: it is the only one that holds on all three drivers. It costs `:has()` in the style sheet, and three attributes in the markup of a chart.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The greys alone | driver 1 | `series.png` of the report | no page ever had equal series |
| Four plain roles | drivers 2 and 3 | the distances above | a hue were told by everyone |
| The hues of the states | driver 1 | the report of 2026-12-24 | never |
| A property left empty without its marker | driver 3 | the line vanished, and its marks were black on a dark page | never |
| The ink of the text without its marker | driver 1 | Lc 96.8 among lines of 51.6 to 78.6: it read as the subject | the fault had a sign of its own beside it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Peers drawn where one series is the subject | `README.md` starts from the greys | none: a person reads it |
| A marker of the wrong shape, or a name of spaces or with `display="none"` | the table of `README.md` | none: tried, and they pass; a person reads it |
| A grey line among hues is taken for a choice | none | none: said among the costs |
| A browser without `:has()` | the rule is dropped, and the series keeps its grey | inferred, not tried |

## Confirmation

- Once its increments ship: `TestSeriesAmongEqualsTakeAHueWithNoMeaning`, `TestGapsHold` on `told`, the tests of `internal/css` and the two in the browser: fifteen planted faults of the guard, all caught.

## Critique

- Level: full. The crit: `.ai-docs/reports/crits/2026-12-25-design-systems-full-palette.md`, ready with fixes, all made in the second round. Two critics had read the first draft before: their findings on this decision are in the first round, 1 to 3, 5 to 7, 9, and A1 to A4, A9, A12.
- Strongest finding of the crit: "Increment 3 guards the greys against almost nothing new". Accepted: it waits, and ships just before the roles.
- Strongest objection before it: "The equal series are not equal in weight, and the heaviest one changes with the theme". Accepted: the cost is written here and among those to sign. The second: a series without its marker, drawn in ink, read as the subject; it now keeps the grey of its place.

## Consequences

- Until that chart, no page shows a new colour. After it, a chart may have four quiet colours where every chart was grey.
- Three costs, to be signed with that chart: the four are not equally strong, and one line stands out, not the same in light and in dark; with no colour they are nearer to each other than the greys, and with no blue cones two look like a state; a series that lacks its marker or its name turns grey, and nothing says that it is a fault.
- Before 1.0.0 the names can still change; after it, they are a one-way door.

## Revisit when

- `/sistema-progetta` signs a chart of equal series: its increments are `/progetta .ai-docs/reports/systems/2026-12-25-full-palette-2.md 3`, then `4`.
- A study has more than four series, or a program that reads the JSON draws equal series.
