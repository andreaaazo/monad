// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already wraps a refusal.
package result

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	backquote  = "`"
	closest    = 1e-12
	farthest   = 1e15
	fewDigits  = "write a whole number from 0 to 4"
	longest    = 40
	mostDigits = 4
	mostThings = 3
)

type placed struct {
	*Thing

	field string
}

// Read decodes a result, and refuses by name each part that leaves the contract.
func Read(content []byte) (*Result, error) {
	for _, refused := range []func([]byte) error{refuseEmpty, refuseMembers} {
		err := refused(content)
		if err != nil {
			return nil, err
		}
	}

	result := new(Result)

	err := json.Unmarshal(content, result, json.RejectUnknownMembers(true))
	if err != nil {
		return nil, unreadable(err)
	}

	for _, check := range []func() error{
		result.checkChoices, result.checkWords, result.Rule.check, result.checkThings,
	} {
		err = check()
		if err != nil {
			return nil, result.named(err)
		}
	}

	return result, nil
}

// UnmarshalJSON reads the digits of a number as they are written.
func (number *Number) UnmarshalJSON(content []byte) error {
	var size float64

	err := json.Unmarshal(content, &size)
	small := size < closest && (size != 0 || bytes.ContainsAny(content, "eE"))

	if err != nil || small || size >= farthest || len(content) > longest {
		return refuse(ErrNumber, "", string(content), fmt.Sprintf(
			"write a number from %g to under %g, in at most %d characters; a run may be 0 too",
			closest, farthest, longest,
		))
	}

	_, read := number.SetString(string(content))
	if !read {
		return refuse(ErrNumber, "", string(content), "write a decimal number")
	}

	return nil
}

// UnmarshalJSON reads a count, as 2 or as 2.0.
func (whole *Whole) UnmarshalJSON(content []byte) error {
	var number Number

	err := number.UnmarshalJSON(content)
	if err != nil || !number.IsInt() {
		return refuse(ErrNumber, "", string(content), fewDigits)
	}

	*whole = Whole(number.Num().Int64())

	return nil
}

func (number *Number) none() bool {
	return number != nil && number.Sign() == 0
}

func (result *Result) all() []placed {
	all := make([]placed, 0, len(result.Things))
	for index := range result.Things {
		all = append(all, placed{Thing: &result.Things[index], field: at(string(Things), index)})
	}

	return all
}

func (result *Result) checkChoices() error {
	digits := result.Digits

	switch {
	case digits != nil && *digits > mostDigits:
		return refuse(ErrChoice, memberDigits, strconv.Itoa(int(*digits)), fewDigits)
	case !slices.Contains([]string{"", less, more}, result.Better):
		return refuse(ErrChoice, memberBetter, result.Better, "write less or more")
	case !slices.Contains([]string{"", mean, median}, result.Statistic):
		return refuse(ErrChoice, memberStatistic, result.Statistic, "write mean or median")
	default:
		return nil
	}
}

func (result *Result) checkThings() error {
	things := result.all()
	if len(things) == 0 || len(things) > mostThings {
		return refuse(ErrCount, string(Things), strconv.Itoa(len(things)), "write from 1 to 3")
	}

	names := make([][]text, 0, len(things))

	for _, thing := range things {
		err := thing.check()
		if err != nil {
			return err
		}

		names = append(names, thing.names())
	}

	return refuseShared(names)
}

func (result *Result) named(err error) error {
	return fmt.Errorf("%s: %w", result.Measure, err)
}

func (rule *Rule) check() error {
	const above = "write a number above zero, or leave it out"

	switch {
	case rule.Apart == nil:
		return refuse(ErrAbsent, memberRule+"/"+memberApart, "", addIt)
	case rule.Percent.none():
		return refuse(ErrRule, memberRule+"/"+memberPercent, "0", above)
	case rule.Least.none():
		return refuse(ErrRule, memberRule+"/"+memberLeast, "0", above)
	case !*rule.Apart && rule.Percent == nil && rule.Least == nil:
		return refuse(ErrRule, memberRule, "", "ask for runs apart, a percent or a least")
	default:
		return nil
	}
}

func (thing placed) check() error {
	if thing.Name == "" {
		return refuse(ErrAbsent, thing.field+"/"+memberName, "", addIt)
	}

	err := refuseQuoted(thing.names())
	if err != nil {
		return err
	}

	if (thing.Runs != nil) == (thing.Missing != "") || thing.Runs != nil && len(thing.Runs) == 0 {
		return refuse(ErrCount, thing.field, thing.Name,
			"write one of runs and missing, and at least one run")
	}

	return nil
}

func (thing placed) names() []text {
	return []text{
		{field: thing.field + "/" + memberName, words: thing.Name},
		{field: thing.field + "/" + memberShort, words: thing.Short},
		{field: thing.field + "/" + memberSaid, words: thing.Said},
	}
}

func placeOf(pointer jsontext.Pointer) string {
	return strings.TrimPrefix(string(pointer), "/")
}

func refuseEmpty(content []byte) error {
	decoder := jsontext.NewDecoder(bytes.NewReader(content))

	for {
		token, err := decoder.ReadToken()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return unreadable(err)
		}

		err = refuseBlank(decoder, token)
		if err != nil {
			return err
		}
	}
}

// RefuseBlank asks the decoder for the place only when it refuses: the place is as long as the
// file is deep.
func refuseBlank(decoder *jsontext.Decoder, token jsontext.Token) error {
	instead := "write a value, or leave the member out"

	switch {
	case token.Kind() == 'n':
	case token.Kind() == '"' && !oneLine.MatchString(token.String()):
		instead = "write words on one line, with no space at the ends, no character unseen, and " +
			"each letter with its accent as one character"
	default:
		return nil
	}

	return refuse(ErrEmpty, placeOf(decoder.StackPointer()), token.String(), instead)
}

func refuseMembers(content []byte) error {
	members := make(map[string]jsontext.Value)

	err := json.Unmarshal(content, &members)
	if err != nil {
		return unreadable(err)
	}

	var kind Kind

	err = json.Unmarshal(members[memberKind], &kind)
	form, known := shapes()[kind]

	if err != nil || !known {
		return refuse(ErrKind, memberKind, string(kind),
			"write things")
	}

	for _, name := range form.asks {
		if _, there := members[name]; !there {
			return refuse(ErrAbsent, name, "", addIt)
		}
	}

	for _, name := range slices.Sorted(maps.Keys(members)) {
		if !slices.Contains(form.asks, name) && !slices.Contains(form.takes, name) {
			return refuse(
				ErrMember,
				placeOf(jsontext.Pointer("").AppendToken(name)),
				"",
				leaveItOut,
			)
		}
	}

	return nil
}

func refuseQuoted(names []text) error {
	for _, name := range names {
		if strings.Contains(name.words, backquote) {
			return refuse(ErrTyped, name.field, backquote, leaveItOut+", and set code to true")
		}
	}

	return nil
}

func refuseShared(things [][]text) error {
	owners := make(map[string]int)

	for thing, names := range things {
		for _, name := range names {
			lowered := folded(name.words)

			owner, taken := owners[lowered]
			if lowered != "" && taken && owner != thing {
				return refuse(ErrNames, name.field, name.words,
					"write a name that no other has, long, short or said")
			}

			owners[lowered] = thing
		}
	}

	return nil
}

func unreadable(err error) error {
	field, found := "", ""

	if wrong, is := errors.AsType[*json.SemanticError](err); is {
		field, found = placeOf(wrong.JSONPointer), string(wrong.JSONValue)
	}

	if broken, is := errors.AsType[*jsontext.SyntacticError](err); is {
		field = placeOf(broken.JSONPointer)
	}

	if inner, is := errors.AsType[*RefusalError](err); is {
		return refuse(inner.Cause, field, inner.Found, inner.Instead)
	}

	if errors.Is(err, json.ErrUnknownName) {
		return refuse(ErrMember, field, "", leaveItOut)
	}

	return refuse(fmt.Errorf("%w: %w", ErrRead, err), field, found,
		"write one JSON object, with the types of the schema")
}
