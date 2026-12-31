// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package docs

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

// Canvas is a page to copy: its medium, the look it is always drawn with, the results it shows,
// the styles of its texts, what paper does with each of its grounds, and what it takes from no
// token. Its page gives some values of the
// tokens and
// names some parts to set.
type canvas struct {
	styles   map[string]string
	grounds  map[string]string
	medium   result.Medium
	root     string
	measures []string
	own      []string
	values   int
	parts    int
}

// Laid is where a result stands on its canvas, as the browser measures it, in pixels.
type laid struct {
	Away     []float64 `json:"away"`
	Other    []float64 `json:"other"`
	Capital  float64   `json:"capital"`
	Claim    float64   `json:"claim"`
	Foot     float64   `json:"foot"`
	Highest  float64   `json:"highest"`
	Hits     int       `json:"hits"`
	Label    float64   `json:"label"`
	Past     float64   `json:"past"`
	Run      float64   `json:"run"`
	Value    float64   `json:"value"`
	Wide     float64   `json:"wide"`
	Wrapping int       `json:"wrapping"`
}

// Shown is what a canvas says and draws of a result. A mark is its class, its lane and its value.
type shown struct {
	Alternative string   `json:"alternative"`
	Claim       string   `json:"claim"`
	Zero        string   `json:"zero"`
	Ends        []string `json:"ends"`
	Label       []string `json:"label"`
	Marks       []string `json:"marks"`
	Values      []string `json:"values"`
	Lanes       float64  `json:"lanes"`
}

// Findings gives a script the part of a page that holds each result.
const findings = `
		const found = all("section").length ? all("section") : [document.body];`

func TestACanvasPrintsOnTheSizeOfItsMedium(t *testing.T) {
	t.Parallel()

	for name, held := range canvases() {
		lengths := lengthsOn(t, held.medium)

		paper := fmt.Sprintf("@page { size: %s %s; margin: 0; }",
			inPixels(lengths["layout.canvas.width"]), inPixels(lengths["layout.canvas.height"]))

		content := strings.Join(strings.Fields(read(t, name+".html")), " ")
		if !strings.Contains(content, paper) {
			t.Errorf("%s.html does not print on %s", name, paper)
		}
	}
}

func TestACanvasPrintsTheGroundsThatItsPageKeeps(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		got := *evaluateOn[map[string]string](t, name+".html", `
			return Object.fromEntries(all("*").map((part) => [part, getComputedStyle(part)]).filter(
				([, { backgroundColor }]) => backgroundColor !== "rgba(0, 0, 0, 0)").map(
				([part, style]) => [part.className || part.localName, style.printColorAdjust]));`)
		if !maps.Equal(got, held.grounds) {
			t.Errorf("%s.html has grounds that a print keeps, exact, or leaves out, economy: %q, "+
				"want %q", name, got, held.grounds)
		}
	})
}

func TestACanvasTakesItsMeasuresFromTheTokens(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		own, wrong := setIn(read(t, name+".html"), lengthsOn(t, held.medium))
		if !slices.Equal(own, held.own) {
			t.Errorf("%s.html has %q of no token, want %q", name, own, held.own)
		}

		if len(wrong) != 0 {
			t.Errorf("%s.html gives %s", name, strings.Join(wrong, "; "))
		}
	})
}

func TestTheLabelOfACanvasBreaksAsItsStyle(t *testing.T) {
	t.Parallel()

	wrap := regexp.MustCompile(`"wrap":\s*"([a-z]+)"`)

	for _, medium := range []result.Medium{result.Cover, result.Sheet, result.Slide} {
		held := string(tokensOn(t, medium)["type.proof"].Extensions)
		label := regexp.MustCompile(`(?s)\n +\.label \{([^}]*)\}`).
			FindStringSubmatch(read(t, string(medium)+".html"))

		asked := wrap.FindStringSubmatch(held)
		if label == nil || asked == nil ||
			!strings.Contains(label[1], " text-wrap-style: "+asked[1]+";") {
			t.Errorf("the label of %s.html is %q, its style asks for %s", medium, label, held)
		}
	}
}

func TestThePageOfACanvasGivesTheValuesOfItsTokens(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		given, values := 0, lengthsOn(t, held.medium)

		for _, row := range regexp.MustCompile("(?m)^\\| [^|]+ \\| ([^|]*`[^|]*) \\| ([^|]+) \\|$").
			FindAllStringSubmatch(pages(t)[name+".md"], -1) {
			want := make([]string, 0, 1)
			for sum := range strings.SplitSeq(row[1], ", ") {
				value := inPixels(worked(t, sum, values))
				want = append(want, strings.Replace(value, "px", " px", 1))
			}

			if got := strings.Split(row[2], ", "); !slices.Equal(got, want) {
				t.Errorf("%s.md gives %s %q, the tokens %q", name, row[1], got, want)
			}

			given += len(want)
		}

		if given != held.values {
			t.Errorf("%s.md gives %d values, want %d", name, given, held.values)
		}
	})
}

func TestThePageOfACanvasNamesWhatACopySets(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		content := read(t, name+".html")

		_, told, _ := strings.Cut(pages(t)[name+".md"], "## Copy it")

		named := regexp.MustCompile("`((?:--)?[a-z-]+)`").FindAllStringSubmatch(told, -1)
		if len(named) != held.parts {
			t.Errorf("%s.md names %q, want %d parts of its copy", name, named, held.parts)
		}

		for _, part := range named {
			set := regexp.MustCompile(`(class="([a-z]+ )*|<|[;"{\s])` + part[1] + `[\s">:=]`)
			if !set.MatchString(content) {
				t.Errorf("%s.md names %s, which is not in %s.html", name, part[1], name)
			}
		}
	})
}

func TestACanvasSetsItsWordsInTheStylesOfItsMedium(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		styles, want := stylesOn(t, held.medium), make(map[string]string)

		for selector, style := range held.styles {
			path, isHeavier := strings.CutSuffix(style, ", heavier")
			if want[selector] = styles[path]; isHeavier {
				weight := numberIn(t, pages(t)[name+".md"], `at weight (\d+)`)
				want[selector] = strings.Replace(
					styles[path],
					" 400 ",
					fmt.Sprintf(" %v ", weight),
					1,
				)
			}
		}

		selectors, err := json.Marshal(slices.Collect(maps.Keys(want)))
		if err != nil {
			t.Fatal(err)
		}

		got := *evaluateOn[map[string]string](t, name+".html", styleOf+`
			return Object.fromEntries(`+string(selectors)+`.map(
				(selector) => [selector, [...new Set(all(selector).map(style))].join()]));`)
		if !maps.Equal(got, want) {
			t.Errorf("%s.html sets its words in\n%q\nthe tokens in\n%q", name, got, want)
		}
	})
}

func TestACanvasIsDrawnInItsOneLookWithOneNode(t *testing.T) {
	t.Parallel()

	for name, held := range canvases() {
		said := regexp.MustCompile(`is always (light|dark)(?:, in the context ([A-Z][a-z]+))?`).
			FindStringSubmatch(inOneLine(t, name+".md"))
		if len(said) == 0 {
			t.Fatalf("%s.md does not say in which look it is always drawn", name)
		}

		look := strings.TrimSuffix(fmt.Sprintf("data-theme=%q data-context=%q", said[1],
			strings.ToLower(said[2])), ` data-context=""`)

		content := read(t, name+".html")
		if look != held.root || !strings.Contains(content, `<html lang="en" `+look+">") {
			t.Errorf("%s.html, or its page, is not of the one look %s", name, held.root)
		}

		if nodes := strings.Count(content, `class="node"`); nodes != 1 {
			t.Errorf("%s.html has %d nodes, want 1", name, nodes)
		}
	}
}

func TestACanvasSaysWhatTheReaderOfItsResultSays(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		for index, said := range shownOn(t, name) {
			piece := &result.Piece{Claim: said.Claim, Zero: []string{said.Zero}}

			if held.medium == result.Cover {
				piece.Proof = strings.Split(said.Label[0], "\n")
				piece.Label = strings.Split(said.Label[1], "\n")
				piece.Zero = append(piece.Zero, "0")
			} else {
				piece.Proof, piece.Label = said.Label[:1], said.Label[1:5]
			}

			saysItsResult(t, name+".html", measured(t, held.measures[index]), held.medium, piece)
		}
	})
}

func TestACanvasDrawsWhatItsStudyMeasured(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		for index, got := range shownOn(t, name) {
			want := drawingOf(measured(t, held.measures[index]))
			if math.Abs(got.Lanes-want.Lanes) > 0.2 {
				t.Errorf("%s.html has %.2f lanes, want %v", name, got.Lanes, want.Lanes)
			}

			got.Claim, got.Label, got.Zero, got.Lanes = "", nil, "", want.Lanes
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s.html draws\n%+v\nthe result asks\n%+v", name, got, want)
			}
		}
	})
}

func TestTheTieOfACanvasJoinsItsLevels(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		lengths := lengthsOn(t, held.medium)
		column := lengths["layout.margin"] + lengths["layout.claim"]
		node, thin := lengths["mark.node"], lengths["mark.tie"]

		for index, tie := range *evaluateOn[[]map[string]float64](t, name+".html", findings+`
			const middle = ({ left, right }) => (left + right) / 2;
			return found.map((part) => {
				const [fall, node, step, label] = [".fall", ".node", ".step", ".label"].map(
					(selector) => part.querySelector(selector));
				const levels = [...part.querySelectorAll(".level")].map(box);
				const high = Math.min(...levels.map((level) => level.top));
				const low = Math.max(...levels.map((level) => level.bottom));
				const ends = (part) => [box(part).top - high, box(part).bottom - low];
				const turned = step?.cloneNode();
				turned?.style.setProperty("--value", step.style.getPropertyValue("--to"));
				turned?.style.setProperty("--to", step.style.getPropertyValue("--value"));
				if (turned) step.after(turned);
				return {
					axis: middle(box(fall)), label: box(label).left,
					ends: box(fall).bottom - (step ? high : low),
					short: Math.max(...levels.map(
						(level) => Math.abs(level.right - middle(box(fall))))),
					...(node && { node: middle(box(node)), foot: box(fall).top - middle({
						left: box(node).top, right: box(node).bottom }) }),
					...(step && { step: middle(box(step)), wide: box(step).width,
						off: Math.max(...[...ends(step), ...ends(turned)].map(Math.abs)) }),
				};
			});`) {
			want := map[string]float64{
				"axis": column + 1.5*node, "label": column + 3*node, "ends": 0, "short": 0,
				"node": column + 1.5*node, "foot": 0,
				"step": column + 1.5*node, "wide": 4 * thin, "off": 0,
			}
			for part, value := range tie {
				if math.Abs(value-want[part]) > thin {
					t.Errorf("%s.html, tie %d: %s is %.1f px, want %.1f", name, index, part,
						value, want[part])
				}
			}
		}
	})
}

func TestACanvasTakesTheLargestScaleThatItsPageAllows(t *testing.T) {
	t.Parallel()

	const toClaim = `(?:between its claim and its|from the claim to the)`

	onEach(t, func(t *testing.T, name string, _ canvas) {
		t.Helper()

		page := inOneLine(t, name+".md")
		white := numberIn(t, page, `(\d+) px `+toClaim+` highest word`)
		bare := numberIn(t, page, `(\d+) px `+toClaim+` highest run`)

		lift := numberIn(t, read(t, name+".html"), `--above-a-line: (\d+)px`)
		if !near(white-bare, lift) {
			t.Errorf("%s.md leaves %v px to a word and %v to a run, want %v between them",
				name, white, bare, lift)
		}

		for index, part := range *laidOn(t, name) {
			room := min(part.Highest-white, part.Run-bare) - part.Claim
			if room < 0 || room >= part.Value/100 {
				t.Errorf("%s.html leaves %.1f px too many under claim %d, want less than %.2f",
					name, room, index, part.Value/100)
			}
		}
	})
}

func TestACanvasKeepsItsTextInItsColumns(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, held canvas) {
		t.Helper()

		lengths := lengthsOn(t, held.medium)
		edge := lengths["layout.canvas.width"] - lengths["layout.margin"]

		for index, part := range *laidOn(t, name) {
			if part.Past > edge || part.Wide > lengths["layout.claim"] {
				t.Errorf("%s.html, result %d: its label ends at %.0f px, its claim is %.0f px wide",
					name, index, part.Past, part.Wide)
			}

			if part.Label > part.Foot+0.1 {
				t.Errorf("%s.html, label %d: it ends %.1f px under its drawing",
					name, index, part.Label-part.Foot)
			}
		}
	})
}

func TestAWordOfACanvasStandsByItsLevel(t *testing.T) {
	t.Parallel()

	const farthest = 2.9

	onEach(t, func(t *testing.T, name string, _ canvas) {
		t.Helper()

		far := numberIn(t, inOneLine(t, name+".md"), `at most (\d+) px from (?:its|the) level`)

		for index, part := range *laidOn(t, name) {
			if want := math.Round(farthest * part.Capital); far != want {
				t.Errorf("%s.md keeps a word %v px from its level, want %v", name, far, want)
			}

			if strays := part.strays(far); len(strays) != 0 {
				t.Errorf("%s.html, drawing %d: %s", name, index, strings.Join(strays, "; "))
			}
		}
	})
}

func TestACanvasTakesTheColorsThatThePageOfResultsGives(t *testing.T) {
	t.Parallel()

	for name := range canvases() {
		takesTheColorsOfResults(t, name+".html")
	}
}

func TestTheWordsOfACanvasStandClear(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, _ canvas) {
		t.Helper()

		for index, part := range *laidOn(t, name) {
			if part.Hits != 0 || part.Wrapping != 0 {
				t.Errorf("%s.html, drawing %d: %d words over a run or a word, %d that can break",
					name, index, part.Hits, part.Wrapping)
			}
		}
	})
}

func TestACanvasIsDrawnAsItsPicture(t *testing.T) {
	t.Parallel()

	onEach(t, func(t *testing.T, name string, _ canvas) {
		t.Helper()

		isDrawnAs(t, name+".html", name+".png")
	})
}

func canvases() map[string]canvas {
	return map[string]canvas{
		"cover": {
			medium: result.Cover, measures: []string{upload}, values: 19, parts: 11,
			root:    `data-theme="dark" data-context="brand"`,
			own:     []string{"above-a-line", "height-of-one", "white-before"},
			grounds: map[string]string{"html": "exact", "node": "exact"},
			styles: map[string]string{
				"h1":                          "type.claim.2",
				".label > p:not(:last-child)": "type.proof",
				".label > :last-child":        "type.heading",
				".unit":                       "type.data",
				".over, .under":               "type.data, heavier",
			},
		},
		"sheet": {
			medium: result.Sheet, measures: []string{upload, lookup}, values: 18, parts: 10,
			root: `data-theme="light"`,
			own: []string{
				"above-a-line", "finding", "finding", "finding", "height-of-one",
				"height-of-one", "white-before", "white-before",
			},
			grounds: map[string]string{"html": "economy", "node": "exact"},
			styles: map[string]string{
				"h1":           "type.title",
				"h2":           "type.claim.2",
				".label p":     "type.proof",
				"h3, strong":   "type.heading",
				".name, .unit": "type.data",
				".value":       "type.data, heavier",
			},
		},
	}
}

func drawingOf(reading *result.Reading) shown {
	digits := 0
	if strings.Contains(number(reading.Groups[0].Level), ".") {
		digits = 2
	}

	levels := make([]string, 0, len(reading.Groups))
	told := make([]string, 1, len(reading.Groups)+1)
	told[0] = "On one zero, in " + reading.Result.Unit + "."
	drawing := shown{Lanes: 1}

	for index := range reading.Groups {
		group := &reading.Groups[index]
		first, listed := int(drawing.Lanes)-1+index, make([]string, 0, len(group.Runs))
		level, value := number(group.Level), group.Level.FloatString(digits)
		drawing.Marks = append(drawing.Marks, fmt.Sprintf("level %d %s", first, level))

		for lane, run := range slices.SortedFunc(slices.Values(group.Runs), (*big.Rat).Cmp) {
			listed = append(listed, number(run))
			drawing.Marks = append(drawing.Marks,
				fmt.Sprintf("run %d %s", first+lane, number(run)))
		}

		drawing.Lanes += float64(len(group.Runs))
		drawing.Values = append(drawing.Values, value)
		levels = append(levels, level)
		told = append(told, fmt.Sprintf("%s, from the lowest: %s; %s %s.", group.Thing.Name,
			strings.Join(listed, ", "), reading.Result.Statistic, value))
	}

	drawing.Alternative = strings.Join(told, " ")
	if drawing.Ends = levels[:1]; reading.Verdicts[reading.Lead].Why == result.Holds {
		drawing.Ends = []string{levels[1], strings.Join(levels, " ")}
	}

	return drawing
}

func onEach(t *testing.T, try func(t *testing.T, name string, held canvas)) {
	t.Helper()

	for name, held := range canvases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			try(t, name, held)
		})
	}
}

func inPixels(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) + "px" }

// Strays gives the words that stand too far from their level, on it, or no nearer to it than to
// the line of the other.
func (part *laid) strays(far float64) []string {
	words := make([]string, 0)

	for word, away := range part.Away {
		if away <= 0 || away > far || away >= part.Other[word] {
			words = append(
				words,
				fmt.Sprintf("word %d is %.1f px from its level, %.1f from the other",
					word, away, part.Other[word]),
			)
		}
	}

	return words
}

func isDrawnAs(t *testing.T, page, picture string) {
	t.Helper()

	content, err := openPage(t, page).Capture()
	if err != nil {
		t.Fatal(err)
	}

	got, kept := decoded(t, content), decoded(t, []byte(read(t, picture)))
	if reflect.DeepEqual(got, kept) {
		return
	}

	err = os.WriteFile(filepath.Join(t.ArtifactDir(), picture), content, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	t.Errorf("%s is not drawn as %s: %s. Draw it again on another machine, with the browser of "+
		"mise.toml: go test ./docs -run '%s' -artifacts -outputdir <a folder>. If that is red "+
		"too, look at the new picture and put it in the place of the old one. If it is green, the "+
		"page is right, and the first machine draws it otherwise",
		page, picture, differences(got, kept), t.Name())
}

func laidOn(t *testing.T, name string) *[]laid {
	t.Helper()

	return evaluateOn[[]laid](t, name+".html", findings+`
		const off = (word, line) => Math.max(word.top - line.bottom, line.top - word.bottom, 0);
		const across = (one, other) => one.left < other.right && one.right > other.left;
		const hit = (one, other) => across(one, other) && off(one, other) === 0;
		const inked = (part) => {
			const range = document.createRange();
			range.selectNodeContents(part);
			const { left, right } = range.getBoundingClientRect(), { top, bottom } = box(part);
			return { left, right, top, bottom };
		};
		return found.map((part) => {
			const inside = (selector) => [...part.querySelectorAll(selector)];
			const claim = inked(inside("h1, h2").at(-1)), zero = inked(inside(".unit")[0]);
			const words = inside(".drawing > :is(.value, .name, .over, .under)").map(inked);
			const levels = inside(".level").map(box), runs = inside(".run").map(box);
			const first = runs[runs.length / 2 - 1].right;
			const own = words.map((word) => +(word.left > first));
			return {
				capital: zero.bottom - zero.top, claim: claim.bottom,
				wide: claim.right - box(inside(".zero")[0]).left,
				highest: Math.min(...words.map((word) => word.top)),
				run: Math.min(...runs.map((run) => run.top)),
				value: Math.max(...inside(".level").map(
					(level) => level.style.getPropertyValue("--value"))),
				foot: box(inside(".zero")[0]).bottom,
				label: box(inside(".label > :last-child")[0]).bottom,
				past: Math.max(...inside(".label > p").map((row) => inked(row).right)),
				away: words.map((word, index) => off(word, levels[own[index]])),
				other: words.map((word, index) => across(levels[1 - own[index]], word)
					? off(word, levels[1 - own[index]]) : 1000),
				hits: [...words, zero].filter((word, index, every) => [...runs, ...every].some(
					(other) => other !== word && hit(word, other))).length,
				wrapping: inside(".drawing > span").filter(
					(word) => getComputedStyle(word).whiteSpace !== "nowrap").length,
			};
		});`)
}

// SaysItsResult wants a piece to be, word for word, one of the forms that its result has on a
// medium.
func saysItsResult(
	t *testing.T, where string, reading *result.Reading, medium result.Medium, piece *result.Piece,
) {
	t.Helper()

	forms, err := reading.Pieces(medium)
	if err != nil {
		t.Fatal(err)
	}

	said, known := fmt.Sprintf("%q", *piece), make([]string, 0, len(forms))
	for index := range forms {
		known = append(known, fmt.Sprintf("%q", forms[index]))
	}

	if !slices.Contains(known, said) {
		t.Errorf("%s says\n%s\nits result says one of\n%s", where, said, strings.Join(known, "\n"))
	}
}

func measured(t *testing.T, measure string) *result.Reading {
	t.Helper()

	study, _ := studied(t, measure)

	written, err := json.Marshal(study)
	if err != nil {
		t.Fatal(err)
	}

	return judge(t, string(written))
}

// SetIn gives the measures that a page sets of no token, and those that it sets to another value
// than their token.
func setIn(content string, lengths map[string]float64) (own, wrong []string) {
	values := make(map[string]string)
	for path, value := range lengths {
		values[strings.ReplaceAll(path, ".", "-")] = inPixels(value)
	}

	for _, set := range regexp.MustCompile(`--([a-z0-9-]+): ([0-9.]+px)[;"]`).
		FindAllStringSubmatch(content, -1) {
		value, isToken := values[set[1]]
		if !isToken {
			own = append(own, set[1])
		} else if set[2] != value {
			wrong = append(wrong, set[1]+" "+set[2]+", the token "+value)
		}
	}

	slices.Sort(own)

	return own, wrong
}

func shownOn(t *testing.T, name string) []shown {
	t.Helper()

	return *evaluateOn[[]shown](t, name+".html", findings+`
		const words = (part) => part.innerText.trim();
		const set = (part, ...names) => names.map(
			(name) => part.style.getPropertyValue(name)).join(" ").trim();
		return found.map((part) => {
			const inside = (selector) => [...part.querySelectorAll(selector)];
			const runs = inside(".run").map(box);
			return {
				alternative: inside("[role=img]")[0].ariaLabel,
				claim: words(inside("h1, h2").at(-1)), zero: words(inside(".unit")[0]),
				ends: inside(".fall, .step").map((end) => set(end, "--value", "--to")),
				label: inside(".label > p, .label h3, .label div > p").map(words),
				marks: inside(".level, .run").map(
					(mark) => mark.className + " " + set(mark, "--at", "--value")),
				values: inside(".value, .over, .under").map(
					(value) => value.firstChild.data.trim()),
				lanes: box(inside(".zero")[0]).width / (runs[1].left - runs[0].left),
			};
		});`)
}
