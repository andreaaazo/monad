// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:funlen,goconst,godoclint,maintidx // Names and fixtures are the specification.
package contrast

import (
	"encoding/json/v2"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestReadPairsGivesEveryMember(t *testing.T) {
	t.Parallel()

	got, err := ReadPairs([]byte(`{
		"$schema": "./any.schema.json",
		"nontext": 45.5,
		"dim": {"least": 24.5, "most": 40.5},
		"rules": [
			{
				"on": ["a.ground", "a.other"],
				"size": 20,
				"token": "a.ink",
				"use": "spot",
				"weight": 500,
				"when": [{"mode": "night"}, {"mode": "day", "place": "home"}],
				"why": "A hint."
			},
			{"on": ["a.ground"], "token": "a.edge", "use": "nontext"},
			{"on": ["a.ground"], "token": "a.dash", "use": "dim"}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}

	want := &Pairs{
		Schema:  "./any.schema.json",
		Nontext: 45.5,
		Dim:     Limits{Least: 24.5, Most: 40.5},
		Rules: []Rule{
			{
				On: []string{
					"a.ground",
					"a.other",
				},
				Size:   20,
				Token:  "a.ink",
				Use:    Spot,
				Weight: 500,
				When:   []dtcg.Input{{"mode": "night"}, {"mode": "day", "place": "home"}},
				Why:    "A hint.",
			},
			{On: []string{"a.ground"}, Token: "a.edge", Use: Nontext},
			{On: []string{"a.ground"}, Token: "a.dash", Use: Dim},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadPairsRefusesWhatWouldLetPairsPass(t *testing.T) {
	t.Parallel()

	const (
		rule  = `{"on":["b"],"token":"a","use":"nontext"}`
		sized = `{"on":["b"],"token":"a","use":"nontext",`
		dash  = `{"on":["b"],"token":"a","use":"dim",`
		dim   = `"dim":{"least":25,"most":40},`
	)

	texts := map[error]string{
		ErrGround:  `contrast: rule without a ground: "a"`,
		ErrNontext: "contrast: no least contrast above 0 for what is no text",
		ErrDim:     "contrast: no limits of what is dim, above 0 and under nontext",
		ErrRules:   "contrast: no rule",
		ErrSized:   `contrast: size or weight of what is no text: "a"`,
		ErrUse:     `contrast: unknown use: "a"`,
	}

	for _, testCase := range []struct {
		want    error
		name    string
		content string
	}{
		{want: ErrNontext, name: "no nontext", content: `{"rules":[` + rule + `]}`},
		{want: ErrNontext, name: "null", content: `{"nontext":null,"rules":[` + rule + `]}`},
		{want: ErrNontext, name: "nontext 0", content: `{"nontext":0,"rules":[` + rule + `]}`},
		{want: ErrNontext, name: "below 0", content: `{"nontext":-1,"rules":[` + rule + `]}`},
		{want: ErrDim, name: "no dim", content: `{"nontext":45,"rules":[` + rule + `]}`},
		{want: ErrDim, name: "dim null", content: `{"nontext":45,"dim":null}`},
		{want: ErrDim, name: "no least", content: `{"nontext":45,"dim":{"most":40}}`},
		{want: ErrDim, name: "no most", content: `{"nontext":45,"dim":{"least":25}}`},
		{want: ErrDim, name: "least 0", content: `{"nontext":45,"dim":{"least":0,"most":40}}`},
		{
			want: ErrDim, name: "one contrast alone",
			content: `{"nontext":45,"dim":{"least":40,"most":40}}`,
		},
		{
			want: ErrDim, name: "as loud as what answers",
			content: `{"nontext":45,"dim":{"least":25,"most":45}}`,
		},
		{
			want: ErrDim, name: "louder than what answers",
			content: `{"nontext":45,"dim":{"least":25,"most":60}}`,
		},
		{want: ErrRules, name: "no rules", content: `{` + dim + `"nontext":45}`},
		{want: ErrRules, name: "rules null", content: `{` + dim + `"nontext":45,"rules":null}`},
		{want: ErrRules, name: "rules empty", content: `{` + dim + `"nontext":45,"rules":[]}`},
		{want: ErrGround, name: "no on", content: `{"token":"a","use":"nontext"}`},
		{want: ErrGround, name: "on null", content: `{"on":null,"token":"a","use":"nontext"}`},
		{want: ErrGround, name: "on empty", content: `{"on":[],"token":"a","use":"nontext"}`},
		{want: ErrGround, name: "first rule", content: `{"token":"a","use":"text"},` + rule},
		{want: ErrGround, name: "second rule", content: rule + `,{"token":"a","use":"text"}`},
		{want: ErrUse, name: "no use", content: `{"on":["b"],"token":"a"}`},
		{want: ErrUse, name: "use null", content: `{"on":["b"],"token":"a","use":null}`},
		{want: ErrUse, name: "use unknown", content: `{"on":["b"],"token":"a","use":"large"}`},
		{want: ErrUse, name: "another case", content: `{"on":["b"],"token":"a","use":"Text"}`},
		{want: ErrSized, name: "size", content: sized + `"size":18}`},
		{want: ErrSized, name: "weight", content: sized + `"weight":400}`},
		{want: ErrSized, name: "size of what is dim", content: dash + `"size":18}`},
		{want: ErrSized, name: "weight of what is dim", content: dash + `"weight":400}`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			content := testCase.content
			if !slices.Contains([]error{ErrNontext, ErrDim, ErrRules}, testCase.want) {
				content = `{` + dim + `"nontext":45,"rules":[` + content + `]}`
			}

			_, err := ReadPairs([]byte(content))
			if !errors.Is(err, testCase.want) || err.Error() != texts[testCase.want] {
				t.Errorf("refused as %v, want %s", err, texts[testCase.want])
			}
		})
	}
}

func TestReadPairsRefusesWhatIsNoFileOfPairs(t *testing.T) {
	t.Parallel()

	for _, content := range []string{
		`{`, `[]`, `{"nontext":"45","rules":[]}`, `{"nontext":45,"nontext":30,"rules":[]}`,
		`{"nontext":45,"rules":[{"on":"b","token":"a","use":"nontext"}]}`,
		`{"nontext":45,"rules":[{"on":["b"],"size":18.5,"token":"a","use":"text"}]}`,
	} {
		_, err := ReadPairs([]byte(content))
		if err == nil || !strings.HasPrefix(err.Error(), "contrast: pairs not readable: ") {
			t.Errorf("%s gives %v, want an error of the decoder", content, err)
		}
	}

	for _, content := range []string{
		`{"nontext":45,"pairs":[]}`,
		`{"nontext":45,"rules":[{"on":["b"],"size":18,"token":"a","use":"text","Weight":500}]}`,
	} {
		_, err := ReadPairs([]byte(content))
		if !errors.Is(err, json.ErrUnknownName) {
			t.Errorf("%s gives %v, want %v", content, err, json.ErrUnknownName)
		}
	}
}

func TestMeasureGivesEachPairOnEachGround(t *testing.T) {
	t.Parallel()

	pairs := &Pairs{Nontext: 51, Rules: []Rule{
		{Token: "sheet", On: []string{"night"}, Use: Nontext},
		{Token: "ink", On: []string{"sheet", "night"}, Use: Body, Size: 40, Weight: 400},
		{Token: "ink", On: []string{"sheet"}, Use: Body, Size: 48, Weight: 400},
		{Token: "ink", On: []string{"sheet"}, Use: Body, Size: 48, Weight: 500},
		{Token: "night", On: []string{"sheet"}, Use: Nontext},
	}}

	got, err := pairs.Measure(nil, someTokens())
	if err != nil {
		t.Fatal(err)
	}

	for index := range got {
		got[index].Lc = math.Round(got[index].Lc*10) / 10
	}

	want := []Pair{
		{Token: "sheet", Ground: "night", Use: Nontext, Lc: -107.9, Least: 51, Most: math.Inf(1)},
		{
			Token: "ink", Ground: "sheet", Use: Body, Size: 40, Weight: 400,
			Lc: 106, Least: 75, Most: 90,
		},
		{Token: "ink", Ground: "night", Use: Body, Size: 40, Weight: 400, Least: 75, Most: 90},
		{
			Token: "ink", Ground: "sheet", Use: Body, Size: 48, Weight: 400,
			Lc: 106, Least: 75, Most: 90,
		},
		{
			Token: "ink", Ground: "sheet", Use: Body, Size: 48, Weight: 500,
			Lc: 106, Least: 75, Most: 90,
		},
		{Token: "night", Ground: "sheet", Use: Nontext, Lc: 106, Least: 51, Most: math.Inf(1)},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestMeasureKeepsWhatIsDimBetweenItsLimits(t *testing.T) {
	t.Parallel()

	pairs := &Pairs{Nontext: 45, Dim: Limits{Least: 25, Most: 40}, Rules: []Rule{
		{Token: "dash", On: []string{"white"}, Use: Dim},
	}}

	for lightness, want := range map[float64]bool{
		0.7684: false, 0.7716: true, 0.8561: true, 0.8592: false,
	} {
		got, err := pairs.Measure(nil, []dtcg.Token{
			{Path: "dash", Value: dtcg.Color{Lightness: lightness}},
			{Path: "white", Value: dtcg.Color{Lightness: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}

		if len(got) != 1 || got[0].Least != 25 || got[0].Most != 40 || got[0].Holds() != want {
			t.Errorf("a dash at %v is %+v, want one pair that holds: %t", lightness, got, want)
		}
	}
}

func TestMeasureJudgesTheContrastUnrounded(t *testing.T) {
	t.Parallel()

	pairs := &Pairs{Nontext: 45, Rules: []Rule{
		{Token: "coal", On: []string{"stone"}, Use: Nontext},
	}}

	got, err := pairs.Measure(nil, []dtcg.Token{
		{Path: "coal", Value: dtcg.Color{Lightness: 0.163757947}},
		{Path: "stone", Value: dtcg.Color{Lightness: 0.656656445}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || math.Round(got[0].Lc*100000) != 4499137 || got[0].Holds() {
		t.Errorf("got %+v, want one pair of 44.99137 that does not hold", got)
	}
}

func TestMeasureTakesTheRulesOfTheInput(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name  string
		taken string
		when  []dtcg.Input
	}{
		{name: "no when", taken: "day home, day work, night home, night work"},
		{
			name: "no input", when: make([]dtcg.Input, 0),
			taken: "day home, day work, night home, night work",
		},
		{
			name: "one input", when: []dtcg.Input{{"mode": "night"}},
			taken: "night home, night work",
		},
		{
			name: "two members of one input", when: []dtcg.Input{{"mode": "day", "place": "work"}},
			taken: "day work",
		},
		{
			name: "two inputs", when: []dtcg.Input{{"mode": "night"}, {"place": "home"}},
			taken: "day home, night home, night work",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := takenBy(t, testCase.when); got != testCase.taken {
				t.Errorf("measured in %s, want %s", got, testCase.taken)
			}
		})
	}
}

func TestMeasureRefusesAnInputThatLeavesOutAChoice(t *testing.T) {
	t.Parallel()

	pairs := &Pairs{Nontext: 45, Rules: []Rule{
		{Token: "ink", On: []string{"sheet"}, Use: Nontext},
		{
			Token: "sheet", On: []string{"ink"}, Use: Nontext,
			When: []dtcg.Input{{"mode": "day"}, {"mode": "night", "place": "work"}},
		},
	}}

	const reason = "contrast: input without a choice that a rule names: "

	for missing, inputs := range map[string][]dtcg.Input{
		`"mode"`:  {nil, {}, {"place": "home"}, {"place": "work"}},
		`"place"`: {{"mode": "night"}, {"mode": "day"}},
	} {
		for _, input := range inputs {
			_, err := pairs.Measure(input, someTokens())
			if !errors.Is(err, ErrInput) || err.Error() != reason+missing {
				t.Errorf("%v gives %v, want %s%s", input, err, reason, missing)
			}
		}
	}
}

func TestMeasureRefusesEachFaultByName(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		want  error
		name  string
		text  string
		rules []Rule
	}{
		{
			want: ErrPath, name: "token that is none",
			text:  `contrast: path that names no whole color: "inc"`,
			rules: []Rule{{Token: "inc", On: []string{"sheet"}, Use: Nontext}},
		},
		{
			want: ErrPath, name: "ground that is none",
			text:  `contrast: path that names no whole color: "shet"`,
			rules: []Rule{{Token: "ink", On: []string{"sheet", "shet"}, Use: Nontext}},
		},
		{
			want: ErrPath, name: "ground that is none before one that is",
			text:  `contrast: path that names no whole color: "shet"`,
			rules: []Rule{{Token: "ink", On: []string{"shet", "sheet"}, Use: Nontext}},
		},
		{
			want: ErrPath, name: "token that is a style",
			text:  `contrast: path that names no whole color: "text"`,
			rules: []Rule{{Token: "text", On: []string{"sheet"}, Use: Nontext}},
		},
		{
			want: ErrPath, name: "ground that is a style",
			text:  `contrast: path that names no whole color: "text"`,
			rules: []Rule{{Token: "ink", On: []string{"text"}, Use: Nontext}},
		},
		{
			want: ErrPath, name: "token that lets something through",
			text:  `contrast: path that names no whole color: "veil"`,
			rules: []Rule{{Token: "veil", On: []string{"sheet"}, Use: Nontext}},
		},
		{
			want: ErrPath, name: "ground that lets something through",
			text:  `contrast: path that names no whole color: "veil"`,
			rules: []Rule{{Token: "ink", On: []string{"veil"}, Use: Nontext}},
		},
		{
			want: ErrPath, name: "no token",
			text:  `contrast: path that names no whole color: ""`,
			rules: []Rule{{On: []string{"sheet"}, Use: Nontext}},
		},
		{
			want: ErrGamut, name: "token outside sRGB",
			text:  `contrast: color outside sRGB: "neon"`,
			rules: []Rule{{Token: "neon", On: []string{"sheet"}, Use: Nontext}},
		},
		{
			want: ErrGamut, name: "ground outside sRGB",
			text:  `contrast: color outside sRGB: "neon"`,
			rules: []Rule{{Token: "ink", On: []string{"neon", "sheet"}, Use: Nontext}},
		},
		{
			want: ErrText, name: "text too small",
			text:  `contrast: text that no contrast makes fit to read: "ink", 15 px at weight 400`,
			rules: []Rule{{Token: "ink", On: []string{"sheet"}, Use: Text, Size: 15, Weight: 400}},
		},
		{
			want: ErrRepeated, name: "ground named twice",
			text:  `contrast: pair measured twice: "ink"`,
			rules: []Rule{{Token: "ink", On: []string{"sheet", "night", "sheet"}, Use: Nontext}},
		},
		{
			want: ErrRepeated, name: "rule written twice",
			text: `contrast: pair measured twice: "ink"`,
			rules: []Rule{
				{Token: "ink", On: []string{"sheet"}, Use: Nontext, Why: "An edge."},
				{Token: "ink", On: []string{"sheet"}, Use: Nontext, Why: "An icon."},
			},
		},
		{
			want: ErrRepeated, name: "rule written again after others",
			text: `contrast: pair measured twice: "ink"`,
			rules: []Rule{
				{Token: "ink", On: []string{"sheet"}, Use: Nontext},
				{Token: "sheet", On: []string{"ink", "night"}, Use: Nontext},
				{Token: "ink", On: []string{"sheet"}, Use: Nontext},
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			pairs := &Pairs{Nontext: 45, Rules: testCase.rules}

			_, err := pairs.Measure(nil, someTokens())
			if !errors.Is(err, testCase.want) || err.Error() != testCase.text {
				t.Errorf("refused as %v, want %s", err, testCase.text)
			}
		})
	}
}

func TestPairHoldsFromItsLeastToItsMost(t *testing.T) {
	t.Parallel()

	for lightness, want := range map[float64]bool{
		0: false, 44.999: false, 45: true, 90: true, 90.001: false,
	} {
		for _, sign := range []float64{1, -1} {
			pair := &Pair{Lc: sign * lightness, Least: 45, Most: 90}
			if got := pair.Holds(); got != want {
				t.Errorf("%v from 45 to 90 holds is %v, want %v", pair.Lc, got, want)
			}
		}
	}
}

func someTokens() []dtcg.Token {
	return []dtcg.Token{
		{Path: "ink", Value: dtcg.Color{}},
		{Path: "neon", Value: dtcg.Color{Lightness: 0.7, Chroma: 0.4, Hue: 150}},
		{Path: "night", Value: dtcg.Color{}},
		{Path: "sheet", Value: dtcg.Color{Lightness: 1}},
		{Path: "text", Value: dtcg.Typography{}},
		{Path: "veil", Value: dtcg.Translucent{Lightness: 1, Alpha: 0.5}},
	}
}

func takenBy(t *testing.T, when []dtcg.Input) string {
	t.Helper()

	pairs := &Pairs{Nontext: 45, Rules: []Rule{
		{Token: "ink", On: []string{"sheet"}, Use: Nontext, When: when},
	}}
	taken := make([]string, 0)

	for _, input := range []dtcg.Input{
		{"mode": "day", "place": "home"},
		{"mode": "day", "place": "work"},
		{"mode": "night", "place": "home"},
		{"mode": "night", "place": "work"},
	} {
		measured, err := pairs.Measure(input, someTokens())
		if err != nil {
			t.Fatal(err)
		}

		for range measured {
			taken = append(taken, input["mode"]+" "+input["place"])
		}
	}

	return strings.Join(taken, ", ")
}
