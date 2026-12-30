// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // The words of the page are the specification.
package tokens

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	lines      = "## When the lines come"
	motionPage = "docs/motion.md"
)

func TestThePageOfMotionGivesTheValuesOfEachDose(t *testing.T) {
	t.Parallel()

	still, moving := columnOf(t, 1), columnOf(t, 2)

	for _, shown := range views() {
		got := moving
		if shown.isStill() {
			got = still
		}

		if want := motionValuesOf(t, shown); !maps.Equal(got, want) {
			t.Errorf("%s gives %+v the values %q, the tokens %q", motionPage, shown, got, want)
		}
	}
}

func TestThePageOfMotionSaysWhoMoves(t *testing.T) {
	t.Parallel()

	contexts := make(map[bool][]string)

	for _, context := range []string{"Evidence", "Product", "Brand"} {
		full := motionsOf(t, view{"light", strings.ToLower(context), "wide", "full"})
		reduced := motionsOf(t, view{"light", strings.ToLower(context), "wide", "reduced"})

		isStill := reflect.DeepEqual(full, reduced)
		contexts[isStill] = append(contexts[isStill], context)
	}

	still, moving := strings.Join(contexts[true], " and "), strings.Join(contexts[false], " and ")

	for said, heading := range map[string]string{
		moving + " move, and " + still + " is still. ":    "## Who sees them move",
		"sees every context as still as " + still + ":**": "## Who sees them move",
		"| Token | Still: " + still + ", and less motion | " +
			"Moving: " + moving + " | ": "## The values",
		"In " + strings.Join(contexts[false], " and in ") + ". What " + still + " shows": lines,
	} {
		if !strings.Contains(pageSection(t, motionPage, heading), said) {
			t.Errorf("%s does not say %q under %q", motionPage, said, heading)
		}
	}
}

func TestThePageOfMotionGivesTheCurveAndNoWait(t *testing.T) {
	t.Parallel()

	section := pageSection(t, motionPage, "## The values")

	for _, shown := range views() {
		for path, token := range motionsOf(t, shown) {
			motion, isTransition := token.Value.(dtcg.Transition)
			if !isTransition {
				continue
			}

			curve := motion.TimingFunction
			said := fmt.Sprintf("Each time has the curve cubic-bezier(%v, %v, %v, %v), ",
				curve.X1, curve.Y1, curve.X2, curve.Y2) + "as CSS writes it, and no wait. "

			if motion.Delay != 0 || !strings.Contains(section, said) {
				t.Errorf("%s in %+v waits %v ms, and %s does not say %q",
					path, shown, motion.Delay, motionPage, said)
			}
		}
	}
}

func TestThePageOfMotionNamesEachTransitionAndTheLongestTimes(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, motionPage), "**Take a whole transition by its name,**")
	got, want := namesInQuotes(item), make([]string, 0)

	for path, token := range motionsOf(t, view{"light", "product", "wide", "full"}) {
		if _, isTransition := token.Value.(dtcg.Transition); isTransition {
			want = append(want, path)
		}
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("%s names the transitions %q, the tokens %q", motionPage, got, want)
	}

	most := longestTimes()

	said := fmt.Sprintf("So nothing lasts over %v ms, nor over %v with less motion.",
		most["full"], most["reduced"])
	if !strings.Contains(item, said) {
		t.Errorf("%s does not say %q", motionPage, said)
	}
}

func TestThePageOfMotionGivesEachLineItsColor(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, motionPage), "**A line that passes takes")

	said := regexp.MustCompile("^`([a-z.]+)`, and one that stays `([a-z.]+)`").
		FindStringSubmatch(item)
	if len(said) == 0 {
		t.Fatalf("%s does not say which color a line takes: %q", motionPage, item)
	}

	for path, words := range map[string]string{
		said[1]: "it passes, and is gone",
		said[2]: "the lines that stay beside an open answer",
	} {
		if !slices.Contains(tokensThatSay(t, words), path) {
			t.Errorf("%s gives a line %s, whose words are not %q", motionPage, path, words)
		}
	}
}

func TestThePageOfMotionBuildsADialogFromTheEdgeInFront(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, motionPage), "**The first line round a dialog")
	got := namesInOrder(item)

	want := slices.Concat(
		tokensThatSay(t, "The edge of the layer that answers"),
		tokensThatSay(t, "Where to look now: in front"),
		tokensThatSay(t, "The middle line, at rest"),
		tokensThatSay(t, "The farthest line, at rest"),
		tokensThatSay(t, "The reading surface"),
		[]string{"<dialog>"},
	)

	if !slices.Equal(got, want) {
		t.Errorf("%s draws a dialog with %q, want %q", motionPage, got, want)
	}
}

func TestThePageOfMotionSaysWhatIsLeftWithLessMotion(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, motionPage), "The lines that stay fade in where they rest,")
	got, want, rests := namesInOrder(item), make([]string, 0), make(map[string]string)

	for path, token := range motionsOf(t, view{"light", "product", "wide", "reduced"}) {
		motion, isTransition := token.Value.(dtcg.Transition)
		if isTransition && motion.Duration > 0 {
			want = append(want, path)
		}

		if token.Alias != "" {
			rests[groupOf(path)] = groupOf(token.Alias)
		}
	}

	for start, rest := range rests {
		want = append(want, start, rest)
	}

	if !slices.Equal(got, want) {
		t.Errorf("%s leaves %q with less motion, the tokens %q", motionPage, got, want)
	}
}

func TestThePageOfMotionSendsToTheRoomOfALine(t *testing.T) {
	t.Parallel()

	item := itemOf(t, readPage(t, motionPage), "**With little room they start nearer,")
	got := namesInOrder(item)

	want := slices.Concat(
		[]string{"motion.line.start"},
		tokensThatSay(t, "the free space is less"),
		tokensThatSay(t, "space kept free"),
	)

	if !slices.Equal(got, want) {
		t.Errorf("%s sends for the room to %q, want %q", motionPage, got, want)
	}
}

func TestThePageOfMotionNamesTheChoiceOfLessMotion(t *testing.T) {
	t.Parallel()

	const setting = "**Follow the setting of the system,**"

	got := namesInOrder(itemOf(t, readPage(t, motionPage), setting))
	want := []string{"prefers-reduced-motion", "reduced-motion", "org.freedesktop.appearance"}

	for _, choice := range load(t).Modifiers() {
		if choice.Name == "motion" {
			want = append(want, slices.DeleteFunc(choice.Contexts, func(name string) bool {
				return name == choice.Default
			})...)
			want = append(want, choice.Name)
		}
	}

	if !slices.Equal(got, want) {
		t.Errorf("%s names the setting by %q, want %q", motionPage, got, want)
	}
}

func columnOf(t *testing.T, column int) map[string]string {
	t.Helper()

	held := make(map[string]string)

	for _, row := range rowsOf(t, motionPage, "## The values") {
		names := strings.Split(strings.ReplaceAll(row[0], "`", ""), ", ")

		values := strings.Split(row[column], ", ")
		if len(values) != len(names) {
			t.Fatalf("%s gives %q the values %q", motionPage, names, values)
		}

		for index, name := range names {
			if held[name] != "" {
				t.Errorf("%s gives %s twice", motionPage, name)
			}

			held[name] = values[index]
		}
	}

	return held
}

func groupOf(path string) string {
	return path[:strings.LastIndex(path, ".")]
}

func motionValuesOf(t *testing.T, shown view) map[string]string {
	t.Helper()

	values := make(map[string]string)

	for path, token := range motionsOf(t, shown) {
		if length, isLength := token.Value.(dtcg.Dimension); isLength {
			values[path] = fmt.Sprintf("%v %s", length.Value, length.Unit)
		} else {
			values[path] = fmt.Sprintf("%v ms", timeOf(token.Value).Duration)
		}
	}

	return values
}
