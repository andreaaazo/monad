// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

type agreement struct {
	schema contractSchema
	names  []error
}

func (held *agreement) breaks(t *testing.T, name string, content []byte) {
	t.Helper()

	fresh := func() members {
		whole := make(members)

		err := json.Unmarshal(content, &whole)
		if err != nil {
			t.Fatal(err)
		}

		return whole
	}

	places := placesOf("", fresh())
	if len(places) == 0 {
		t.Fatal("no member to break")
	}

	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			t.Parallel()

			for value, broken := range brokenValues() {
				whole := edited(t, fresh(), strings.Split(place, "/")[1:], broken)
				held.check(t, name+place+" "+value, encoded(t, whole))
			}
		})
	}
}

func (held *agreement) check(t *testing.T, name string, content []byte) {
	t.Helper()

	bySchema := held.schema.refuses(content)
	_, byReader := result.Read(content)

	if byReader != nil && !slices.ContainsFunc(held.names, func(refusal error) bool {
		return errors.Is(byReader, refusal)
	}) {
		t.Errorf("%s: refused by no name: %v", name, byReader)
	}

	if (bySchema == nil) != (byReader == nil) {
		t.Errorf("only one refuses %s: the schema says %v, the reader %v", name, bySchema, byReader)
	}
}

func TestReaderRefusesByName(t *testing.T) {
	t.Parallel()

	used, names := make(map[string]bool), refusalNames()

	for _, one := range edits(t, "refused") {
		used[one.Want] = true

		one.refused(t, names)
	}

	for name := range names {
		if !used[name] {
			t.Errorf("no case is refused as %q", name)
		}
	}
}

// Refused wants the refusal that the case names, and no other.
func (one *edit) refused(t *testing.T, names map[string]error) {
	t.Helper()

	content := one.content(t)
	_, err := result.Read(content)

	said, is := errors.AsType[*result.RefusalError](err)
	if !is {
		t.Errorf("%s: %v", one.Name, err)

		return
	}

	for name, refusal := range names {
		if errors.Is(err, refusal) != (name == one.Want) {
			t.Errorf("%s: %v, want it refused as %q alone", one.Name, err, one.Want)
		}
	}

	if field := cmp.Or(one.Field, one.At); said.Field != field || said.Instead == "" ||
		!strings.Contains(said.Instead, one.Says) {
		t.Errorf("%s: the refusal names %q and says %q, want %q and %q",
			one.Name, said.Field, said.Instead, field, one.Says)
	}

	if !one.wrote(string(content), said.Found) {
		t.Errorf("%s: nobody wrote %q there", one.Name, said.Found)
	}
}

// Wrote says whether what a refusal found is what the case wrote: at its place, or anywhere in the
// result when the refusal names another. A count is not written, and an empty text shows nothing.
func (one *edit) wrote(content, found string) bool {
	if one.Want == "count" || one.Want == "empty" {
		return true
	}

	if one.Field == "" {
		content = string(one.To)
	}

	return strings.Contains(content, found) &&
		(one.Want != "typed" || strings.TrimSpace(found) != "")
}

func TestReaderTakesEachExampleAndNothingMore(t *testing.T) {
	t.Parallel()

	for name, whole := range examples(t) {
		_, err := result.Read(encoded(t, whole))
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}

		for place, more := range withMore(t, name) {
			_, err = result.Read(more)
			if !errors.Is(err, result.ErrMember) {
				t.Errorf("%s%s, with a member more: %v", name, place, err)
			}
		}
	}
}

func TestReaderTakesWhatOnlyLooksLikeARefusal(t *testing.T) {
	t.Parallel()

	for _, one := range edits(t, "taken") {
		_, err := result.Read(one.content(t))
		if err != nil {
			t.Errorf("%s: %v", one.Name, err)
		}
	}
}

func TestSchemaAndReaderAgreeOnEveryBrokenMember(t *testing.T) {
	t.Parallel()

	held := agreement{
		schema: readContract(t), names: slices.Collect(maps.Values(refusalNames())),
	}

	for name, whole := range examples(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			held.breaks(t, name, encoded(t, whole))
		})
	}
}

func brokenValues() map[string]any {
	number := func(text string) any { return jsontext.Value(text) }

	return map[string]any{
		"absent": nil, "null": number("null"), "empty": "", "blank": "  ", "text": "zz",
		"zero": 0, "negative": -1, "half": 0.5, "five": 5, "true": true, "false": false,
		"no list": make([]any, 0), "one": []any{"zz"}, "five of them": []any{1, 1, 1, 1, 1},
		"object": members{}, "member": members{"zz": "zz"},
		"compared": "Twice the zz", "counted": "in every zz", "quoted": "z`z",
		"edge": " zz", "end": "zz ",
		"huge": number("1e15"), "under huge": number("999999999999999"),
		"tiny": number("9.9e-13"), "over tiny": number("1e-12"),
		"less": "less", "more": "more",
		"unseen": "zz\u200bzz", "joined": "more-zz",
	}
}

func refusalNames() map[string]error {
	return map[string]error{
		"absent": result.ErrAbsent, "choice": result.ErrChoice, "count": result.ErrCount,
		"empty": result.ErrEmpty, "kind": result.ErrKind, "member": result.ErrMember,
		"names": result.ErrNames, "number": result.ErrNumber,
		"read": result.ErrRead, "rule": result.ErrRule, "typed": result.ErrTyped,
	}
}
