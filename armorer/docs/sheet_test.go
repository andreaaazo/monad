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

const lookup = "Name looked up right after another, median"

func TestASheetSaysWhereItsRunsComeFrom(t *testing.T) {
	t.Parallel()

	_, date := studied(t, lookup)

	content := strings.Join(strings.Fields(read(t, "sheet.html")), " ")

	want := "<p>Runs of " + date + ` <a href="` + addressOf(
		t,
	) + `">github.com/andreaaazo/monad</a></p> ` +
		`<p class="whose"><strong>Monad</strong>Andrea Zorzi</p>`
	if strings.Count(content, want) != 1 {
		t.Errorf("sheet.html does not end its last label with %s", want)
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
