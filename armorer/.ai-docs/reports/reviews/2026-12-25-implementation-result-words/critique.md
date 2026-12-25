<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the words of a result, 2026-12-25

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-result-words.md`: the brief and the
reply of the mutation trial, word for word, with the home folder written `~`.

## Brief

````text
You run a mutation trial: you make small faults in a change, run its tests, and say which test sees each fault. You change nothing but one scratch copy.

Your scratch copy, already made for you: ~/.claude/jobs/4c8f8c6a/tmp/p3/mutants (a Go module; no git in it). The change under trial is in change.diff there. Read it whole first. It holds: the schema of a measured result (results/result.schema.json: the members `title` and `words`, and the definitions `time`, `rate`, `lasting`, `speeds`, `shares`), the Go reader that refuses by name what leaves it (internal/result/words.go), and their tests (results/*_test.go, results/testdata/). README.md, "A result as data", says the contract in words.

What to do: make SIX small faults, one at a time, each of the kind a tired engineer would make and that prints or lets pass something false: a value changed, a condition inverted or widened, an element left out, two arguments or two branches exchanged, an order of checks changed. Prefer places with a meaning (which unit takes which pair, the figures, the places {word} and {unit}, the shares, the unit as a whole word, the title with two pairs or with a bracket) to plain typos: a script already tried each value, line and pattern alone, so aim at faults that take TWO places together or that a script would not think of, for example the same rule loosened both in the schema and in the reader. At least two of the six change the schema and the reader in the same wrong way. After each fault run the tests, write down the result, and put the file back exactly as it was (keep a pristine copy of each file you touch, and compare with cmp).

The command of the tests, exactly this, from the scratch copy, one at a time (never two together):

export GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache GOMAXPROCS=3
systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -timeout 60s ./internal/result ./results

Exit 137 or 124 means the fault was seen (it never ended, or took the memory): do not repeat it. Run the tests once with no fault first: they must pass.

Rules: never write outside that scratch copy; do not read or write in ~/Dev; no WebFetch and no web; no git; do not launch other agents; run nothing longer than that command; stop only processes you started. The machine is shared and busy.

Return, for each fault: the file and line, the exact change (before and after), what false thing it lets through or refuses with one example input, and the test that failed with its message in one line, or "survived". For each survivor, write the one input (a line in the style of results/testdata/refused.jsonl or taken.jsonl) that would kill it. If you noticed, while reading, a sentence of README.md or of a schema description that the code does not do, add it at the end with the input that shows it. Nothing else.
````

It stopped once, before any fault, because the login of the session had ended. It was sent on with:

````text
The login works again: go on with the mutation trial from where you stopped. First check with cmp that each file you may have touched in your scratch copy is as it was (your pristine copies), run the tests once with no fault, then make the six faults. The rules and the form of the answer are those of the first message. Keep it under about ten minutes.
````

## Reply

````text
All six faults survived. With no fault the tests pass, both before the trial and after it. Every file I touched is back as it was (`cmp`), and my helper folder is gone.

I ran every killing line below: with no fault the tests pass, and with its own fault they fail. Paths are under ~/.claude/jobs/4c8f8c6a/tmp/p3/mutants, and line numbers are those of the untouched files.

I aimed at places where I saw no case, so six out of six does not measure how strong the suite is overall.

## Faults 1 to 3: schema and reader changed in the same wrong way

**1. `{unit}` may stand before `{word}`: survived**
- internal/result/words.go:73, `wordThenUnit`
  - before: `^[^{}]*\{word\}[^{}]*(\{unit\}[^{}]*)?$`
  - after: `^[^{}]*(\{unit\}[^{}]*)?\{word\}[^{}]*(\{unit\}[^{}]*)?$`
- results/result.schema.json:694: the same change in the pattern of `difference`.
- Lets through `{unit} {word} to read a file`, which prints "MiB/s slower to read a file". It also lets `{unit}` stand twice, once on each side.
- Killed by, in refused.jsonl:
```
{"name": "the unit before the word", "of": "read", "at": "/words/difference", "want": "place", "to": "{unit} {word} to read a file"}
```

**2. A stray `]` after the pair of a title: survived**
- internal/result/words.go:301
  - before: `strings.ContainsAny(around, "[]")`
  - after: `strings.Contains(around, "[")`
- results/result.schema.json:592, end of the pattern of `holds`
  - before: `\\][^\\[\\]]*)$`
  - after: `\\][^\\[]*)$`
- Lets through `monados reads a file [faster|slower]]`, which prints a bracket. The two bracket cases of today both have a `[` before the pair.
- Killed by, in refused.jsonl:
```
{"name": "a title with a bracket after its two words", "of": "read", "at": "/title", "want": "place", "to": {"holds": "monados reads a file [faster|slower]]"}, "field": "/title/holds"}
```

**3. Short and long only of a time, instead of "unless the unit is a rate": survived**
- internal/result/words.go:456, in `directions`, before the last `return`
  - before: nothing
  - after: `if !times.MatchString(unit) { return pairs }`
- results/result.schema.json:34, `/allOf/0/else/properties/words`, beside `patternProperties`
  - before: nothing
  - after: `"properties": {"ways": {"not": {"const": ["short", "long"]}}}`
- Refuses what README allows: the unit `frames` with fewer and more, short and long. Every case with a unit that is neither time nor rate uses low and high.
- Killed by, in taken.jsonl:
```
{"name": "short and long, of a unit that is neither", "of": "read", "at": "/unit", "to": "frames", "with": {"/phrase": "in the load of a file", "/words/words": ["fewer", "more"], "/words/ways": ["short", "long"]}}
```

## Faults 4 to 6: reader only

**4. The two checks of the figures made one: survived**
- internal/result/words.go:147-163, `checkFigures`
  - before: `refuseFigures(phrases, measured, "the measure")`, then `refuseFigures(result.Title.texts(), named, …)`
  - after: only `refuseFigures(append(phrases, result.Title.texts()...), named, "the measure, a name or a condition")`, with `named` starting from the measure
- Lets a phrase take a figure of a name or of a condition: "in the speed to read 4 files", where 4 is only in the condition "4 GiB".
- Killed by, in refused.jsonl:
```
{"name": "a phrase with the figure of a condition", "of": "read", "at": "/phrase", "want": "typed", "to": "in the speed to read 4 files", "with": {"/conditions/0/short": "4 GiB"}, "alone": true}
```

**5. "Starts with per" widened to "holds per": survived**
- internal/result/words.go:494, `rate`
  - before: `strings.HasPrefix(unit, "per ")`
  - after: `strings.Contains(unit, "per ")`
- With the unit `requests per second`, `difference` and `percent` may leave the unit out as long as `whole` says it. A cover then compares with no unit.
- Killed by, in refused.jsonl:
```
{"name": "a rate in words that a cover leaves out", "of": "read", "at": "/unit", "want": "place", "field": "/words/difference", "to": "requests per second", "with": {"/words/difference": "{word} to read a file", "/words/whole": "{word} requests per second"}, "alone": true}
```

**6. The unit is looked for only at its first occurrence: survived**
- internal/result/words.go:474-491, `standing`
  - before: `if !joins(before) && !joins(after) { return place }`, then `start = place + 1` and round again
  - after: `if joins(before) || joins(after) { return nowhere }`, then `return place`, with `start` gone
- Refuses a right phrase: with the unit `s`, `{word} clocks set in s`, because the first s is inside "clocks".
- Killed by, in taken.jsonl:
```
{"name": "a unit that stands after a word that holds it", "of": "clock", "at": "/words/difference", "to": "{word} clocks set in s", "with": {"/words/percent": "{word} s to set a clock", "/words/whole": "{word} s to set a clock"}}
```

## Sentences that the code does not do

With no fault, the schema and the reader both take each input below.

**`when` is not read for figures or for words of time and speed**
- **Figures:** README says "in the phrase and in `words`, only one of the measure". The schema description of `words` says "No figure that the measure does not hold".
  - `read`, `/words/when`: `{"long": "with 90% of the disk in use", "short": "90%"}`
  - The example `clock` does it too: `when.short` is "1 hour ahead", and its measure says "one hour".
- **Words of time and speed:** README says "The phrase, `words` and the title that holds say these only of a time".
  - `read`, a rate, `/words/when`: `{"long": "at the time of a write", "short": "short wait"}`

**Other sentences**
- **Comparing outside the brackets:** README says "Outside the brackets no word of it compares, but than", and the schema description of `holds` says the same. "longer" is in no list for the text outside the pair. From reading the lists, not run, shorter, sooner, later, larger and smaller are missing too.
  - `read`, `/title`: `{"holds": "monados takes longer, and reads a file [faster|slower]"}`
- **"Type no figure that the result does not hold":**
  - A figure with a point is read as two. `memory`, `/phrase`: `"99.100 reads end within"`, where the measure has 99 and 100.
  - A figure of another script is not seen. `read`, `/phrase`: `"in the speed to read ９ files"`
- **"Each of the three phrases says the unit":** capitals are ignored, so another unit passes.
  - `read` with the unit `MW`, words less and more, ways low and high, and the three phrases `"{word} mW to read"`
- **"Of a share … no phrase has a %":** this holds for the three of `words`, but not for the member `phrase`. It is false only if "phrase" there means that member too.
  - `read` with the unit `%`, words fewer and more, ways low and high, `/phrase`: `"in the % of a file"`
````
