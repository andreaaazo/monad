// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and literals are the specification.
package css

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

func TestWriteReadsTheNewNameInAnOldOne(t *testing.T) {
	t.Parallel()

	today, err := growing().Write(seamed(rooms()))
	if err != nil {
		t.Fatal(err)
	}

	want := string(today)
	for target, beside := range map[string]string{
		"a-ink-hover": "$1--a-hover: var(--a-ink-hover);",
		"a-mark":      "$1--a-dot: var(--a-mark);$1--a-sign: var(--a-mark);",
		"b-line":      "$1--b-rule: var(--b-line);",
		"b-room":      "$1--b-side: var(--b-room);",
	} {
		want = regexp.MustCompile(`(\n +)--`+target+`: [^\n]+`).ReplaceAllString(want, "$0"+beside)
	}

	got, err := growing().Write(withOldNames(seamed(rooms()), map[string]string{
		"a.hover": "a.ink.hover", "a.sign.$root": "a.mark", "a.dot": "a.mark",
		"b.rule": "b.line", "b.side": "b.room.$root", "b-gap": "b.gap", "b.wide": "b.far",
		"b.half": "b.mid",
	}))
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != want {
		t.Errorf("got %s", got)
	}
}

func TestWriteGivesAnOldStyleTheRulesOfTheNewOne(t *testing.T) {
	t.Parallel()

	own, permutations := styled(), signs()
	own.Inner["t.su"] = own.Inner["t.sign"]
	delete(own.Inner, "t.sign")

	for _, permutation := range permutations {
		sign := slices.IndexFunc(permutation.Tokens, func(token dtcg.Token) bool {
			return token.Path == "t.sign.$root"
		})
		permutation.Tokens[sign].Path = "t.su.$root"
	}

	checkValues(t, own, withOldNames(permutations, map[string]string{
		"t.code": "t.key", "t.mono": "t.key", "t.name.$root": "t.su.$root", "t.total": "t.sum.2",
	}), strings.NewReplacer(
		".t-key", ":is(.t-key, .t-code, .t-mono)", ".t-sign", ":is(.t-su, .t-name)",
		".t-sum-2", ":is(.t-sum-2, .t-total)",
	).Replace(stylesOfASheet))
}

func TestWriteRefusesAnOldNameThatThePageCannotFollow(t *testing.T) {
	t.Parallel()

	for name, testCase := range map[string]struct {
		old  map[string]string
		want string
	}{
		"the ground, the first of three": {
			map[string]string{"a.old": "a.ink.$root", "a.new": "a.mark", "a.zed": "a.ground"},
			"--a-zed for --a-ground: " + ErrOld.Error(),
		},
		"the ink of a style": {
			map[string]string{"a.old": "a.mark"},
			"--a-old for --a-mark: the sheet draws with it, so no old name can stand for it",
		},
		"a property where the new name has none": {
			map[string]string{"b.old": "b.far", "bc.old": "b.far"},
			"--bc-old: an old name, and the sheet holds no --b-far",
		},
		"the property of another": {
			map[string]string{"b-mid": "b.far"},
			"b.mid and b.far give --b-mid: " + ErrProperty.Error(),
		},
		"a name the sheet cannot hold": {
			map[string]string{"b.Old": "b.far"}, "b.Old: " + ErrName.Error(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := styled().Write(withOldNames(signs(), testCase.old))
			if err == nil || err.Error() != testCase.want || got != nil {
				t.Errorf("got %s and %v, want %s", got, err, testCase.want)
			}
		})
	}
}

func TestWriteRefusesAnOldNameForEachRoleThatTheSheetReads(t *testing.T) {
	t.Parallel()

	for target, want := range map[string]error{
		"a.ground": ErrOld, "a.ink.$root": ErrOld, "a.mark": nil, "a.re": nil, "a.rest": ErrOld,
	} {
		permutations := choices()
		for index, permutation := range permutations {
			permutations[index].Tokens = append(
				permutations[index].Tokens,
				dtcg.Token{Path: "a.re", Value: permutation.Tokens[1].Value},
				dtcg.Token{Path: "a.rest", Value: permutation.Tokens[1].Value},
			)

			if permutation.Input["surface"] == "leaf" {
				permutations[index].Tokens[3].Alias = "a.rest"
			}
		}

		got, err := sheet().Write(withOldNames(permutations, map[string]string{"a.old": target}))
		if !errors.Is(err, want) || (got == nil) != (want != nil) {
			t.Errorf("%s: got %s and %v, want %v", target, got, err, want)
		}
	}
}

func withOldNames(
	permutations []dtcg.Permutation, named map[string]string,
) []dtcg.Permutation {
	for index, permutation := range permutations {
		for _, old := range slices.Backward(slices.Sorted(maps.Keys(named))) {
			target := named[old]
			at := slices.IndexFunc(permutation.Tokens, func(token dtcg.Token) bool {
				return token.Path == target
			})
			permutations[index].Tokens = append(permutations[index].Tokens, dtcg.Token{
				Path: old, Alias: target, Deprecated: "Use it.",
				Value: permutation.Tokens[at].Value,
			})
		}
	}

	return permutations
}
