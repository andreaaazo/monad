// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // The sheet, whole, and the literals are the specification.
package css

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

const (
	keyStyle  = 4
	midLength = 8

	stylesOfASheet = `
  .t-key {
    font-family: "Two-Words Mono", monospace;
    font-size: 0.5rem;
    font-style: normal;
    font-variant-ligatures: none;
    font-variant-numeric: normal;
    font-weight: 400;
    letter-spacing: 0em;
    line-height: 1.5;
    overflow-wrap: anywhere;
    text-box: normal;
    text-wrap-style: pretty;
  }

  .t-sign {
    color: inherit;
    font-family: "One", serif;
    font-size: 2rem;
    font-style: normal;
    font-variant-ligatures: normal;
    font-variant-numeric: tabular-nums;
    font-weight: 500;
    letter-spacing: 0.03125em;
    line-height: 1.25;
    overflow-wrap: break-word;
    text-box: normal;
    text-wrap-style: balance;
  }

  .t-sum-2 {
    color: var(--a-mark);
    font-family: "One", sans-serif;
    font-size: clamp(1em, (100cqh - 1lh + 1cap) / 0.75, 3rem);
    font-style: normal;
    font-variant-ligatures: normal;
    font-variant-numeric: proportional-nums;
    font-weight: 600;
    letter-spacing: -0.006667em;
    line-height: 0.5;
    overflow-wrap: break-word;
    text-box: trim-both cap alphabetic;
    text-fit: shrink per-line-all;
    text-wrap-mode: nowrap;
    text-wrap-style: auto;

    @supports not (text-fit: shrink per-line-all) {
      font-size: min(clamp(1em, (100cqh - 1lh + 1cap) / 0.75, 3rem), 100cqi / 0.5);
      text-wrap-mode: wrap;
    }
  }

  @scope ([data-place]) { .t-sign {
    color: inherit;
    font-size: 2rem;
    letter-spacing: 0.03125em;
  } }

  @scope ([data-place="cave"]) { .t-sign {
    color: var(--a-mark);
    font-size: 4rem;
    letter-spacing: 0.015625em;
  } }

  :is(.t-sign, .t-sum-2) .t-key {
    font-size: inherit;
    line-height: inherit;
  }

  :is(.t-key, .t-sum-2) .t-sign {
    font-weight: inherit;
  }

  @media screen and (width < 75.5rem) {
    .t-sign {
      color: inherit;
      font-size: 2rem;
      letter-spacing: 0.03125em;
    }

    @scope ([data-place]) { .t-sign {
      color: inherit;
      font-size: 2rem;
      letter-spacing: 0.03125em;
    } }
  }

  @media screen and (width < 56.5rem) {
    .t-sum-2 {
      font-size: clamp(1em, (1lh + 1cap) / 0.75, 3rem);

      @supports not (text-fit: shrink per-line-all) {
        font-size: min(clamp(1em, (1lh + 1cap) / 0.75, 3rem), 100cqi / 0.5);
      }
    }
  }

  @media print {
    .t-key {
      font-size: 12px;
    }

    .t-sign {
      color: inherit;
      font-size: 25px;
      letter-spacing: 0.0025em;
    }

    .t-sum-2 {
      font-size: 36px;
      letter-spacing: -0.000556em;
    }

    @scope ([data-place]) { .t-sign {
      color: inherit;
      font-size: 25px;
      letter-spacing: 0.0025em;
    } }
  }

  :is(:read-write, textarea) {
    text-wrap-style: stable;
  }
}
`
)

type styleEdit func(token *dtcg.Token, style *dtcg.Typography)

func TestWriteGivesEachStyleAClass(t *testing.T) {
	t.Parallel()

	checkValues(t, styled(), signs(), stylesOfASheet)
}

func TestWriteRefusesAStyleWithNoForm(t *testing.T) {
	t.Parallel()

	for says, change := range map[string]styleEdit{
		`the ink "" is `:            extended(`{"org.other":{"ink":"a.ink"}}`),
		`the ink "a.none" is `:      extended(`{"org.example":{"ink":"a.none"}}`),
		`the ink "a.ink.$root" is `: extended(`{"org.example":{"ink":"a.ink.$root"}}`),
		`the ink "b.far" is `:       extended(`{"org.example":{"ink":"b.far"}}`),
		`the font-variant-numeric of "old" is `: extended(
			`{"org.example":{"figures":"old","ink":"a.ink"}}`,
		),
		`the font-variant-ligatures of "all" is `: extended(
			`{"org.example":{"ink":"a.ink","ligatures":"all"}}`,
		),
		`the text-box of "cap" is `: extended(`{"org.example":{"ink":"a.ink","trim":"cap"}}`),
		`the text-wrap-style of "stable" is `: extended(
			`{"org.example":{"ink":"a.ink","wrap":"stable"}}`,
		),
		`the family [] is `: func(_ *dtcg.Token, style *dtcg.Typography) {
			style.FontFamily = nil
		},
		`the family ["One" "a\"b"] is `: func(_ *dtcg.Token, style *dtcg.Typography) {
			style.FontFamily = dtcg.FontFamily{"One", `a"b`}
		},
		`the size 0rem, the spacing 0rem or the line 1.5 is `: func(
			_ *dtcg.Token, style *dtcg.Typography,
		) {
			style.FontSize.Value = 0
		},
		`the size 0.5rem, the spacing 0px or the line 1.5 is `: func(
			_ *dtcg.Token, style *dtcg.Typography,
		) {
			style.LetterSpacing.Unit = dtcg.Pixel
		},
		`the size 0.5rem, the spacing 0rem or the line 0 is `: func(
			_ *dtcg.Token, style *dtcg.Typography,
		) {
			style.LineHeight = 0
		},
	} {
		t.Run(says, func(t *testing.T) {
			t.Parallel()

			checkStyleRefusal(t, change, ErrForm,
				"in t.key: "+says+"a value with no form in the sheet")
		})
	}
}

func TestWriteRefusesAnInkThatLetsSomethingThrough(t *testing.T) {
	t.Parallel()

	faint := signs()
	for _, permutation := range faint {
		permutation.Tokens[1].Value = dtcg.Translucent{Alpha: 0.5}
	}

	checkStyles(t, faint, ErrForm,
		`in t.key: the ink "a.ink" is a value with no form in the sheet`)
}

func TestWriteRefusesAWidthThatNoStyleCanStandBesideFrom(t *testing.T) {
	t.Parallel()

	const noForm = "b.mid holds a value with no form in the sheet"

	for name, testCase := range map[string]struct {
		change func(token *dtcg.Token)
		want   error
		says   string
		views  []int
	}{
		"a line": {
			change: func(token *dtcg.Token) { token.Value = dtcg.StrokeStyle("dashed") },
			want:   ErrForm, says: noForm, views: []int{0, 1},
		},
		"zero": {
			change: func(token *dtcg.Token) { token.Value = dtcg.Dimension{Unit: dtcg.Rem} },
			want:   ErrForm, says: noForm, views: []int{22, 23},
		},
		"another name": {
			change: func(token *dtcg.Token) { token.Path = "b.middle" },
			want:   ErrViews, says: `on glass: cave: not one "b.mid" for slit: uneven views`,
			views: everyView(),
		},
		"another length on paper": {
			change: longer, want: ErrViews, views: []int{8, 9},
			says: `on leaf: home: not one "b.mid" for slit: uneven views`,
		},
		"another length in one narrow view": {
			change: longer, want: ErrViews, views: []int{20, 21},
			says: `on slit: cave: not one "b.mid" for slit: uneven views`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			permutations := signs()
			for _, index := range testCase.views {
				testCase.change(&permutations[index].Tokens[midLength])
			}

			checkStyles(t, permutations, testCase.want, testCase.says)
		})
	}
}

func TestWriteAsksNoWidthToStandBesideWithNoFittedStyle(t *testing.T) {
	t.Parallel()

	want, err := windowed().Write(rooms())
	if err != nil {
		t.Fatal(err)
	}

	own := windowed()
	own.Beside = "b.mid"

	got, err := own.Write(rooms())
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("got %s and %v, want %s", got, err, want)
	}
}

func TestWriteRefusesAStyleThatFitsNoBox(t *testing.T) {
	t.Parallel()

	for says, edited := range map[string]func(own *Sheet){
		"the capitals of 0 or the width of 0.5 is ":     func(own *Sheet) { own.Capital = 0 },
		"the capitals of -0.75 or the width of 0.5 is ": func(own *Sheet) { own.Capital = -0.75 },
		"the capitals of 0.75 or the width of 0 is ":    func(own *Sheet) { own.Widest = 0 },
		"the capitals of 0.75 or the width of -0.5 is ": func(own *Sheet) { own.Widest = -0.5 },
	} {
		t.Run(says, func(t *testing.T) {
			t.Parallel()

			own := styled()
			edited(own)

			got, err := own.Write(signs())
			if !errors.Is(err, ErrForm) || got != nil ||
				err.Error() != "in t.sum.2: "+says+"a value with no form in the sheet" {
				t.Errorf("got %s and %v, want %s", got, err, says)
			}
		})
	}
}

func TestWriteRefusesAStyleItCannotReadOrName(t *testing.T) {
	t.Parallel()

	slanted := signs()
	change(slanted, extended(`{"org.example":{"ink":"a.ink","slant":"1"}}`))

	got, err := styled().Write(slanted)
	if !errors.Is(err, ErrForm) || got != nil ||
		!strings.HasPrefix(err.Error(), "in t.key: a value with no form in the sheet: ") ||
		!strings.Contains(err.Error(), `"slant"`) {
		t.Errorf("got %s and %v, want the name of the member that nobody knows", got, err)
	}

	checkStyleRefusal(t, func(token *dtcg.Token, _ *dtcg.Typography) {
		token.Path = "t.Key"
	}, ErrName, "t.Key: a name of other than a to z, 0 to 9, and single dots and dashes inside")
}

func TestWriteRefusesAStyleThatAViewLacksOrThatFollowsTheTheme(t *testing.T) {
	t.Parallel()

	lacking := signs()
	for _, index := range []int{2, 3} {
		lacking[index].Tokens = slices.Delete(slices.Clone(lacking[index].Tokens), keyStyle,
			keyStyle+1)
	}

	checkStyles(t, lacking, ErrViews, "on glass: same: .t-key font-family, not in both this view "+
		"and home on glass: uneven views")

	followed := signs()
	change(followed[1:2], func(_ *dtcg.Token, style *dtcg.Typography) { style.LineHeight = 2 })

	checkStyles(t, followed, ErrForm, "on glass: home: the mode changes .t-key line-height, "+
		"a value with no form in the sheet")
}

func change(permutations []dtcg.Permutation, edited styleEdit) {
	for _, permutation := range permutations {
		token := &permutation.Tokens[keyStyle]
		if style, isStyle := token.Value.(dtcg.Typography); isStyle {
			edited(token, &style)
			token.Value = style
		}
	}
}

func checkStyleRefusal(t *testing.T, edited styleEdit, want error, says string) {
	t.Helper()

	permutations := signs()
	change(permutations, edited)
	checkStyles(t, permutations, want, says)
}

func checkStyles(t *testing.T, permutations []dtcg.Permutation, want error, says string) {
	t.Helper()

	got, err := styled().Write(permutations)
	if !errors.Is(err, want) || err.Error() != says || got != nil {
		t.Errorf("got %s and %v, want %s", got, err, says)
	}
}

func everyView() []int {
	views := make([]int, 0, len(signs()))
	for index := range signs() {
		views = append(views, index)
	}

	return views
}

func extended(extensions string) styleEdit {
	return func(token *dtcg.Token, _ *dtcg.Typography) { token.Extensions = []byte(extensions) }
}

func longer(token *dtcg.Token) {
	token.Value = dtcg.Dimension{Value: 57, Unit: dtcg.Rem}
}

func signs() []dtcg.Permutation {
	permutations := choices()

	for _, permutation := range choices()[:8] {
		permutation.Input["surface"] = "slit"
		permutations = append(permutations, permutation)
	}

	for index, permutation := range permutations {
		size, unit := [3]float64{0.5, 2, 3}, dtcg.Rem
		if permutation.Input["surface"] == "leaf" {
			size, unit = [3]float64{12, 25, 36}, dtcg.Pixel
		}

		ink := "a.ink"
		if permutation.Input["place"] == "cave" && permutation.Input["surface"] == "glass" {
			ink, size[1] = "a.mark", 4
		}

		permutations[index].Tokens = append(
			permutations[index].Tokens,
			dtcg.Token{
				Path: "t.key",
				Extensions: []byte(
					`{"org.example":{"ink":"a.ink","ligatures":"none","wrap":"pretty"}}`,
				),
				Value: dtcg.Typography{
					FontFamily: dtcg.FontFamily{"Two-Words Mono", "monospace"},
					FontSize:   dtcg.Dimension{Value: size[0], Unit: unit},
					FontWeight: 400, LineHeight: 1.5,
					LetterSpacing: dtcg.Dimension{Value: 0, Unit: unit},
				},
			},
			dtcg.Token{
				Path: "t.sign.$root",
				Extensions: []byte(`{"org.example":{"figures":"tabular","ink":"` + ink +
					`","wrap":"balance"}}`),
				Value: dtcg.Typography{
					FontFamily: dtcg.FontFamily{"One", "serif"},
					FontSize:   dtcg.Dimension{Value: size[1], Unit: unit},
					FontWeight: 500, LineHeight: 1.25,
					LetterSpacing: dtcg.Dimension{Value: 0.0625, Unit: unit},
				},
			},
			dtcg.Token{
				Path: "t.sum.2",
				Extensions: []byte(`{"org.example":{"figures":"proportional","ink":"a.mark",` +
					`"trim":"cap alphabetic"}}`),
				Value: dtcg.Typography{
					FontFamily: dtcg.FontFamily{"One", "sans-serif"},
					FontSize:   dtcg.Dimension{Value: size[2], Unit: unit},
					FontWeight: 600, LineHeight: 0.5,
					LetterSpacing: dtcg.Dimension{Value: -0.02, Unit: unit},
				},
			},
			dtcg.Token{Path: "b.far", Value: dtcg.Dimension{Value: 75.5, Unit: dtcg.Rem}},
			dtcg.Token{Path: "b.mid", Value: dtcg.Dimension{Value: 56.5, Unit: dtcg.Rem}},
		)
	}

	return permutations
}

func styled() *Sheet {
	own := windowed()
	own.Extension = "org.example"
	own.Machine = "t.key"
	own.Fitted, own.Beside, own.Capital, own.Widest = "t.sum.", "b.mid", 0.75, 0.5
	own.Inner = map[string][]string{
		"t.key": {"line-height", "font-size"}, "t.sign": {"font-weight"},
	}

	return own
}
