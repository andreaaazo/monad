// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the executable specification.
package ramp

import (
	"errors"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

type newCase struct {
	name  string
	peak  Peak
	round Round
}

func TestNewRefusesRuleThatDoesNotFitItsEnds(t *testing.T) {
	t.Parallel()

	for _, testCase := range []newCase{
		{name: "peak at the dark end", peak: Peak{Chroma: 0.04, Lightness: 0.1}},
		{name: "peak at the light end", peak: Peak{Chroma: 0.04, Lightness: 0.9}},
		{name: "peak as vivid as the light end", peak: Peak{Chroma: 0.02, Lightness: 0.5}},
		{name: "peak more vivid than the dark end only", peak: Peak{Chroma: 0.015, Lightness: 0.5}},
		{name: "no peak", peak: Peak{}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := New(&Rule{Peak: testCase.peak, Round: thousandths()}, dark(), light())
			checkRefusal(t, err, ErrPeak)
		})
	}

	for _, testCase := range []newCase{
		{name: "no multiple of chroma", round: Round{Hue: 0.1}},
		{name: "a multiple of chroma under 0", round: Round{Chroma: -0.001, Hue: 0.1}},
		{name: "a multiple of chroma that is no part of 1", round: Round{Chroma: 0.003, Hue: 0.1}},
		{name: "a multiple of chroma over a tenth", round: Round{Chroma: 1.0 / 9, Hue: 0.1}},
		{
			name:  "a multiple of chroma under a billionth",
			round: Round{Chroma: 1.0 / 1_000_000_001, Hue: 0.1},
		},
		{name: "no multiple of hue", round: Round{Chroma: 0.001}},
		{name: "a multiple of hue over a tenth", round: Round{Chroma: 0.001, Hue: 1.0 / 9}},
		{
			name:  "a multiple of hue under a billionth",
			round: Round{Chroma: 0.001, Hue: 1.0 / 1_000_000_001},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := New(&Rule{Peak: middle(), Round: testCase.round}, dark(), light())
			checkRefusal(t, err, ErrRound)
		})
	}
}

func TestNewRefusesPeakAsVividAsTheDarkEnd(t *testing.T) {
	t.Parallel()

	vivid := dark()
	vivid.Chroma = 0.03

	_, err := New(
		&Rule{Peak: Peak{Chroma: 0.03, Lightness: 0.5}, Round: thousandths()}, vivid, light(),
	)
	checkRefusal(t, err, ErrPeak)

	_, err = New(
		&Rule{Peak: Peak{Chroma: 0.0301, Lightness: 0.5}, Round: thousandths()}, vivid, light(),
	)
	checkRefusal(t, err, nil)
}

func TestNewRefusesSwappedEnds(t *testing.T) {
	t.Parallel()

	_, err := New(&Rule{Peak: middle(), Round: thousandths()}, light(), dark())
	checkRefusal(t, err, ErrPeak)
}

func TestNewTakesRuleAtTheEdges(t *testing.T) {
	t.Parallel()

	for _, testCase := range []newCase{
		{
			name:  "peak past the dark end",
			peak:  Peak{Chroma: 0.04, Lightness: 0.1001},
			round: thousandths(),
		},
		{
			name:  "peak before the light end",
			peak:  Peak{Chroma: 0.04, Lightness: 0.8999},
			round: thousandths(),
		},
		{
			name:  "peak barely more vivid",
			peak:  Peak{Chroma: 0.0201, Lightness: 0.5},
			round: thousandths(),
		},
		{name: "a tenth", peak: middle(), round: Round{Chroma: 0.1, Hue: 0.1}},
		{name: "a billionth", peak: middle(), round: Round{Chroma: 1e-9, Hue: 1e-9}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			_, err := New(&Rule{Peak: testCase.peak, Round: testCase.round}, dark(), light())
			checkRefusal(t, err, nil)
		})
	}
}

func TestAtRunsStraightToThePeakAndDown(t *testing.T) {
	t.Parallel()

	ramp := newRamp(t, middle(), light())

	for _, testCase := range []struct {
		name string
		want dtcg.Color
		step int
	}{
		{name: "dark end", step: 10, want: dtcg.Color{Lightness: 0.1, Chroma: 0.01, Hue: 20}},
		{name: "rising", step: 33, want: dtcg.Color{Lightness: 0.33, Chroma: 0.027, Hue: 31.5}},
		{name: "peak", step: 50, want: dtcg.Color{Lightness: 0.5, Chroma: 0.04, Hue: 40}},
		{name: "falling", step: 71, want: dtcg.Color{Lightness: 0.71, Chroma: 0.03, Hue: 50.5}},
		{name: "light end", step: 90, want: dtcg.Color{Lightness: 0.9, Chroma: 0.02, Hue: 60}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := ramp.At(testCase.step)
			checkRefusal(t, err, nil)

			if got != testCase.want {
				t.Errorf("At(%d) = %+v, want %+v", testCase.step, got, testCase.want)
			}
		})
	}
}

func TestAtRefusesStepPastTheEnds(t *testing.T) {
	t.Parallel()

	ramp := newRamp(t, middle(), light())

	for _, step := range []int{-1, 0, 9, 91, 100} {
		_, err := ramp.At(step)
		checkRefusal(t, err, ErrStep)
	}
}

func TestRefusalsNameTheFault(t *testing.T) {
	t.Parallel()

	_, peak := New(&Rule{Peak: Peak{Chroma: 0.04}, Round: thousandths()}, dark(), light())
	_, round := New(&Rule{Peak: middle(), Round: Round{Chroma: 0.001}}, dark(), light())
	_, step := newRamp(t, middle(), light()).At(9)
	_, gamut := newRamp(t, Peak{Chroma: 0.3, Lightness: 0.5}, light()).At(50)
	_, from := Read([]byte(`{"group":"g","to":"b"}`))
	_, group := Read([]byte(`{"from":"a","to":"b"}`))
	_, end := Read([]byte(`{"from":"a","group":"g"}`))
	_, unknown := Generate(steps(), nil)
	_, name := Generate(steps(), declared("a.steps.mid"))
	_, none := Generate(steps(), declared())

	for _, testCase := range []struct {
		got  error
		want string
	}{
		{got: peak, want: ErrPeak.Error() + ": {Chroma:0.04 Lightness:0}"},
		{got: round, want: ErrRound.Error() + ": {Chroma:0.001 Hue:0}"},
		{got: step, want: ErrStep.Error() + ": 9"},
		{got: gamut, want: ErrGamut.Error() + ": 50"},
		{got: from, want: ErrPath.Error() + ": from"},
		{got: group, want: ErrPath.Error() + ": group"},
		{got: end, want: ErrPath.Error() + ": to"},
		{got: unknown, want: ErrEnd.Error() + ": a.dark"},
		{got: name, want: ErrName.Error() + ": a.steps.mid"},
		{got: none, want: ErrNoStep.Error() + ": a.steps"},
	} {
		if testCase.got == nil || testCase.got.Error() != testCase.want {
			t.Errorf("got %v, want %s", testCase.got, testCase.want)
		}
	}
}

func TestAtRefusesColorOutsideSRGB(t *testing.T) {
	t.Parallel()

	ramp := newRamp(t, Peak{Chroma: 0.3, Lightness: 0.5}, light())

	_, err := ramp.At(50)
	checkRefusal(t, err, ErrGamut)

	_, err = ramp.At(10)
	checkRefusal(t, err, nil)
}

func TestAtRoundsHalfAwayFromZero(t *testing.T) {
	t.Parallel()

	end := light()
	end.Hue = 60.25

	got, err := newRamp(t, middle(), end).At(90)
	checkRefusal(t, err, nil)

	if got.Hue != 60.3 {
		t.Errorf("hue %v, want 60.3", got.Hue)
	}
}

func TestBetweenRoundsOnce(t *testing.T) {
	t.Parallel()

	got := between(0.51, point{at: 0.1015, value: 273.81}, point{at: 0.9934, value: 314.81})
	if got != 292.58845049893483 {
		t.Errorf("got %v, want 292.58845049893483", got)
	}
}

func TestRoundToCountsWholePartsOfOne(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct{ multiple, value, want float64 }{
		{multiple: 1.0 / 93, value: 0.05, want: 0.053763440860215055},
		{multiple: 0.005, value: 0.1175, want: 0.12},
	} {
		if got := roundTo(testCase.multiple, testCase.value); got != testCase.want {
			t.Errorf("got %v, want %v", got, testCase.want)
		}
	}
}

func checkRefusal(t *testing.T, got, want error) {
	t.Helper()

	if !errors.Is(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func dark() dtcg.Color {
	return dtcg.Color{Lightness: 0.1, Chroma: 0.01, Hue: 20}
}

func light() dtcg.Color {
	return dtcg.Color{Lightness: 0.9, Chroma: 0.02, Hue: 60}
}

func middle() Peak {
	return Peak{Chroma: 0.04, Lightness: 0.5}
}

func newRamp(t *testing.T, peak Peak, end dtcg.Color) *Ramp {
	t.Helper()

	ramp, err := New(&Rule{Peak: peak, Round: thousandths()}, dark(), end)
	if err != nil {
		t.Fatal(err)
	}

	return ramp
}

func thousandths() Round {
	return Round{Chroma: 0.001, Hue: 0.1}
}
