// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:goconst,godoclint,maintidx // Test names and fixtures are the specification.
package results

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/andreaaazo/monad/armorer/internal/result"
)

func TestReaderRefusesWhatIsNoResult(t *testing.T) {
	t.Parallel()

	whole := string(encoded(t, example(t, "read")))
	broken := map[string]string{
		"a list": "[]", "a text": `"things"`, "two results": whole + "{}",
		"a letter that is none": strings.Replace(whole, "monados", "monad\xff", 1),
	}

	for size := range len(whole) {
		broken[fmt.Sprintf("the first %d bytes", size)] = whole[:size]
	}

	for name, content := range broken {
		_, err := result.Read([]byte(content))
		if !errors.Is(err, result.ErrRead) {
			t.Errorf("%s: %v, want %v", name, err, result.ErrRead)
		}
	}

	_, err := result.Read([]byte(`{"kind": "things", ` + whole[1:]))

	twice, is := errors.AsType[*result.RefusalError](err)
	if !is || !errors.Is(err, result.ErrRead) || twice.Field != "/kind" {
		t.Errorf("a member that stands twice: %v, want %v at /kind", err, result.ErrRead)
	}
}

func TestReaderKeepsEachNumberAsItIsWritten(t *testing.T) {
	t.Parallel()

	whole := edited(
		t,
		example(t, "read"),
		strings.Split("things/0/runs/0", "/"),
		jsontext.Value("0.1"),
	)

	read, err := result.Read(encoded(t, edited(t, whole, strings.Split("digits", "/"), 2.0)))
	if err != nil {
		t.Fatal(err)
	}

	if tenth := read.Things[0].Runs[0].RatString(); tenth != "1/10" || *read.Digits != 2 {
		t.Errorf("0.1 is read as %s, and 2 digits as %d", tenth, *read.Digits)
	}
}

func TestReaderKeepsAGapAsNoValue(t *testing.T) {
	t.Parallel()

	read, err := result.Read(encoded(t, example(t, "ice")))
	if err != nil {
		t.Fatal(err)
	}

	for index, run := range read.Series[3].Runs {
		if gap := run == nil; gap != (read.Marks[index].Long == "1987") {
			t.Errorf("December %s is read as %v", read.Marks[index].Long, run)
		}
	}
}

func TestReaderTakesEachValueThatTheSchemaLists(t *testing.T) {
	t.Parallel()

	parts := readSchema(t, contract).Definitions
	parts["words/verb"] = parts["words"].Properties["verb"]
	parts["words/direction"] = parts["words"].AnyOf[0].Properties["direction"]
	parts["words/ways"] = parts["words"].AnyOf[0].Properties["ways"]

	for member, part := range parts {
		for _, value := range part.Enum {
			whole := edited(t, example(t, "clock"), strings.Split(member, "/"), value)

			_, err := result.Read(encoded(t, whole))
			if err != nil {
				t.Errorf("the schema lists it, and the reader refuses it: %v", err)
			}
		}
	}
}

func TestRefusalSaysWhatWhereAndWhatToWrite(t *testing.T) {
	t.Parallel()

	late := []string{"choice", "count", "names", "rule", "stop", "typed"}

	for _, one := range edits(t, "refused") {
		content := string(one.content(t))
		_, err := result.Read([]byte(content))

		refusal, is := errors.AsType[*result.RefusalError](err)
		if !is {
			t.Errorf("%s: %v", one.Name, err)

			continue
		}

		want := fmt.Sprintf("%v: %s: %s", refusal.Cause, refusal.Field, refusal.Instead)
		if refusal.Found != "" {
			want = fmt.Sprintf("%v: %s has %q: %s",
				refusal.Cause, refusal.Field, refusal.Found, refusal.Instead)
		}

		measure, named := strings.CutSuffix(err.Error(), ": "+want)
		measured := named && strings.Contains(content, `"measure":`+strconv.Quote(measure))

		if !strings.HasSuffix(err.Error(), want) || !measured && slices.Contains(late, one.Want) {
			t.Errorf("%s: %q does not end with %q, after its measure", one.Name, err, want)
		}
	}
}
