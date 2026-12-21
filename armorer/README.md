<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Armorer

Armorer is the design system for Monad. It connects the personal brand, technical
publications and software through shared decisions about colour, type, layout and
interaction.

The first reference is the existing identity in *Personal Brand → Main* in Figma.
The [logo masters](../assets/logo/source/) and [brand book](../assets/brand-book/)
live alongside this module. Armorer currently documents the foundations. It has no
published token package or component library.

## Design characteristics

The direction in Main is **Controlled Performance**. In the artwork, lines gather
to form the monogram. In a technical document, the reader needs to find the result,
its units and the conditions that produced it. Each context gives emphasis a
different job.

| Context | What draws attention | What to check |
| --- | --- | --- |
| Brand | A single signal in a field of lines | The monogram remains legible when motion stops. Light effects stay in the artwork. |
| Evidence | A result and the comparison that gives it meaning | The reader can find the method, sample size and limitations without decoding colour. |
| Product | The current task and the next available action | Keyboard focus, selection and errors remain distinct when shown together. |

These are contexts of use. Light and dark are separate appearance choices. The
default appearance for Product is open.

## Foundations

- Main pairs DIN Next W1G with headings, Inter with body text and labels, Tiempos
  Text with serif passages and JetBrains Mono with code. The specimens are a
  starting point for testing sizes, weights and line heights in context.

## Proposed first trial

Use the [monados boot benchmark](../monados/docs/benchmarks/boot.md) for all three
examples. Keep the result tied to its source. The measurement ends when the disk
passphrase prompt appears in a virtual machine. Calling it the time to a usable
desktop would change the claim.

1. **Brand** — Make a cover for the benchmark. Give the artwork one focal point.
2. **Evidence** — Set the two medians side by side with units, the sample count,
   the virtual machine setup and the excluded boot menu delay.
3. **Product** — Add a control for choosing a run. Show keyboard focus on one
   option while another is selected. Show what happens when a run cannot load.

Compare the same content in light and dark working windows before choosing a
default. Ask a reader to identify the faster run, say what was measured and
select another run with the keyboard. Record where they hesitate or misread the
result.

## What comes next

1. Confirm the first audience, platform, use case and accessibility criteria.
2. Compare the examples at their intended sizes. Agree on the type hierarchy,
   spacing, neutral surfaces, interaction states and allowed colour pairs together.
3. Define the smallest token schema the examples need. Check references,
   conversions, contrast and state coverage before generating platform values.
4. Build the first control from the approved roles. Test keyboard interaction,
   accessible names and states, then compare the renders with the examples.
5. Before sharing a library, document who reviews changes, how consumers update
   and how a renamed or retired token is replaced.
