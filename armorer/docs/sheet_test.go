// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package docs

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

const (
	lookup = "Name looked up right after another, median"
	quiet  = "Name looked up after 20 s of silence, median"
)

func TestASheetSaysWhereItsRunsComeFrom(t *testing.T) {
	t.Parallel()

	content, day := strings.Join(strings.Fields(read(t, "sheet.html")), " "), dayOf(t, "network")

	whole := strings.ReplaceAll(day, " ", "&nbsp;")
	source := strings.Replace(sourceOf(t, "network"), day, whole, 1)

	want := fmt.Sprintf(`<p>%s <a href="%s">github.com/andreaaazo/monad</a></p> `+
		`<p class="whose"><strong>Monad</strong>Andrea Zorzi</p>`, source, addressOf(t))
	if !strings.Contains(content, want) || strings.Count(content, whole) != 1 {
		t.Errorf("sheet.html does not end its last label, and that alone, with %s", want)
	}
}

func TestTheFirstResultOfASheetCanSayItsOwnStudy(t *testing.T) {
	t.Parallel()

	page, source := inOneLine(t, "sheet.md"), sourceOf(t, "boot")

	said := `ends its label with its study and its day,** "` + source + `"`
	if !strings.Contains(page, said) {
		t.Errorf("sheet.md does not say that each result %s", said)
	}

	told := regexp.MustCompile("end the label of the first with a `([a-z]+)` of its own: its " +
		"study and its day, in an `([a-z]+)` that opens its page").FindStringSubmatch(page)
	if len(told) == 0 {
		t.Fatal("sheet.md does not say how a first result says its own study")
	}

	lengths := lengthsOn(t, result.Sheet)

	drawn := *evaluateOn[struct {
		Ink   []string `json:"ink"`
		Lines int      `json:"lines"`
		Over  float64  `json:"over"`
		Past  float64  `json:"past"`
		Under float64  `json:"under"`
	}](t, "sheet.html", fmt.Sprintf(`
		const label = all(".label")[0], before = label.lastElementChild;
		const own = document.createElement(%q), link = document.createElement(%q);
		link.href = "#";
		link.textContent = %q;
		own.append(link);
		label.append(own);
		const words = document.createRange(), ink = (part) => {
			const { color, font, textDecorationLine } = getComputedStyle(part);
			return [color, font, textDecorationLine].join(" ");
		};
		words.selectNodeContents(link);
		return {
			ink: [ink(before.querySelector("p")), ink(link)], lines: words.getClientRects().length,
			over: box(own).top - box(before).bottom,
			past: words.getBoundingClientRect().right,
			under: box(all(".zero")[0]).bottom - box(own).bottom,
		};`, told[1], told[2], source))
	if drawn.Lines != 1 || !near(drawn.Over, lengths["space.next"]) || drawn.Under < 0 ||
		drawn.Past > lengths["layout.canvas.width"]-lengths["layout.margin"] ||
		drawn.Ink[0] != drawn.Ink[1] {
		t.Errorf("a first result says %q as %+v, want one line in the style of its label, a "+
			"blank line under it, over the end of its drawing", source, drawn)
	}
}

func TestNoParagraphOfASheetEndsWithAWordAlone(t *testing.T) {
	t.Parallel()

	pieces, err := measured(t, quiet).Pieces(result.Sheet)
	if err != nil {
		t.Fatal(err)
	}

	ends := *evaluateOn[[][]int](t, "sheet.html", fmt.Sprintf(`
		const words = document.createRange(), last = (part) => {
			const text = part.firstChild, tops = [...text.data.matchAll(/\S+/g)].map((word) => {
				words.setStart(text, word.index);
				words.setEnd(text, word.index + word[0].length);
				return words.getBoundingClientRect().top;
			});
			return [new Set(tops).size, tops.filter((top) => top === tops.at(-1)).length];
		};
		const label = all(".label p:not(.whose)"), shown = label.map(last);
		label[0].textContent = %q;
		return [last(label[0]), ...shown];`, pieces[0].Proof[0]))
	if ends[0][0] < 3 {
		t.Errorf("the longest words stand in %d lines, want 3 or more", ends[0][0])
	}

	for index, end := range ends {
		if end[0] > 1 && end[1] < 2 {
			t.Errorf("paragraph %d of a sheet ends its %d lines with a word alone", index, end[0])
		}
	}
}

func TestTheTwoResultsOfASheetShareItsHeight(t *testing.T) {
	t.Parallel()

	content := read(t, "sheet.html")
	height := numberIn(t, content, `--finding: (\d+)px`)

	want := fmt.Sprintf("%v px each, and always %v px together", height, 2*height)
	if !strings.Contains(inOneLine(t, "sheet.md"), want) {
		t.Errorf("sheet.md does not say %s", want)
	}

	lengths := lengthsOn(t, result.Sheet)

	ends := *evaluateOn[[]float64](t, "sheet.html", `
		all("section").forEach((part, index) => part.style.setProperty(
			"--finding", [380, 424][index] + "px"));
		return all(".zero").map((zero) => box(zero).bottom);`)
	if foot := lengths["layout.canvas.height"] - lengths["layout.margin"]; !near(ends[1], foot) ||
		!near(ends[1]-ends[0], lengths["space.part"]+424) {
		t.Errorf(
			"the results of a sheet end at %v px once the first gave 22 px, want the last at %v",
			ends,
			foot,
		)
	}
}

func TestTheSecondResultOfASheetCanHold(t *testing.T) {
	t.Parallel()

	told := regexp.MustCompile("takes the `([a-z]+)`, copied from the first and given its two " +
		"levels. Where the first does not hold, move the `([a-z]+)` and the `([a-z]+)` " +
		"to the second").FindStringSubmatch(inOneLine(t, "sheet.md"))
	if len(told) == 0 {
		t.Fatal("sheet.md does not say what a second result that holds takes")
	}

	drawn := *evaluateOn[struct {
		Axis []float64 `json:"axis"`
		Ends []float64 `json:"ends"`
		Lead float64   `json:"lead"`
	}](t, "sheet.html", fmt.Sprintf(`
		const [first, second] = all("section");
		const [low, high] = [...second.querySelectorAll(".level")];
		low.style.setProperty("--value", 10);
		const step = first.querySelector(".%s").cloneNode();
		second.querySelector(".drawing").append(step);
		[["--value", low], ["--to", high]].forEach(([name, level]) => step.style.setProperty(
			name, level.style.getPropertyValue("--value")));
		for (const part of [first.querySelector(".%s"), first.querySelector(".%s")])
			second.querySelector(".claim").append(part);
		const claim = second.querySelector(".claim");
		const middle = (part) => (box(part).left + box(part).right) / 2;
		return {
			axis: [step, claim.querySelector(".node"), claim.querySelector(".fall")].map(middle),
			ends: [box(step).top - box(high).top, box(step).bottom - box(low).bottom],
			lead: box(claim.querySelector(".lead")).width,
		};`, told[1], told[2], told[3]))
	if !near(drawn.Axis[0], drawn.Axis[2]) || !near(drawn.Axis[1], drawn.Axis[2]) ||
		!near(drawn.Ends[0], 0) || !near(drawn.Ends[1], 0) || drawn.Lead < 10 {
		t.Errorf("a second result that holds has its parts %+v off its tie and its levels", drawn)
	}
}

func TestASheetGivesItsTitleTwiceAndItsResultsTheirSpace(t *testing.T) {
	t.Parallel()

	content, lengths := read(t, "sheet.html"), lengthsOn(t, result.Sheet)

	titles := regexp.MustCompile(`<(?:title|h1)>([^<]+)</`).FindAllStringSubmatch(content, -1)
	if len(titles) != 2 || titles[0][1] != titles[1][1] {
		t.Errorf("sheet.html has the titles %q, want one, in its tab and on its page", titles)
	}

	lines := int(lengths["space.part"] / lengths["space.next"])

	want := fmt.Sprintf(
		"Each result stands %s lines under",
		[]string{"no", "one", "two", "three", "four"}[lines],
	)
	if !strings.Contains(inOneLine(t, "sheet.md"), want) {
		t.Errorf("sheet.md does not say %q", want)
	}
}

func TestASheetEndsARowWithItsDrawing(t *testing.T) {
	t.Parallel()

	past := *evaluateOn[float64](t, "sheet.html", `
		const range = document.createRange(), row = all(".value > .name")[0].parentElement;
		const zero = box(row.parentElement.firstElementChild);
		range.selectNodeContents(row);
		return range.getBoundingClientRect().right - zero.right;`)
	if !near(past, 0) {
		t.Errorf("the last row of sheet.html ends %v px past its drawing, want 0", past)
	}
}

// SourceOf gives a study by the title of its page, with the day of its runs.
func sourceOf(t *testing.T, study string) string {
	t.Helper()

	title := regexp.MustCompile(`(?m)^# (.+)$`).
		FindStringSubmatch(read(t, "../../monados/docs/benchmarks/"+study+".md"))
	if len(title) == 0 {
		t.Fatalf("the page of the study %s has no title", study)
	}

	return title[1] + ", " + dayOf(t, study)
}
