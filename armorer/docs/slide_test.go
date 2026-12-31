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
	upload      = "Upload to a far server, median"

	// StyleOf gives a script the style of a part, as stylesOn writes one.
	styleOf = `
		const style = (part) => {
			const held = getComputedStyle(part);
			const sizes = [held.fontSize, held.lineHeight, held.letterSpacing];
			return [held.fontFamily.split(",")[0].replaceAll('"', ""), held.fontWeight,
				...sizes.map((size) => +(parseFloat(size) || 0).toPrecision(4))].join(" ");
		};`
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

	named := regexp.MustCompile("`(--[a-z0-9-]+|@page|aria-label|lead|node|step|fall|"+
		"fonts/[^`]+|tokens/[^`]+)`").FindAllStringSubmatch(pages(t)[slidePage], -1)
	if len(named) != 19 {
		t.Errorf("%s names %q, want 19 parts of %s", slidePage, named, slide)
	}

	page := inOneLine(t, slidePage)

	names := regexp.MustCompile(`"([^"]+ to \d+)"`).FindAllStringSubmatch(page, -1)
	if len(names) != 1 {
		t.Errorf("%s gives the names %q as examples, want 1", slidePage, names)
	}

	for _, name := range append(named, names...) {
		part := name[1]
		if regexp.MustCompile(`^[a-z]+$`).MatchString(part) {
			part = `class="` + part + `"`
		} else if strings.HasPrefix(part, "--") {
			part += ": "
		}

		if !strings.Contains(content, part) {
			t.Errorf("%s names %s, which is not in %s", slidePage, part, slide)
		}
	}
}

func TestThePageOfASlideSaysWhichWhiteMovesItsClaim(t *testing.T) {
	t.Parallel()

	said := regexp.MustCompile("Set `(--[a-z-]+)`,.. the white that the first letter of the claim").
		FindStringSubmatch(inOneLine(t, slidePage))
	rule := regexp.MustCompile(`\sh1 \{\s+margin-left: calc\(-1 \* var\((--[a-z-]+)\)\);`).
		FindStringSubmatch(read(t, slide))

	if len(said) == 0 || len(rule) == 0 || said[1] != rule[1] {
		t.Errorf("%s sets the white with %q, %s takes it from %q", slidePage, said, slide, rule)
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

	want := []string{"height-of-one", "white-before", "above-a-line"}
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

	var got map[string]any

	parse(t, exampleOf(t), &got)

	want, date := studied(t, upload)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s shows\n%v\nthe study measured\n%v", resultsPage, got, want)
	}

	if from := "Runs of " + date; !strings.Contains(read(t, slide), from) {
		t.Errorf("%s does not say %q", slide, from)
	}
}

func TestTheSlideGivesTheAddressOfItsStudy(t *testing.T) {
	t.Parallel()

	const web = "https://"

	given := evaluate[struct {
		Address string    `json:"address"`
		Words   string    `json:"words"`
		Lines   []float64 `json:"lines"`
		Column  float64   `json:"column"`
		Start   float64   `json:"start"`
	}](t, `
		const source = document.querySelector(".label > p:nth-child(4) > a");
		const part = source.parentElement;
		part.firstChild.data = "Runs ";
		const words = document.createRange();
		words.selectNodeContents(source);
		return {
			address: source.href, words: source.innerText,
			lines: [...words.getClientRects()].map((line) => line.width), column: box(part).width,
			start: box(source).left - box(part).left,
		};`)

	form := regexp.MustCompile("`([^`]*<commit>[^`]*)`").FindStringSubmatch(pages(t)[slidePage])
	if len(form) == 0 {
		t.Fatalf("%s does not say that the link is of a commit", slidePage)
	}

	commit := strings.Replace(form[1], "<commit>", "[0-9a-f]{40}", 1)

	study := regexp.MustCompile("^" + web + `github\.com/andreaaazo/monad` + commit +
		"(monados/.+/network\\.md)$").FindStringSubmatch(given.Address)
	if len(study) == 0 {
		t.Errorf("%s sends to %q, want the page of the network benchmark, of a commit",
			slide, given.Address)
	} else if _, err := os.Stat(filepath.Join("..", "..", study[1])); err != nil {
		t.Errorf("%s sends to a page that is not there: %v", slide, err)
	}

	if !strings.HasPrefix(given.Address, web+given.Words+"/") {
		t.Errorf("%s writes %q, which does not open %q", slide, given.Words, given.Address)
	}

	if len(given.Lines) != 1 || given.Lines[0] > given.Column || given.Start != 0 {
		t.Errorf("%s writes its address in lines of %v px, %v px after the words before it, "+
			"want one of its own in a column of %v", slide, given.Lines, given.Start, given.Column)
	}
}

func TestTheClaimIsOneLineOfItsColumn(t *testing.T) {
	t.Parallel()

	given := evaluate[struct {
		Lines []float64 `json:"lines"`
	}](t, `
		const words = document.createRange();
		words.selectNodeContents(all("h1")[0]);
		return { lines: [...words.getClientRects()].map((line) => line.width) };`)
	if column := lengthsOf(t)["layout.claim"]; len(given.Lines) != 1 || given.Lines[0] > column {
		t.Errorf("%s has a claim in lines of %v px, want one, in %v", slide, given.Lines, column)
	}

	page := inOneLine(t, slidePage)

	said := regexp.MustCompile(`"([^"]+)", and then "([^"]+)"`).FindAllStringSubmatch(page, -1)
	if len(said) != 2 || said[0][1] == said[1][1] {
		t.Errorf("%s parts a claim that has no room as %q, want two ways", slidePage, said)
	}

	pieces, err := judge(t, withRuns(t, "90", "298")).Pieces(result.Slide)
	if err != nil {
		t.Fatal(err)
	}

	for _, parts := range said {
		if !slices.ContainsFunc(pieces, func(piece result.Piece) bool {
			return strings.ReplaceAll(piece.Claim, "\u00a0", " ") == parts[1] &&
				strings.HasPrefix(strings.ReplaceAll(piece.Proof[0], "\u00a0", " "), parts[2]+" ")
		}) {
			t.Errorf("%s says %s, which is no form of the reader", slidePage, parts[0])
		}
	}
}

func TestANameStandsWhereItsPageSays(t *testing.T) {
	t.Parallel()

	const farthest = 2.9

	for index, name := range *evaluate[[]struct {
		Value string  `json:"value"`
		Place string  `json:"place"`
		Away  float64 `json:"away"`
		Other float64 `json:"other"`
		Start float64 `json:"start"`
		Past  float64 `json:"past"`
	}](t, `
		const levels = all(".level"), count = all(".run").length / levels.length;
		const worth = (part) => part.style.getPropertyValue("--value");
		return all(".name").map((name, index) => {
			const runs = all(".run").slice(index * count, (index + 1) * count);
			const value = worth(name), level = levels[index];
			const own = runs.find((run) => worth(run) === worth(level));
			const white = box(own).top - box(all(".value")[index]).bottom - 0.1;
			const free = (place) => {
				name.style.setProperty("--value", place);
				return runs.every((run) => box(run).left >= box(name).right ||
					box(name).top - box(run).bottom >= white ||
					box(run).top - box(name).bottom >= white);
			};
			const under = runs.map(worth).filter((run) => +run < +worth(level)).reverse();
			const place = [worth(level), ...under].find(free);
			name.style.setProperty("--value", value);
			const off = (line) => box(name).top - box(line).bottom;
			return {
				value, place, away: off(level) / box(name).height,
				other: box(levels[1 - index]).left >= box(name).right ? 1000 :
					Math.abs(off(levels[1 - index])) / box(name).height,
				start: box(name).left - box(runs[0]).left,
				past: box(name).right - box(all(".zero")[0]).right,
			};
		});`) {
		if name.Value != name.Place {
			t.Errorf("name %d stands at %s, want %s", index, name.Value, name.Place)
		}

		if name.Away <= 0 || name.Away > farthest || name.Away >= name.Other {
			t.Errorf("name %d is %.1f capitals from its level, want %v, and %.1f from the other",
				index, name.Away, farthest, name.Other)
		}

		if name.Start != 0 || name.Past > 0 {
			t.Errorf("name %d starts %v px off its runs and ends %v px past the drawing",
				index, name.Start, name.Past)
		}
	}
}

func TestThePageOfASlideKeepsANameNearItsLevel(t *testing.T) {
	t.Parallel()

	const farthest = 2.9

	height := *evaluate[float64](t, `return box(all(".name")[0]).height;`)
	want := fmt.Sprintf("more than %.0f px from the level", farthest*height)

	if page := inOneLine(t, slidePage); !strings.Contains(page, want) {
		t.Errorf("%s does not move a name that would be %s", slidePage, want)
	}
}

func TestANameCanFollowItsValue(t *testing.T) {
	t.Parallel()

	row := evaluate[struct {
		Weights []string `json:"weights"`
		Bases   float64  `json:"bases"`
		After   float64  `json:"after"`
		Start   float64  `json:"start"`
		Apart   float64  `json:"apart"`
		Lifts   float64  `json:"lifts"`
	}](t, `
		const value = all(".value")[1], name = all(".name")[1], unit = all(".unit")[0];
		name.textContent = "monados";
		value.append(" ", name);
		for (const part of [value, ...all(".run").slice(3)]) part.style.setProperty("--value", 2);
		unit.style.setProperty("--at", 0);
		const last = all(".run").at(-1);
		for (const part of [value, last]) part.style.setProperty("--value", 20);
		const [number, zero, thing] = [value, unit, name].map((part) => {
			const range = document.createRange();
			range.selectNodeContents(part.firstChild);
			return range.getBoundingClientRect();
		});
		return {
			weights: [value, name].map((part) => getComputedStyle(part).fontWeight),
			bases: thing.bottom - number.bottom, after: thing.left - number.right,
			start: zero.left - box(all(".zero")[0]).left, apart: number.left - zero.right,
			lifts: box(name).right > box(last).left ? box(last).top - box(value).bottom : 0,
		};`)
	if !slices.Equal(row.Weights, []string{"600", "400"}) || row.Bases != 0 || row.After < 0 {
		t.Errorf("a value and its name have the weights %q, the name %v px lower and %v px after",
			row.Weights, row.Bases, row.After)
	}

	if row.Lifts <= 0 {
		t.Errorf("a name after its value ends %v px over the higher run it meets", row.Lifts)
	}

	if row.Start != 0 || row.Apart <= 0 {
		t.Errorf("the words at zero start %v px after their line, and end %v px before the value",
			row.Start, row.Apart)
	}
}

func TestAValueCanStandUnderItsLevelWithItsName(t *testing.T) {
	t.Parallel()

	told := regexp.MustCompile("put the span of the value in the span of the name, " +
		"(before|after) the name, and give the name the `--value` of the " +
		"(lowest|highest) run over the row").FindStringSubmatch(inOneLine(t, slidePage))
	if len(told) == 0 {
		t.Fatalf("%s does not say how to put a value and its name under their level", slidePage)
	}

	row := evaluate[struct {
		Weights []string `json:"weights"`
		Bases   float64  `json:"bases"`
		After   float64  `json:"after"`
		Under   float64  `json:"under"`
		Other   float64  `json:"other"`
		Clears  float64  `json:"clears"`
	}](t, fmt.Sprintf(`
		const name = all(".name")[1], value = all(".value")[1];
		const [other, own] = all(".level"), runs = all(".run").slice(3), values = [280, 286, 289];
		name.textContent = "monados";
		name.%s(value);
		value[value.nextSibling ? "after" : "before"](" ");
		values.forEach((run, index) => runs[index].style.setProperty("--value", run));
		other.style.setProperty("--value", 240);
		own.style.setProperty("--value", 286);
		name.style.setProperty("--value", values.at(%d));
		const [number, thing] = [value, name].map((part) => {
			const range = document.createRange();
			range.selectNodeContents([...part.childNodes].find((held) => held.data?.trim()));
			return range.getBoundingClientRect();
		});
		return {
			weights: [value, name].map((part) => getComputedStyle(part).fontWeight),
			bases: thing.bottom - number.bottom, after: thing.left - number.right,
			under: box(name).top - box(own).bottom, other: box(other).top - box(name).bottom,
			clears: box(name).top - box(runs[0]).bottom,
		};`, map[string]string{"before": "prepend", "after": "append"}[told[1]],
		map[string]int{"lowest": 0, "highest": -1}[told[2]]))
	if !slices.Equal(row.Weights, []string{"600", "400"}) || row.Bases != 0 || row.After < 0 {
		t.Errorf("a value and the name after it, under their level, are %+v", *row)
	}

	if row.Under <= 0 || row.Clears <= 0 || row.Under >= row.Other {
		t.Errorf("a row under its level is not clear of it, of its run and of the other: %+v", *row)
	}
}

func TestARowIsOneLineAndCanEndWithTheDrawing(t *testing.T) {
	t.Parallel()

	ends := regexp.MustCompile("ends with the drawing has `([^`]+)` and `([^`]+)`").
		FindStringSubmatch(inOneLine(t, slidePage))
	if len(ends) == 0 {
		t.Fatalf("%s does not say how a row ends with the drawing", slidePage)
	}

	row := evaluate[struct {
		Lines int     `json:"lines"`
		Past  float64 `json:"past"`
	}](t, fmt.Sprintf(`
		const name = all(".name")[1], value = all(".value")[1];
		value.append(" ", name);
		name.textContent = "a name with more words than are left beside its value";
		const range = document.createRange();
		range.selectNodeContents(name.firstChild);
		const lines = range.getClientRects().length;
		value.style.cssText += ";%s;%s";
		return {
			lines, past: range.getBoundingClientRect().right - box(all(".zero")[0]).right,
		};`, ends[1], ends[2]))
	if row.Lines != 1 || !near(row.Past, 0) {
		t.Errorf("a row stands on %d lines and ends %v px past the drawing, want one and 0",
			row.Lines, row.Past)
	}
}

func TestASlideThatIsNotClearKeepsItsTieAlone(t *testing.T) {
	t.Parallel()

	told := regexp.MustCompile("take away the `([a-z]+)`, the `([a-z]+)` and the `([a-z]+)`, " +
		"and give the `([a-z]+)` the (lower|higher) level").
		FindStringSubmatch(inOneLine(t, slidePage))
	if len(told) == 0 {
		t.Fatalf("%s does not say what a slide that is not clear takes away", slidePage)
	}

	tie := evaluate[struct {
		Left   int     `json:"left"`
		Starts float64 `json:"starts"`
		Ends   float64 `json:"ends"`
		Joins  float64 `json:"joins"`
	}](t, fmt.Sprintf(`
		const fall = all(".%s")[0], node = box(all(".node")[0]), [lower, higher] = all(".level");
		for (const part of all(".%s, .%s, .%s")) part.remove();
		fall.style.setProperty("--value", %s.style.getPropertyValue("--value"));
		return {
			left: all(".lead, .node, .step").length,
			starts: box(fall).top - (node.top + node.bottom) / 2,
			ends: box(fall).bottom - box(lower).bottom, joins: box(fall).right - box(lower).right,
		};`, told[4], told[1], told[2], told[3], told[5]))
	if thin := lengthsOf(t)["mark.tie"]; tie.Left != 0 || !near(tie.Starts, 0) ||
		math.Abs(tie.Ends) > thin || math.Abs(tie.Joins) > thin {
		t.Errorf("the tie of a slide that is not clear is %+v off the node and the level", *tie)
	}
}

func TestTheStepJoinsTheTwoLevelsInEitherOrder(t *testing.T) {
	t.Parallel()

	drawn := evaluate[struct {
		Ends  []float64 `json:"ends"`
		Steps []float64 `json:"steps"`
		Turns []float64 `json:"turns"`
		Fall  float64   `json:"fall"`
	}](t, `
		const step = all(".step")[0], ends = (part) => [box(part).top, box(part).bottom];
		const steps = ends(step);
		const [from, to] = ["--value", "--to"].map((name) => step.style.getPropertyValue(name));
		step.style.setProperty("--value", to);
		step.style.setProperty("--to", from);
		const levels = all(".level").map(ends).flat();
		return {
			ends: [Math.min(...levels), Math.max(...levels)], steps, turns: ends(step),
			fall: box(all(".fall")[0]).bottom,
		};`)
	for _, step := range [][]float64{drawn.Steps, drawn.Turns} {
		if !slices.EqualFunc(step, drawn.Ends, near) {
			t.Errorf("the step goes from %v, the levels from %v", step, drawn.Ends)
		}
	}

	if fall := drawn.Fall - drawn.Ends[0]; fall < 0 || fall > lengthsOf(t)["mark.tie"]+0.1 {
		t.Errorf("the line from the node ends %v px under the top of the higher level", fall)
	}
}

func TestTheSourceStandsAtTheFootOfTheLabel(t *testing.T) {
	t.Parallel()

	spaces := *evaluate[[]float64](t, `
		const parts = all(".label > p").map(box);
		return [...parts.slice(1).map((part, index) => part.top - parts[index].bottom),
			box(all(".zero")[0]).bottom - parts.at(-1).bottom];`)
	if len(spaces) != 5 || !near(spaces[0], spaces[1]) || !near(spaces[1], spaces[3]) ||
		spaces[2] <= spaces[0]+1 || !near(spaces[4], 0) {
		t.Errorf("the label leaves %v px between its parts and over the margin, want one space, "+
			"a larger one before its source, and nothing over the margin", spaces)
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

	lift := numberIn(t, read(t, slide), `--above-a-line: (\d+)px`)
	want := fmt.Sprintf("at least %v px to the top of the highest run", least-lift)

	if !strings.Contains(inOneLine(t, slidePage), want) {
		t.Errorf("%s does not leave %s", slidePage, want)
	}

	highest, _ := judge(t, exampleOf(t)).Groups[1].Level.Float64()
	if room := look(t).Room; room < least || room-highest/100 >= least {
		t.Errorf("%s leaves %.1f px under the claim, want %v px, or less than %.1f more",
			slide, room, least, highest/100)
	}
}

func TestTheSlideSetsItsWordsInTheStylesOfASlide(t *testing.T) {
	t.Parallel()

	styles := stylesOn(t, result.Slide)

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

	held := string(tokensOf(t)["type.claim.3"].Extensions)
	if !strings.Contains(held, `"`+ink+`"`) {
		t.Errorf("%s sets its claim in %s, the token in %s", slide, ink, held)
	}
}

func TestTheSlideTakesTheColorsThatThePageOfResultsGives(t *testing.T) {
	t.Parallel()

	takesTheColorsOfResults(t, slide)
}

func TestThePageOfResultsSaysEachDifferenceAsTheReaderDoes(t *testing.T) {
	t.Parallel()

	page := inOneLine(t, resultsPage)

	want := `On a page its claim is "` + judge(t, exampleOf(t)).Verdicts[0].Claim + `":`
	if !strings.Contains(page, want) {
		t.Errorf("%s does not say %s", resultsPage, want)
	}

	said := regexp.MustCompile(`(\d+) against (\d+) Mbit/s is "([^"]+)"`).
		FindAllStringSubmatch(page, -1)
	if len(said) != 2 {
		t.Errorf("%s says %q, want a difference in per cent and one in the unit", resultsPage, said)
	}

	for _, one := range said {
		if got := judge(t, withRuns(t, one[1:3]...)).Verdicts[0].Claim; got != "+"+one[3] {
			t.Errorf("%s says %q, the reader %q", resultsPage, one[0], got)
		}
	}
}

func TestTheSlideIsDrawnAsItsPicture(t *testing.T) {
	t.Parallel()

	isDrawnAs(t, slide, picture)
}

// DayOf gives the day of the runs of a study, as a page writes it.
func dayOf(t *testing.T, study string) string {
	t.Helper()

	var entry struct {
		Date string `json:"date"`
	}

	parse(t, read(t, "../results/testdata/monados/"+study+".jsonl"), &entry)

	day, err := time.Parse(time.DateOnly, entry.Date)
	if err != nil {
		t.Fatal(err)
	}

	return day.Format("2 January 2006")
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
// who does not see it. The first name stands at its level, and the second at its lowest run.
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
			fmt.Sprintf("name %d %s  %s, %s to %s", first, []string{level, listed[0]}[index],
				group.Thing.Name, runs[0].FloatString(0), runs[len(runs)-1].FloatString(0)),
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

func inOneLine(t *testing.T, name string) string {
	t.Helper()

	return strings.Join(strings.Fields(pages(t)[name]), " ")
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

	return lengthsOn(t, result.Slide)
}

func lengthsOn(t *testing.T, medium result.Medium) map[string]float64 {
	t.Helper()

	lengths := make(map[string]float64)

	for path, token := range tokensOn(t, medium) {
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

func evaluate[T any](t *testing.T, script string) *T {
	t.Helper()

	return evaluateOn[T](t, slide, script)
}

// EvaluateOn gives what a script says of a page. It has all the parts of a selector, and the place
// of a part.
func evaluateOn[T any](t *testing.T, name, script string) *T {
	t.Helper()

	said := new(T)

	err := openPage(t, name).Evaluate(`(() => {
		const all = (selector) => [...document.querySelectorAll(selector)];
		const box = (part) => part.getBoundingClientRect();
		`+script+`
	})()`, said)
	if err != nil {
		t.Fatal(err)
	}

	return said
}

func look(t *testing.T) seen {
	t.Helper()

	return *evaluate[seen](t, styleOf+`
		const words = (part) => part.innerText;
		return {
			alternative: document.querySelector("[role=img]").ariaLabel,
			claim: words(document.querySelector("h1")),
			label: all(".label > p").map(words),
			room: box(all(".value").at(-1)).top - box(all("h1")[0]).bottom,
			parts: all("[style]").map((part) => [part.className, ...["--at", "--value", "--to"].map(
				(name) => part.style.getPropertyValue(name)), words(part)].join(" ").trimEnd()),
			styles: Object.fromEntries(["h1", ".label p", "strong", ".name", ".unit", ".value"].map(
				(selector) => [selector, [...new Set(all(selector).map(style))].join()])),
			title: document.title,
			zero: words(document.querySelector(".unit")),
		};`)
}

// Near says that two places are one, to a tenth of a pixel.
func near(one, other float64) bool { return math.Abs(one-other) < 0.1 }

func number(value *big.Rat) string {
	near, _ := value.Float64()

	return strconv.FormatFloat(near, 'f', -1, 64)
}

func numberIn(t *testing.T, page, pattern string) float64 {
	t.Helper()

	said := regexp.MustCompile(pattern).FindStringSubmatch(page)
	if said == nil {
		t.Fatalf("a page does not say %s", pattern)
	}

	value, err := strconv.ParseFloat(said[1], 64)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

// OpenPage opens a page of the folder with no help of the machine for its letters: neither their
// hinting nor the colors of its screen, so that each machine draws the same.
func openPage(t *testing.T, name string) *browser.Browser {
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

	address, err := filepath.Abs(name)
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

// Studied gives a measure of the network, or that of the boot, as a result, with the words, the
// rule and the conditions of its register, and the day of its runs.
func studied(t *testing.T, measure string) (whole map[string]any, date string) {
	t.Helper()

	var (
		entry struct {
			Results map[string]map[string]struct {
				Samples map[string][]any `json:"samples"`
				Better  any              `json:"better"`
				Unit    any              `json:"unit"`
			} `json:"results"`
		}
		register struct {
			Conditions map[string]map[string][]any `json:"conditions"`
			Limits     map[string][]any            `json:"limits"`
			Words      map[string]any              `json:"words"`
			Each       any                         `json:"each"`
			Rule       any                         `json:"rule"`
			Statistic  any                         `json:"statistic"`
			Things     []map[string]any            `json:"things"`
		}
	)

	name, table := "network", "Cable"
	if measure == asked {
		name, table = "boot", "Boot"
	}

	parse(t, read(t, "../results/testdata/monados/"+name+".jsonl"), &entry)
	parse(t, read(t, "../results/monados.json"), &register)

	study, things := entry.Results[table][measure], make([]any, 0)

	for _, thing := range register.Things {
		if runs := study.Samples[fmt.Sprint(thing["name"])]; runs != nil {
			thing["runs"] = runs
			things = append(things, thing)
		}
	}

	return map[string]any{
		"kind": "things", "measure": measure, "unit": study.Unit, "better": study.Better,
		"statistic": register.Statistic, "rule": register.Rule, "each": register.Each,
		"conditions": slices.Concat(register.Limits[measure], register.Conditions[name][table]),
		"words":      register.Words[measure], "things": things,
	}, dayOf(t, name)
}

func stylesOn(t *testing.T, medium result.Medium) map[string]string {
	t.Helper()

	styles := make(map[string]string)

	for path, token := range tokensOn(t, medium) {
		if style, isStyle := token.Value.(dtcg.Typography); isStyle {
			size := style.FontSize.Value
			styles[path] = fmt.Sprintf("%s %v %.4g %.4g %.4g", style.FontFamily[0],
				style.FontWeight, size, style.LineHeight*size, style.LetterSpacing.Value)
		}
	}

	return styles
}

func takesTheColorsOfResults(t *testing.T, name string) {
	t.Helper()

	content, page := read(t, name), pages(t)[resultsPage]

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
			t.Errorf("%s draws %s in %q, %s says %q", name, part, got, resultsPage, want)
		}
	}
}

func tokensOf(t *testing.T) map[string]dtcg.Token {
	t.Helper()

	return tokensOn(t, result.Slide)
}

func tokensOn(t *testing.T, medium result.Medium) map[string]dtcg.Token {
	t.Helper()

	tokens, err := document(t).Resolve(dtcg.Input{"medium": string(medium)})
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

// WithRuns gives the result of the page with other runs, all alike in each group.
func withRuns(t *testing.T, values ...string) string {
	t.Helper()

	next := 0

	return regexp.MustCompile(`"runs": \[[^]]*\]`).ReplaceAllStringFunc(exampleOf(t),
		func(string) string {
			next++

			return fmt.Sprintf(`"runs": [%s, %s]`, values[next-1], values[next-1])
		})
}
