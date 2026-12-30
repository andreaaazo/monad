<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/dtcg

The reader and the writer of the design tokens: a strict subset of DTCG 2025.10 (ADR 0023).
It reads a resolver document with the token files it names, resolves them for one choice of
contexts, and writes a file of colors. It reads nine types of the format: the color, the four of the
text, how a line is drawn, and the three of a motion.

| File | What it holds |
| --- | --- |
| `dtcg.go`, `permutations.go` | what the package gives: `Load`, `Resolve`, `Permutations`, `Declared` |
| `document.go`, `open.go` | the resolver document, and the files it names |
| `tokens.go` | the structure of a token file: groups, members, types |
| `value.go`, `read.go`, `color.go` | the types a value may have, how each is read, and the color |
| `resolve.go` | the merge, the aliases and their types, the parts named by an alias |
| `write.go` | a file of colors |
| `error.go`, `decode.go` | the refusals, their order, and the strict JSON |

## How it works

- **A token holds one `Value`,** one of ten Go types: `Color`, `CubicBezier`, `Dimension`,
  `Duration`, `FontFamily`, `FontWeight`, `StrokeStyle`, `Transition`, `Translucent`,
  `Typography`. No other
  package can write the method that makes one, since it is not exported. A type that embeds one
  of ours still compiles as a `Value`, and is none of the ten. Who wants a color asks for it,
  `color, isColor := token.Value.(dtcg.Color)`, and must say what happens when it is none: with
  one field for each type, a style read as black in silence, tried on `contrast` and on the
  style sheet. `css`, `contrast` and `ramp` refuse it by name.
- **A color with an `alpha` is a type of its own, `Translucent`,** and no field of `Color`: with a
  field, a pair measured on such a ground gave the contrast of a whole one, in silence (tried).
  - Who asks for a `Color` refuses it: `contrast`, an end of `ramp`, `Write`.
  - Who can say the alpha asks `WithAlpha`, which gives 1 for a whole color: `css`, `views`, `roles`.
    Each writes the alpha where it is not 1.
  - A test that skips what is no `Color` skips it in silence, so those of `tokens/` that look at
    every color ask `WithAlpha`.
  - The reader alone keeps the alpha over 0 and under 1: no writer asks again.
- **`Value` is nil when it is not known,** and only `Declared` gives such a token. `Resolve`
  always gives a value.
- A `Token` cannot be compared with `==`: the compiler refuses it, for the bytes it holds, and
  on a list of fonts it would stop the program. Tests use `reflect.DeepEqual`.
- `internal/css/values.go` alone switches on the types: it passes over those with a form of their
  own, and what it cannot write of the rest it refuses by the token. It has a `nolint` for
  `exhaustive`, which asks for pointers that nobody makes. A second one does the same.
  `//sumtype:decl` on `Value` does not help: outside this package the lint then asks for `number`,
  the private type of the height of a line, which nobody there can name (tried).
- `Load(dir, name)` reads everything and refuses every fault of a file. `Resolve(input)`
  merges the sets, then the chosen contexts, in the order of the document, and only then
  follows the aliases: a context that changes a primitive changes each role that names it.
- `Permutations()` resolves every choice of contexts, for what writes them all. "Permutation"
  is the word of the DTCG Resolver. The first modifier changes slowest, and the contexts come
  sorted, so the order is that of the document, never of a map. It is the one list of the
  views: a new context reaches each output by itself.
- **A refusal of `Permutations` names the view first,** `map[medium:slide theme:light]: dtcg: …`:
  a token may be missing in one view alone, and be in the files of another. `Resolve` does not:
  who calls it chose the view.
- `Load` opens the folder with `os.Root`, so a link that leaves it is refused by the
  system, on a real folder in a test. `loadFrom` takes any `fs.FS`, for the fixtures in
  memory; it is not `load`, a name the lint refuses beside `Load`.
- `Declared(dir, name, except...)` gives the tokens as each file writes them, resolving nothing: a
  path of two files comes twice, an alias has no value, nor has a style or a transition that
  names a token in one of its parts, and an alias may name a token that is nowhere. Which token
  a part names is not told: no generator asks. It is for a generator, which must see what names
  a token before that token exists. `except` names the files that a generator makes. None is
  opened, so a broken or absent one is made again, and the output can never be its own input; each
  must be a file the document names, or a mistyped name would let it in. The rule is on names: a
  link to one under another name would be read.
- `Write(name, description, tokens)` gives the bytes of a token file; it writes no file. It
  reads them back with the reader, and compares: each token must come back as given, once.
  This one rule refuses a hue of 360, a token inside another, an alias, whose color is not
  known, a token with `$extensions`, which it does not write, and a path given twice, which
  would keep the last in silence. It writes colors alone, and refuses any other value.
- **What has parts goes one way,** a style and a transition alike: `partKinds` says the type of
  each part, `readParts` reads them, and `fill` puts in the named ones after the merge. So a rule
  on a part is written once. A part must be a `Value`, and the height of a line is a number: so
  `number` is a type too, not exported. No caller meets it, since no token of that type is read.
  The next type with parts takes its line in `partKinds` and in `wholeValues`, and its case in
  `setPart`. `readParts` does not look at what `setPart` answers: with the case forgotten, a part
  written in place is lost and nothing refuses it (tried). A test of the whole value sees it.
- **What `Resolve` gives belongs to the caller.** The bytes of `$extensions` and the lists of
  fonts are copies: `Canonicalize` and `Indent` of `jsontext.Value` rewrite in place, and a
  caller of them would change every later view.
- **The bytes** are the canonical form of RFC 8785, made by `Canonicalize` of
  `encoding/json/jsontext`: it fixes the order of the members, the texts and the numbers.
  It gives no white space: the indent, and the space after a colon, are of the encoder of
  Go. An update of Go that moved them would show in `TestWriteGivesTheWholeFile`, and
  making the file again would settle it.
- Each token file is valid alone: a type comes from a group of the same file, never of
  another. So a file can be read and checked by itself.
- It names no token, role or theme of Armorer: it is mechanism only (principle 12).
- Every refusal is an `*Error` with one `Kind`, the file, the place and the detail; that of
  `Permutations` holds it inside, for `errors.AsType`.

## The subset

- **Read:** the nine types, as the table below says; aliases in braces; `$root`; `$type`
  inherited from a group; `$description`; the `$extensions` of a token; `$schema`, absent or
  equal to the official address of its kind of file. `$defs` is ignored, as the Resolver asks
  (4.5).
- **Refused as `Unsupported`,** with the name of the feature, whatever is valid DTCG and no file
  of ours uses: the other types and colour spaces, an `alpha` of 0 or 1, with its number in place of
  a name, `hex`, `none`, a font or a weight as a text, a line as an object, a time in seconds,
  `$extends`, the `$extensions` of a group or of a whole file, which `Resolve` has nowhere to give, a
  `$ref` in a token, a `$deprecated` that is not the one of an old name ("Old names");
  tokens, sets and modifiers written inside the document; a set named as a source; members
  beside a `$ref`; an address, a fragment, a pointer to anything but a set or a modifier, or one
  with `~`.
- **An `alpha` is over 0 and under 1** (ADR 0151), though no file of `tokens/` has one yet. At 1 the
  color is whole, and says so by having none; at 0 there is no color.
- **The eight names of a line enter together,** though no file of `tokens/` has a line yet, the
  signed ones use `dashed` alone, and ADR 0023 refuses each unused feature. They are one closed
  list: a reader of `dashed` alone lists the other seven too, to tell a word not used from a
  wrong one.
- **A time in seconds is valid, and left out on purpose** (the manager session decided, delegated
  by the user): no file of ours has one, and ADR 0023 refuses each unused feature by its name. So a
  `Duration` is one number of milliseconds, and two of them compare as they are. The first file in
  seconds changes it, by the decimal it writes: `1.005 * 1000` is 1004.9999999999999 in a float.
- **Stricter than DTCG, on purpose,** since each would give a wrong colour in silence:
  - a token that two files of the sets declare: the order of the files would decide;
  - a set after a modifier: it would undo the chosen theme;
  - a set or a modifier the order does not name: it would do nothing;
  - an alias in a group of another type than its target ("Aliases and their types").
- A `null` is `MemberType` wherever it stands but inside `$defs`: `encoding/json/v2` reads
  it as an absent member, so with `"dark": null` the dark theme would change nothing.
- A name listed twice in the order is `DuplicateName`, also when a set and a modifier share
  it: "It is only invalid to duplicate a name inside the resolutionOrder array" (Resolver,
  4.1.6.1). That it covers references is our reading of that note.
- A `$ref` is read as a URI: `%2e%2e/` is `../`, and a query makes it an address. An empty
  query and a final slash are dropped, so `base.json?` and `base.json/` are `base.json`.
- A space inside the braces of an alias is a part of the name: `{ red }` is not `red`.

## The types

| Type | What is read | What is refused |
| --- | --- | --- |
| `color` | OKLCH, three components, and an `alpha` where it lets something through | a component outside its range, an `alpha` under 0 or over 1: `Range`; an `alpha` of 0 or 1: `Unsupported`; an alias as an `alpha`: `MemberType` |
| `cubicBezier` | a list of four numbers, `x1`, `y1`, `x2`, `y2` | an x under 0 or over 1: `Range`; more or fewer than four: `InvalidValue` |
| `dimension` | a `value`, a number, and a `unit`, `px` or `rem` | another unit: `InvalidValue` |
| `duration` | a `value`, a number, and the `unit` `ms` | the unit `s`: `Unsupported`; any other: `InvalidValue` |
| `fontFamily` | a list of one name or more, in its order | a text: `Unsupported`; an empty list, or an alias inside it: `InvalidValue` |
| `fontWeight` | a number from 1 to 1000 | outside: `Range`; one of the 18 words of the format: `Unsupported`; any other text, as `"Bold"` or `"400"`: `InvalidValue` |
| `strokeStyle` | one of the eight names of the format, as `dashed` | an object, with the lengths of its dashes: `Unsupported`; any other text, as `"none"` or `"hidden"` of a style sheet: `InvalidValue` |
| `transition` | its three members, `duration`, `delay` and `timingFunction`, each a value or an alias | each fault of its parts |
| `typography` | its five members, each a value or an alias; `lineHeight` a number | each fault of its parts |

- A member left out is `MissingMember`, one more `UnknownMember`, one of another JSON type
  `MemberType`.
- **A family as a text is valid, and left out on purpose:** our files never use it, and with
  the braces forgotten `"primitive.family.inter"` would become a font. In a list the same slip
  is read as a font, since a list holds names as they are written; `[""]` is one too.
  `TestFacesAreTheOnesOfTheProject`, in `tokens/`, stops both in a primitive, and
  `TestStylesAliasTheirFaceAndTheirWeight` in a style.
- Nothing is refused for taste: a size or a time under 0 is read, and the two y of a curve are
  any number. A style sheet drops a declaration whose duration is under 0, so a test of the
  tokens refuses one (`.ai-docs/code/tokens/tests.md`, "The motion"). A number that no
  float holds, as `1e999`, is `Range`, at its part.
- **A line as an object is never read as the nearest name.** The format lets a tool that shows
  or exports a line do so ("Fallbacks" of "Stroke style"); in a reader it would change the line
  and tell nobody. No file of ours has one, and a border of CSS cannot draw it.
- **`readToken` reads a line, not `readValue`:** a line is part of no type we read, and in
  `readValue` its words need a case before the one of the texts. `readValue` reads what can be a
  part, and holds what is the same for each type: an alias, a `$ref`, another JSON type. The rest
  is in `readKind`, since in one function they pass the complexity that the lint allows, 10.
- `lineHeight` as an alias always ends in a refusal, since no `number` is read yet.
- **Where a fault points:** a wrong value, at its part, `type.body.fontSize.unit`; a member of
  the wrong JSON type, missing or unknown, at what holds it, `type.body`, with the name of the
  member as the detail. A curve is judged whole, at the curve: its numbers have no path.

## Aliases and their types

- **A token that has a type, its own or that of its group, must end on a value of that type,**
  and so must each part of a style or a transition. Otherwise it is `TypeMismatch`, at the token
  or the part that names the wrong one. An alias with no type takes the one of its target.
- **For an alias with no type of its own, in a group that has one, this is stricter than the
  format.** "Type" of the design token lets the target win: the type "MUST be determined as
  follows", first "If the token's value is a reference, then its type is the resolved type of
  the token being referenced", and only "Otherwise" the group. "Type Inheritance" of the groups
  lists the token, then the group, and names no reference. So we refuse a file that the first
  text takes, to tell a color slipped into a group of sizes where it is written. When the
  community group settles it for the target, the rule relaxes and no file breaks.
- `Resolve` finds it, after the merge: the target can come from another file, or change with a
  context. The named parts are filled then too.
- **`$extensions` are the bytes of the file,** as the format asks of data a tool does not
  understand: decoded, `9007199254740993` becomes another number. The reader reads no key of
  them.
- **They belong to the token that writes them.** A context that replaces a token replaces its
  extensions too, and **an alias does not take those of its target**: an alias of a style has
  the style, and none of its extensions. Who reads them follows `Alias`.

## Old names

- **An old name is a token whose whole value is an alias, with a `$deprecated` that names that alias
  between braces** (ADR 0162): `{"$value": "{new}", "$deprecated": "Use {new}."}`. The words name a role
  without its `$root`, as products do, and nothing else in braces. `Token.Deprecated` holds them, and is empty for a name in use.
- Any other `$deprecated` is `Unsupported`: `true`, `false`, no words, words that name another token, one
  more or none, a value of its own, a group. The format takes them all; a product would learn that a name is old
  and not what to take, or would be sent to the wrong one.
- `$extensions` beside it are `Unsupported` too: they would be dropped, since the writers take those of the
  new name.
- **Nothing may name an old name,** in use or old, whole or as a part: `Resolve` refuses it as `Unsupported`, "an alias of the
  old name …". So there is no chain, and an old name can go with no other token to change.
- The two valid fixtures of the suite, `deprecated-boolean` and `deprecated-string`, have values of their
  own, so they stay `Unsupported`.
- A name that goes with nothing in its place is refused: the first one opens this.

## The order of the refusals

- A file with several faults names one: first its structure, then what is unsupported,
  then `Escape`, `MissingType` and `Range`. So a fault is not hidden by a feature the
  reader lacks, and a value is judged only in a file it can read.
- `MissingType` comes after the unsupported members, because a type can come through
  `$extends`; and a `$ref` as a value with no type is `Unsupported`, since the type is that
  of its target.
- The whole document is judged before any token file opens.
- An unknown `$` member is `UnknownMember` on a token and `InvalidName` in a group, where
  it reads as a name.

## The tests

- `internal/dtcg/testdata/dtcg-2025.10/` is the official test suite, byte for byte, at the
  commit in `.ai-docs/sources.md`; a test compares its digest. Never format it or edit it.
- `internal/dtcg/testdata/dtcg-2025.10.expected.json` is ours: how each fixture must end.
  A row is written from the purpose its fixture states, never copied from what the code
  answers.
- A row may not refuse a valid fixture for a fault, nor accept an invalid one. That does
  not make an edited row safe: a fixture whose rule is deleted can fall to another
  `Unsupported`, and a new row would hide it.
- **What the suite does not prove.** Of its 147 invalid fixtures 73 end on their own fault and
  74 on a feature outside the subset; of its 103 valid ones 25 are accepted. Its four valid
  styles are refused, for a family as a text, and two valid times, in seconds. It holds no
  input. So each rule has a fixture of ours too, with that fault alone.
- `read_test.go` holds the types of the text and of a line, the aliases of the parts, the type
  rule and `$extensions`; the colors stay in `tokens_test.go`, and the times, the curves and the
  transitions are in `transition_test.go`. Its list of fonts is in an order that no sort gives.
- To widen the subset: change the rows of the fixtures it reaches first, from their
  purpose, then the code.

## Open points

- No test makes the folder fail to close, nor sees one left open.
- `Write` handles an error of `Canonicalize` that nothing can cause today: its input was
  just made by `json.Marshal`.
- These checks can go, each alone, with no test failing, since what is left ends in the same
  refusal: that a value is a color, in `Write`, which the reading back finds too; a missing
  `value`, `unit` or part, and what is left of a curve that is no list, each a second fault
  behind the first; the JSON type of the height of a line, in `readValue`, which `readNumber`
  finds too; a `null` in a list of fonts, which the next check calls the same; what is no object,
  in `isReference`.
- No test sees the name that `number` gives to its type, nor whether the height of a line is taken
  from a token that it names: both wait for the first reader of `number`.
- A ninth name added to the list of the lines is seen by no test, until a file of tokens uses
  it: then the official schema refuses it, in the tests of `tokens/`.
- **No check looks for a race.** The tests of `tokens/` load its document once and resolve it at the
  same time, since `Resolve` changes nothing in it and gives values of its own. A change that gives
  other tokens afterwards is seen, here and there. One that writes the same value again is not seen in a
  field; in a map of the tokens Go may stop all the tests of `tokens/`, "fatal error: concurrent map
  writes", at every run or at random, and names no test. No task runs the race detector: run it by hand on
  such an error, `go test -race ./tokens`. With the tests that open a browser left out, it found nothing on
  2026-12-30. A test holds that two inputs share no list of files.
