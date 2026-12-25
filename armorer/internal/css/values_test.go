// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // The table of faults is the specification.
package css

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	valuesOfEachMedium = `
  :root {
    --b-gap: 1.75rem;
    --b-kept: 2px;
    --b-line: dashed;
    --b-room: 33rem;
  }

  [data-place] {
    --b-room: 33rem;
  }

  [data-place="cave"] {
    --b-room: 20rem;
  }

  @media screen and (width < 75.5rem) {
    :root {
      --b-kept: 1px;
      --b-room: 18rem;
    }

    [data-place] {
      --b-room: 18rem;
    }

    [data-place="cave"] {
      --b-room: 16rem;
    }
  }

  @media print {
    :root {
      --b-gap: 12.5px;
      --b-room: 290px;
    }

    [data-place] {
      --b-room: 290px;
    }
  }
}
`
	valuesOfEveryWindow = `
  :root {
    --b-gap: 1.75rem;
    --b-kept: 2px;
    --b-line: dashed;
  }

  @media print {
    :root {
      --b-gap: 12.5px;
    }
  }
}
`
	valuesOfOneContextInOneMedium = `
  :root {
    --b-brim: 3px;
    --b-crest: 5px;
    --b-depth: 7px;
    --b-edge: solid;
    --b-fine: 0.0000123456789rem;
  }

  [data-place] {
    --b-brim: 3px;
    --b-crest: 5px;
    --b-depth: 7px;
  }

  [data-place="cave"] {
    --b-brim: 4px;
  }

  @media screen and (width < 75.5rem) {
    :root {
      --b-brim: 3px;
      --b-crest: 5px;
    }

    [data-place] {
      --b-brim: 3px;
      --b-crest: 5px;
    }

    [data-place="cave"] {
      --b-crest: 6px;
    }
  }

  @media print {
    :root {
      --b-brim: 3px;
      --b-depth: 8px;
    }

    [data-place] {
      --b-brim: 3px;
      --b-depth: 8px;
    }

    [data-place="cave"] {
      --b-depth: 7px;
    }

    [data-place="same"] {
      --b-depth: 7px;
    }

    [data-place="snow"] {
      --b-depth: 7px;
    }
  }
}
`
)

func TestWriteGivesTheValuesOfEachMedium(t *testing.T) {
	t.Parallel()

	reversed := rooms()
	slices.Reverse(reversed)

	for _, permutations := range [][]dtcg.Permutation{rooms(), reversed} {
		checkValues(t, windowed(), permutations, valuesOfEachMedium)
	}
}

func TestWriteGivesOneValueToEveryContextThatAgrees(t *testing.T) {
	t.Parallel()

	permutations := rooms()[:16]
	for index := range permutations {
		permutations[index].Tokens = permutations[index].Tokens[:7]
	}

	checkValues(t, sheet(), permutations, valuesOfEveryWindow)
}

func TestWriteGivesPaperAfterANarrowWindowThatChangesNothing(t *testing.T) {
	t.Parallel()

	permutations := rooms()
	for index := range permutations {
		permutations[index].Tokens = slices.Delete(rooms()[index%16].Tokens, 7, 8)
	}

	checkValues(t, windowed(), permutations, valuesOfEveryWindow)
}

func TestWriteGivesAValueThatOneContextChangesInOneMedium(t *testing.T) {
	t.Parallel()

	permutations := rooms()
	for index, permutation := range permutations {
		brim, crest, depth := 3.0, 5.0, 7.0

		switch permutation.Input["place"] + " on " + permutation.Input["surface"] {
		case "cave on glass":
			brim = 4
		case "cave on slit":
			crest = 6
		case "home on leaf":
			depth = 8
		default:
		}

		permutations[index].Tokens = slices.Concat(permutation.Tokens[:4], []dtcg.Token{
			{Path: "b.brim", Value: dtcg.Dimension{Value: brim, Unit: dtcg.Pixel}},
			{Path: "b.crest", Value: dtcg.Dimension{Value: crest, Unit: dtcg.Pixel}},
			{Path: "b.depth", Value: dtcg.Dimension{Value: depth, Unit: dtcg.Pixel}},
			{Path: "b.edge", Value: dtcg.StrokeStyle("solid")},
			{Path: "b.fine", Value: dtcg.Dimension{Value: 0.0000123456789, Unit: dtcg.Rem}},
			{Path: "b.far", Value: dtcg.Dimension{Value: 75.5, Unit: dtcg.Rem}},
		})
	}

	checkValues(t, windowed(), permutations, valuesOfOneContextInOneMedium)
}

func TestWriteKeepsAValueThatOneViewAloneChanges(t *testing.T) {
	t.Parallel()

	for changed := 0; changed < 24; changed += 2 {
		permutations := rooms()
		for _, theme := range []int{changed, changed + 1} {
			permutations[theme].Tokens[4].Value = dtcg.Dimension{Value: 9, Unit: dtcg.Rem}
		}

		blocks := blocksOf(t, permutations)

		for shown := 0; shown < 24; shown += 2 {
			input := permutations[shown].Input
			want := map[string]string{
				"glass": "1.75rem", "leaf": "12.5px", "slit": "1.75rem",
			}[input["surface"]]

			if shown == changed {
				want = "9rem"
			}

			t.Run(fmt.Sprintf("view %d, %d changed", shown, changed), func(t *testing.T) {
				t.Parallel()

				checkGap(t, blocks, input, want)
			})
		}
	}
}

func TestWriteRefusesAValueWithNoForm(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		change edit
		want   error
		name   string
		says   string
	}{
		{
			name: "a value that follows the theme", want: ErrForm,
			says:   "on glass: home: the mode changes --b-gap, a value with no form in the sheet",
			change: revalue(1, 4, dtcg.Dimension{Value: 1.76, Unit: dtcg.Rem}),
		},
		{
			name: "a value in one theme alone", want: ErrForm,
			says: "on glass: home: the mode changes --b-gap, a value with no form in the sheet",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				permutations[0].Tokens = slices.Delete(permutations[0].Tokens, 4, 5)

				return permutations
			},
		},
		{
			name: "a narrow window with a color from another token", want: ErrViews,
			says:   "on slit: other contexts or colors than on glass: uneven views",
			change: alias(16, "a.ink"),
		},
		{
			name: "no value at all in the first theme", want: ErrForm,
			says: "on glass: home: the mode changes --b-far, a value with no form in the sheet",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				permutations[0].Tokens = permutations[0].Tokens[:4]

				return permutations
			},
		},
		{
			name: "two values that follow the theme", want: ErrForm,
			says: "on glass: home: the mode changes --b-gap, a value with no form in the sheet",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				permutations[1].Tokens[4].Value = dtcg.Dimension{Value: 1.76, Unit: dtcg.Rem}
				permutations[1].Tokens[6].Value = dtcg.StrokeStyle("solid")

				return permutations
			},
		},
		{
			name: "a type with no form", want: ErrForm,
			says:   "b.gap holds a value with no form in the sheet",
			change: revalue(0, 4, dtcg.FontWeight(400)),
		},
		{
			name: "a value with a name the sheet cannot hold", want: ErrName,
			says:   "b.gap-small: a name of other than a to z, 0 to 9 and dots",
			change: repath(4, "b.gap-small"),
		},
		{
			name: "a value on paper alone", want: ErrViews,
			says: "on leaf: cave: --b-tie, not in both this view and home on glass: uneven views",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				for index := 8; index < 16; index++ {
					permutations[index].Tokens = append(permutations[index].Tokens, dtcg.Token{
						Path: "b.tie", Value: dtcg.Dimension{Value: 1, Unit: dtcg.Pixel},
					})
				}

				return permutations
			},
		},
		{
			name: "a value out of a narrow window", want: ErrViews,
			says: "on slit: cave: --b-gap, not in both this view and home on glass: uneven views",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				for index := 16; index < 24; index++ {
					permutations[index].Tokens = slices.Delete(permutations[index].Tokens, 4, 5)
				}

				return permutations
			},
		},
		{
			name: "a narrow window with a color of its own", want: ErrViews,
			says:   "on slit: other contexts or colors than on glass: uneven views",
			change: revalue(16, 2, dtcg.Color{Lightness: 0.51, Chroma: 0.1, Hue: 20}),
		},
		{
			name: "no narrow window", want: ErrViews,
			says: `on slit: no context "home": uneven views`,
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				return permutations[:16]
			},
		},
		{
			name: "a context out of a narrow window", want: ErrViews,
			says: "on slit: other contexts or colors than on glass: uneven views",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				return permutations[:22]
			},
		},
		{
			name: "no default context beside the values", want: ErrViews,
			says: `on glass: no context "home": uneven views`,
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				return permutations[2:]
			},
		},
		{
			name: "a line for the width", want: ErrForm,
			says:   "b.far holds a value with no form in the sheet",
			change: widen(dtcg.StrokeStyle("dashed")),
		},
		{
			name: "a width of zero", want: ErrForm,
			says:   "b.far holds a value with no form in the sheet",
			change: widen(dtcg.Dimension{Value: 0, Unit: dtcg.Rem}),
		},
		{
			name: "no width for the narrow window", want: ErrViews,
			says:   "on glass: cave: not one b.far for slit: uneven views",
			change: repath(8, "b.fat"),
		},
		{
			name: "a value that a modifier more changes", want: ErrViews,
			says: "map[density:one mode:light place:home surface:glass]: " +
				"not one mode, one place and one surface: uneven views",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				permutations[0].Input["density"] = "one"
				permutations[0].Tokens[4].Value = dtcg.Dimension{Value: 1.5, Unit: dtcg.Rem}

				return permutations
			},
		},
		{
			name: "a width that the narrow window changes", want: ErrViews,
			says: "on slit: cave: not one b.far for slit: uneven views",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				for index := 16; index < 24; index++ {
					permutations[index].Tokens[8].Value = dtcg.Dimension{Value: 60, Unit: dtcg.Rem}
				}

				return permutations
			},
		},
		{
			name: "a width that a medium changes", want: ErrViews,
			says: "on leaf: cave: not one b.far for slit: uneven views",
			change: func(permutations []dtcg.Permutation) []dtcg.Permutation {
				for index := 8; index < 16; index++ {
					permutations[index].Tokens[8].Value = dtcg.Dimension{Value: 9, Unit: dtcg.Rem}
				}

				return permutations
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			checkRefusal(t, testCase.change(rooms()), testCase.want, testCase.says)
		})
	}
}

func TestWriteRefusesAFaultInEachView(t *testing.T) {
	t.Parallel()

	for view, permutation := range rooms() {
		surface, place := permutation.Input["surface"], permutation.Input["place"]
		where := "on " + surface + ": " + place + ": "

		checkRefusal(t, revalue(view, 4, dtcg.Dimension{Value: 9, Unit: dtcg.Rem})(rooms()),
			ErrForm, where+"the mode changes --b-gap, a value with no form in the sheet")
		checkRefusal(t, revalue(view, 4, dtcg.FontWeight(400))(rooms()),
			ErrForm, "b.gap holds a value with no form in the sheet")

		if permutation.Input["mode"] == dark {
			continue
		}

		stretched, bare := rooms(), rooms()
		for _, theme := range []int{view, view + 1} {
			stretched[theme].Tokens[8].Value = dtcg.Dimension{Value: 9, Unit: dtcg.Rem}
			bare[theme].Tokens = slices.Delete(bare[theme].Tokens, 4, 5)
		}

		if surface == "glass" && place == "home" {
			where = "on glass: cave: "
		}

		checkRefusal(t, stretched, ErrViews, where+"not one b.far for slit: uneven views")
		checkRefusal(t, bare, ErrViews,
			where+"--b-gap, not in both this view and home on glass: uneven views")
	}
}

func TestWriteRefusesAColorOfItsOwnInEachNarrowView(t *testing.T) {
	t.Parallel()

	other := dtcg.Color{Lightness: 0.51, Chroma: 0.1, Hue: 20}
	for view := 16; view < 24; view++ {
		checkRefusal(t, revalue(view, 2, other)(rooms()),
			ErrViews, "on slit: other contexts or colors than on glass: uneven views")
	}
}

func TestWriteTakesANarrowWindowThatChangesNothingWithNoWidth(t *testing.T) {
	t.Parallel()

	want, err := sheet().Write(level()[:16])
	if err != nil {
		t.Fatal(err)
	}

	got, err := unmeasured().Write(level())
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
}

func TestWriteKeepsTheLengthOfAWidthWithNoNarrowWindow(t *testing.T) {
	t.Parallel()

	permutations := level()[:16]
	for _, permutation := range permutations[8:] {
		permutation.Tokens[8].Value = dtcg.Dimension{Value: 9, Unit: dtcg.Rem}
	}

	want, err := sheet().Write(permutations)
	if err != nil {
		t.Fatal(err)
	}

	own := windowed()
	own.Narrow = ""

	got, err := own.Write(permutations)
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("got %s, %v, want %s", got, err, want)
	}
}

func TestWriteAsksAWidthForWhatANarrowWindowChanges(t *testing.T) {
	t.Parallel()

	for view := 16; view < 24; view++ {
		sized, lined, colored := level(), level(), level()
		for _, theme := range []int{view, view ^ 1} {
			sized[theme].Tokens[4].Value = dtcg.Dimension{Value: 9, Unit: dtcg.Rem}
			lined[theme].Tokens[6].Value = dtcg.StrokeStyle("solid")
		}

		colored[view].Tokens[2].Value = dtcg.Color{Lightness: 0.51, Chroma: 0.1, Hue: 20}

		for says, permutations := range map[string][]dtcg.Permutation{
			"--b-gap is not as on glass, and no width gives it a rule":  sized,
			"--b-line is not as on glass, and no width gives it a rule": lined,
			"other contexts or colors than on glass":                    colored,
		} {
			_, err := unmeasured().Write(permutations)
			if !errors.Is(err, ErrViews) || err.Error() != "on slit: "+says+": uneven views" {
				t.Errorf("view %d: got %v, want %s", view, err, says)
			}
		}
	}
}

func TestWriteNamesTheFirstValueWithNoWidthBeforeAContextThatFollows(t *testing.T) {
	t.Parallel()

	permutations := rooms()
	for _, view := range []int{4, 20} {
		permutations[view].Tokens[2].Value = dtcg.Color{Lightness: 0.51, Chroma: 0.1, Hue: 20}
	}

	want := "on slit: --b-kept is not as on glass, and no width gives it a rule: uneven views"

	_, err := unmeasured().Write(permutations)
	if !errors.Is(err, ErrViews) || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
}

func blocksOf(t *testing.T, permutations []dtcg.Permutation) []block {
	t.Helper()

	held, err := windowed().hold(permutations)
	if err != nil {
		t.Fatal(err)
	}

	blocks, err := windowed().blocks(held)
	if err != nil {
		t.Fatal(err)
	}

	return blocks
}

func checkGap(t *testing.T, blocks []block, input dtcg.Input, want string) {
	t.Helper()

	query := map[string]string{
		"glass": "", "leaf": "@media print", "slit": "@media screen and (width < 75.5rem)",
	}[input["surface"]]
	own := `[data-place="` + input["place"] + `"]`

	if got := gapOf(blocks, query, ":root", "[data-place]", own); got != want {
		t.Errorf("a page has %q, want %s", got, want)
	}

	if got := gapOf(blocks, query, "[data-place]", own); got != want {
		t.Errorf("a section has %q, want %s", got, want)
	}
}

func checkRefusal(t *testing.T, permutations []dtcg.Permutation, want error, says string) {
	t.Helper()

	got, err := windowed().Write(permutations)
	if !errors.Is(err, want) || err.Error() != says || got != nil {
		t.Errorf("got %s and %v, want %s", got, err, says)
	}
}

func checkValues(t *testing.T, own *Sheet, permutations []dtcg.Permutation, want string) {
	t.Helper()

	got, err := own.Write(permutations)
	if err != nil {
		t.Fatal(err)
	}

	if colors := strings.TrimSuffix(written, "}\n"); string(got) != colors+want {
		t.Errorf("got %s", got)
	}
}

func gapOf(blocks []block, query string, selectors ...string) string {
	rules := make([]rule, 0)

	for _, medium := range blocks {
		if medium.Query == "" || medium.Query == query {
			rules = append(rules, medium.Rules...)
		}
	}

	last := ""

	for _, own := range rules {
		index := slices.IndexFunc(own.Values, func(value declaration) bool {
			return value.Name == "--b-gap"
		})
		if index >= 0 && slices.Contains(selectors, own.Selector) {
			last = own.Values[index].Value
		}
	}

	return last
}

func level() []dtcg.Permutation {
	permutations := rooms()
	for index := range 8 {
		permutations[index+16].Tokens = slices.Clone(permutations[index].Tokens)
	}

	return permutations
}

func rooms() []dtcg.Permutation {
	permutations := choices()

	for _, permutation := range choices()[:8] {
		permutation.Input["surface"] = "slit"
		permutations = append(permutations, permutation)
	}

	gap := map[string]dtcg.Dimension{
		"glass": {Value: 1.75, Unit: dtcg.Rem}, "leaf": {Value: 12.5, Unit: dtcg.Pixel},
		"slit": {Value: 1.75, Unit: dtcg.Rem},
	}
	kept := map[string]dtcg.Dimension{
		"glass": {Value: 2, Unit: dtcg.Pixel}, "leaf": {Value: 2, Unit: dtcg.Pixel},
		"slit": {Value: 1, Unit: dtcg.Pixel},
	}
	room := map[string]dtcg.Dimension{
		"glass": {Value: 33, Unit: dtcg.Rem}, "leaf": {Value: 290, Unit: dtcg.Pixel},
		"slit":          {Value: 18, Unit: dtcg.Rem},
		"cave on glass": {Value: 20, Unit: dtcg.Rem}, "cave on slit": {Value: 16, Unit: dtcg.Rem},
	}

	for index, permutation := range permutations {
		surface := permutation.Input["surface"]

		own, found := room[permutation.Input["place"]+" on "+surface]
		if !found {
			own = room[surface]
		}

		permutations[index].Tokens = append(
			permutations[index].Tokens,
			dtcg.Token{Path: "b.gap", Value: gap[surface]},
			dtcg.Token{Path: "b.kept", Value: kept[surface]},
			dtcg.Token{Path: "b.line", Value: dtcg.StrokeStyle("dashed")},
			dtcg.Token{Path: "b.room.$root", Value: own},
			dtcg.Token{Path: "b.far", Value: dtcg.Dimension{Value: 75.5, Unit: dtcg.Rem}},
		)
	}

	return permutations
}

func unmeasured() *Sheet {
	own := windowed()
	own.Width = ""

	return own
}

func widen(value dtcg.Value) edit {
	return func(permutations []dtcg.Permutation) []dtcg.Permutation {
		for _, permutation := range permutations {
			permutation.Tokens[8].Value = value
		}

		return permutations
	}
}

func windowed() *Sheet {
	own := sheet()
	own.Narrow, own.Width = "slit", "b.far"

	return own
}
