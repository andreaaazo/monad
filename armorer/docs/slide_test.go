// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package docs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/andreaaazo/monad/armorer/internal/browser"
	"github.com/andreaaazo/monad/armorer/internal/dtcg"
	"github.com/andreaaazo/monad/armorer/internal/result"
)

const (
	picture     = "slide.png"
	resultsPage = "results.md"
	slide       = "slide.html"
	slidePage   = "slide.md"
)

// Seen is what the slide holds, as the browser reads it. A part is its class, its lane, its value,
// the value it reaches and its words. The room is between the claim and the highest word.
type seen struct {
	Alternative string            `json:"alternative"`
	Claim       string            `json:"claim"`
	Title       string            `json:"title"`
	Zero        string            `json:"zero"`
	Styles      map[string]string `json:"styles"`
	Label       []string          `json:"label"`
	Parts       []string          `json:"parts"`
	Room        float64           `json:"room"`
}

func TestThePageOfASlideGivesTheValuesOfItsTokens(t *testing.T) {
	t.Parallel()

	values, given := lengthsOf(t), 0

	for _, row := range regexp.MustCompile(`(?m)^\| [^|]+ \| ([^|]*`+"`"+`[^|]*) \| ([^|]+) \|$`).
		FindAllStringSubmatch(pages(t)[slidePage], -1) {
		want := make([]string, 0, 1)
		for sum := range strings.SplitSeq(row[1], ", ") {
			want = append(want, strconv.FormatFloat(worked(t, sum, values), 'f', -1, 64)+" px")
		}

		if got := strings.Split(row[2], ", "); !slices.Equal(got, want) {
			t.Errorf("%s gives %s %q, the tokens %q", slidePage, row[1], got, want)
		}

		given += len(want)
	}

	if given != 19 {
		t.Errorf("%s gives %d values, want 19", slidePage, given)
	}
}

func TestThePageOfASlideNamesWhatACopySets(t *testing.T) {
	t.Parallel()

	content := read(t, slide)

	named := regexp.MustCompile("`(--[a-z0-9-]+|@page|aria-label|fonts/[^`]+|tokens/[^`]+)`").
		FindAllStringSubmatch(pages(t)[slidePage], -1)
	if len(named) != 10 {
		t.Errorf("%s names %q, want 10 parts of %s", slidePage, named, slide)
	}

	for _, name := range named {
		if !strings.Contains(content, name[1]) {
			t.Errorf("%s names %s, which is not in %s", slidePage, name[1], slide)
		}
	}
}

func TestTheSlideTakesItsMeasuresFromTheTokens(t *testing.T) {
	t.Parallel()

	content, values := read(t, slide), make(map[string]string)
	for name, value := range lengthsOf(t) {
		values[strings.ReplaceAll(name, ".", "-")] = strconv.FormatFloat(value, 'f', -1, 64)
	}

	paper := fmt.Sprintf("size: %spx %spx;",
		values["layout-canvas-width"], values["layout-canvas-height"])
	if !strings.Contains(content, paper) {
		t.Errorf("%s does not print on the canvas of the tokens, %s", slide, paper)
	}

	own := make([]string, 0)

	for _, set := range regexp.MustCompile(`--([a-z0-9-]+): ([0-9.]+)px;`).
		FindAllStringSubmatch(content, -1) {
		value, isToken := values[set[1]]
		if !isToken {
			own = append(own, set[1])
		} else if set[2] != value {
			t.Errorf("%s gives %s %s px, the token %s", slide, set[1], set[2], value)
		}
	}

	want := []string{"height-of-one", "white-before-9", "above-a-line"}
	if !slices.Equal(own, want) {
		t.Errorf("%s has the measures %q, which are of no token, want %q", slide, own, want)
	}
}

func TestTheSlideShowsTheResultOfItsPage(t *testing.T) {
	t.Parallel()

	reading := judge(t, exampleOf(t))
	shown := look(t)

	if got, want := shown.Title, reading.Title(); got != want {
		t.Errorf("%s has the title %q, the result %q", slide, got, want)
	}

	if len(shown.Label) != 5 {
		t.Fatalf("%s has a label of %d parts, want 5: %q", slide, len(shown.Label), shown.Label)
	}

	err := reading.Check(result.Slide, &result.Piece{
		Claim: shown.Claim, Proof: shown.Label[:1], Label: shown.Label[1:3],
		Zero: []string{shown.Zero},
	})
	if err != nil {
		t.Error(err)
	}

	parts, alternative := drawn(reading)
	if !slices.Equal(shown.Parts, parts) {
		t.Errorf("%s draws\n%s\nthe result asks\n%s",
			slide, strings.Join(shown.Parts, "\n"), strings.Join(parts, "\n"))
	}

	if shown.Alternative != alternative {
		t.Errorf("%s says of its drawing %q, want %q", slide, shown.Alternative, alternative)
	}
}

func TestThePageShowsWhatItsStudyMeasured(t *testing.T) {
	t.Parallel()

	const measure = "Upload to a far server, median"

	var (
		entry struct {
			Results map[string]map[string]struct {
				Samples map[string][]any `json:"samples"`
				Better  any              `json:"better"`
				Unit    any              `json:"unit"`
			} `json:"results"`
			Date string `json:"date"`
		}
		register struct {
			Conditions map[string]map[string]any `json:"conditions"`
			Words      map[string]any            `json:"words"`
			Each       any                       `json:"each"`
			Rule       any                       `json:"rule"`
			Statistic  any                       `json:"statistic"`
			Things     []map[string]any          `json:"things"`
		}
		got map[string]any
	)

	parse(t, read(t, "../results/testdata/monados/network.jsonl"), &entry)
	parse(t, read(t, "../results/monados.json"), &register)
	parse(t, exampleOf(t), &got)

	measured, things := entry.Results["Cable"][measure], make([]any, 0)

	for _, thing := range register.Things {
		if runs := measured.Samples[fmt.Sprint(thing["name"])]; runs != nil {
			thing["runs"] = runs
			things = append(things, thing)
		}
	}

	want := map[string]any{
		"kind": "things", "measure": measure, "unit": measured.Unit, "better": measured.Better,
		"statistic": register.Statistic, "rule": register.Rule, "each": register.Each,
		"conditions": register.Conditions["network"]["Cable"], "words": register.Words[measure],
		"things": things,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s shows\n%v\nthe study measured\n%v", resultsPage, got, want)
	}

	day, err := time.Parse(time.DateOnly, entry.Date)
	if err != nil {
		t.Fatal(err)
	}

	if from := "Runs of " + day.Format("2 January 2006"); !strings.Contains(read(t, slide), from) {
		t.Errorf("%s does not say %q", slide, from)
	}
}

func TestTheSlideTakesTheLargestScaleThatItsPageAllows(t *testing.T) {
	t.Parallel()

	said := regexp.MustCompile(`(\d+) px, from the foot of the claim`).
		FindStringSubmatch(pages(t)[slidePage])
	if said == nil {
		t.Fatalf("%s does not say what stays between the claim and the highest word", slidePage)
	}

	least, err := strconv.ParseFloat(said[1], 64)
	if err != nil {
		t.Fatal(err)
	}

	highest, _ := judge(t, exampleOf(t)).Groups[1].Level.Float64()
	if room := look(t).Room; room < least || room-highest/100 >= least {
		t.Errorf("%s leaves %.1f px under the claim, want %v px, or less than %.1f more",
			slide, room, least, highest/100)
	}
}

func TestTheSlideSetsItsWordsInTheStylesOfASlide(t *testing.T) {
	t.Parallel()

	styles, tokens := make(map[string]string), tokensOf(t)

	for path, token := range tokens {
		if style, isStyle := token.Value.(dtcg.Typography); isStyle {
			size := style.FontSize.Value
			styles[path] = fmt.Sprintf("%s %v %.4g %.4g %.4g", style.FontFamily[0],
				style.FontWeight, size, style.LineHeight*size, style.LetterSpacing.Value)
		}
	}

	weight := regexp.MustCompile(`at weight (\d+)`).FindStringSubmatch(pages(t)[slidePage])
	if weight == nil {
		t.Fatalf("%s gives no weight to a value", slidePage)
	}

	want := map[string]string{
		"h1":       styles["type.claim.3"],
		".label p": styles["type.proof"],
		"strong":   styles["type.heading"],
		".name":    styles["type.data"],
		".unit":    styles["type.data"],
		".value":   strings.Replace(styles["type.data"], " 400 ", " "+weight[1]+" ", 1),
	}
	if got := look(t).Styles; !maps.Equal(got, want) {
		t.Errorf("%s sets its words in %q, the tokens in %q", slide, got, want)
	}

	ink := rolesOfRule(t, read(t, slide), "h1")[0]
	if held := string(tokens["type.claim.3"].Extensions); !strings.Contains(held, `"`+ink+`"`) {
		t.Errorf("%s sets its claim in %s, the token in %s", slide, ink, held)
	}
}

func TestTheSlideTakesTheColorsThatThePageOfResultsGives(t *testing.T) {
	t.Parallel()

	content, page := read(t, slide), pages(t)[resultsPage]

	for part, selector := range map[string]string{
		"a run": ".run", "the step": ".step", "zero, and a grid": ".zero",
		"the node, inside its ring": ".node",
	} {
		row := regexp.MustCompile(`(?m)^\| ` + part + ` \| (.*) \|$`).FindStringSubmatch(page)
		if row == nil {
			t.Fatalf("%s gives no color to %s", resultsPage, part)
		}

		got := rolesOfRule(t, content, selector)
		if want := slices.Sorted(slices.Values(namesIn(row[1]))); !slices.Equal(got, want) {
			t.Errorf("%s draws %s in %q, %s says %q", slide, part, got, resultsPage, want)
		}
	}
}

func TestThePageOfResultsSaysEachDifferenceAsTheReaderDoes(t *testing.T) {
	t.Parallel()

	page := strings.Join(strings.Fields(pages(t)[resultsPage]), " ")
	example := exampleOf(t)

	want := `On a page its claim is "` + judge(t, example).Verdicts[0].Claim + `":`
	if !strings.Contains(page, want) {
		t.Errorf("%s does not say %s", resultsPage, want)
	}

	said := regexp.MustCompile(`(\d+) against (\d+) Mbit/s is "([^"]+)"`).
		FindAllStringSubmatch(page, -1)
	if len(said) != 2 {
		t.Errorf("%s says %q, want a difference in per cent and one in the unit", resultsPage, said)
	}

	for _, one := range said {
		runs := regexp.MustCompile(`"runs": \[[^]]*\]`)
		next := 0
		content := runs.ReplaceAllStringFunc(example, func(string) string {
			next++

			return fmt.Sprintf(`"runs": [%s, %s]`, one[next], one[next])
		})

		if got := judge(t, content).Verdicts[0].Claim; got != "+"+one[3] {
			t.Errorf("%s says %q, the reader %q", resultsPage, one[0], got)
		}
	}
}

func TestTheSlideIsDrawnAsItsPicture(t *testing.T) {
	t.Parallel()

	content, err := openSlide(t).Capture()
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
		"mise.toml: go test ./docs -run %s -artifacts -outputdir <a folder>. If that is red too, "+
		"look at the new picture and put it in the place of the old one. If it is green, the page "+
		"is right, and the first machine draws it otherwise",
		slide, picture, differences(got, kept), t.Name())
}

func decoded(t *testing.T, content []byte) image.Image {
	t.Helper()

	drawn, err := png.Decode(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	return drawn
}

func differences(got, kept image.Image) string {
	if got.Bounds() != kept.Bounds() {
		return fmt.Sprintf("it is %v, not %v", got.Bounds().Size(), kept.Bounds().Size())
	}

	pixels, place := 0, image.Rectangle{}

	for y := range got.Bounds().Dy() {
		for x := range got.Bounds().Dx() {
			if got.At(x, y) != kept.At(x, y) {
				pixels++
				place = place.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}

	return fmt.Sprintf("%d pixels differ, in %v", pixels, place)
}

// Drawn gives the parts of the drawing of two things, in their order, and the words for a reader
// who does not see it.
func drawn(reading *result.Reading) (parts []string, alternative string) {
	unit := reading.Result.Unit
	levels := make([]string, 0, len(reading.Groups))
	told := make([]string, 1, len(reading.Groups)+1)
	told[0] = "On one zero, in " + unit + "."
	parts = []string{
		"zero 0 0", "unit  0  0\u00a0" + unit + ", " + reading.Result.Better + " is better",
	}

	for index := range reading.Groups {
		group := &reading.Groups[index]
		runs := slices.SortedFunc(slices.Values(group.Runs), (*big.Rat).Cmp)
		first := index * (len(runs) + 1)
		level, value := number(group.Level), group.Level.FloatString(0)
		listed := make([]string, 0, len(runs))
		parts = append(parts, fmt.Sprintf("level %d %s", first, level))

		for lane, run := range runs {
			listed = append(listed, number(run))
			parts = append(parts, fmt.Sprintf("run %d %s", first+lane, number(run)))
		}

		parts = append(parts,
			fmt.Sprintf("name %d %s  %s", first, listed[0], group.Thing.Name),
			fmt.Sprintf("value %d %s  %s", first+slices.Index(listed, level), level, value))
		levels = append(levels, level)
		told = append(told, fmt.Sprintf("%s, from the lowest: %s; %s %s.",
			group.Thing.Name, strings.Join(listed, ", "), reading.Result.Statistic, value))
	}

	parts = append(parts, "step  "+levels[0]+" "+levels[1])

	return append([]string{"fall  " + levels[1]}, parts...), strings.Join(told, " ")
}

func exampleOf(t *testing.T) string {
	t.Helper()

	found := regexp.MustCompile("(?s)```json\n(.*?)```").
		FindAllStringSubmatch(pages(t)[resultsPage], -1)
	if len(found) != 1 {
		t.Fatalf("%s holds %d results, want 1", resultsPage, len(found))
	}

	return found[0][1]
}

func judge(t *testing.T, content string) *result.Reading {
	t.Helper()

	held, err := result.Read([]byte(content))
	if err != nil {
		t.Fatal(err)
	}

	reading, err := held.Judge()
	if err != nil {
		t.Fatal(err)
	}

	return reading
}

func lengthsOf(t *testing.T) map[string]float64 {
	t.Helper()

	lengths := make(map[string]float64)

	for path, token := range tokensOf(t) {
		length, isLength := token.Value.(dtcg.Dimension)
		if style, isStyle := token.Value.(dtcg.Typography); isStyle {
			length, isLength = style.FontSize, true
		}

		if isLength {
			lengths[path] = length.Value
		}
	}

	return lengths
}

func look(t *testing.T) seen {
	t.Helper()

	shown := new(seen)

	err := openSlide(t).Evaluate(`(() => {
		const words = (part) => part.innerText;
		const all = (selector) => [...document.querySelectorAll(selector)];
		const style = (part) => {
			const held = getComputedStyle(part);
			const sizes = [held.fontSize, held.lineHeight, held.letterSpacing];
			return [held.fontFamily.split(",")[0].replaceAll('"', ""), held.fontWeight,
				...sizes.map((size) => +(parseFloat(size) || 0).toPrecision(4))].join(" ");
		};
		return {
			alternative: document.querySelector("[role=img]").ariaLabel,
			claim: words(document.querySelector("h1")),
			label: all(".label > p").map(words),
			room: all(".value").at(-1).getBoundingClientRect().top -
				document.querySelector("h1").getBoundingClientRect().bottom,
			parts: all("[style]").map((part) => [part.className, ...["--at", "--value", "--to"].map(
				(name) => part.style.getPropertyValue(name)), words(part)].join(" ").trimEnd()),
			styles: Object.fromEntries(["h1", ".label p", "strong", ".name", ".unit", ".value"].map(
				(selector) => [selector, [...new Set(all(selector).map(style))].join()])),
			title: document.title,
			zero: words(document.querySelector(".unit")),
		};
	})()`, shown)
	if err != nil {
		t.Fatal(err)
	}

	return *shown
}

func number(value *big.Rat) string {
	near, _ := value.Float64()

	return strconv.FormatFloat(near, 'f', -1, 64)
}

// OpenSlide opens the slide with no help of the machine for its letters: neither their hinting nor
// the colors of its screen, so that each machine draws the same.
func openSlide(t *testing.T) *browser.Browser {
	t.Helper()

	limited, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)

	opened, err := browser.Start(limited, t.TempDir(), map[string]string{
		"disable-lcd-text": "", "font-render-hinting": "none",
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		closed := errors.Join(opened.Close(), limited.Err())
		if closed != nil {
			t.Error(closed)
		}
	})

	address, err := filepath.Abs(slide)
	if err != nil {
		t.Fatal(err)
	}

	err = opened.Open("file://"+address, 0)
	if err != nil {
		t.Fatal(err)
	}

	return opened
}

func rolesOfRule(t *testing.T, content, selector string) []string {
	t.Helper()

	rule := regexp.MustCompile(`(?s)\n +` + regexp.QuoteMeta(selector) + ` \{(.*?)\}`).
		FindStringSubmatch(content)
	if rule == nil {
		t.Fatalf("%s has no rule for %s", slide, selector)
	}

	thin := regexp.MustCompile(`--thin: (.*);`).FindString(content)
	roles := make([]string, 0, 1)

	for _, role := range regexp.MustCompile(`var\(--(color-[a-z-]+)\)`).
		FindAllStringSubmatch(strings.ReplaceAll(rule[1], "var(--thin)", thin), -1) {
		roles = append(roles, strings.ReplaceAll(role[1], "-", "."))
	}

	return slices.Sorted(slices.Values(roles))
}

func tokensOf(t *testing.T) map[string]dtcg.Token {
	t.Helper()

	tokens, err := document(t).Resolve(dtcg.Input{"medium": "slide"})
	if err != nil {
		t.Fatal(err)
	}

	held := make(map[string]dtcg.Token)
	for _, token := range tokens {
		held[token.Path] = token
	}

	return held
}

func worked(t *testing.T, sum string, values map[string]float64) float64 {
	t.Helper()

	total := 0.0

	for term := range strings.SplitSeq(sum, " + ") {
		times, name, isMultiple := strings.Cut(term, " × ")
		if !isMultiple {
			times, name = "1", term
		}

		number, err := strconv.ParseFloat(times, 64)
		length := values[strings.Trim(name, "`")]

		if err != nil || length == 0 {
			t.Fatalf("%s gives %q, which is no length of a slide", slidePage, term)
		}

		total += number * length
	}

	return total
}
