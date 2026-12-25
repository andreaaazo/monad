// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package results

import (
	"encoding/json/v2"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

// TestEachRuleIsHeld takes each rule out of the schema, one at a time, and says which of them no
// case notices. Copy it into results/ to run it, with -v. With RULES it tries those alone, against every
// broken member too, which is slower.
func TestEachRuleIsHeld(t *testing.T) {
	raw := readFile(t, contract)
	root, rules := decoded(raw), make([]string, 0)
	rulesOf("", root, false, &rules)

	cases := make([]any, 0)
	for _, list := range []string{"refused", "taken"} {
		for _, one := range edits(t, list) {
			cases = append(cases, decoded(one.content(t)))
		}
	}

	for _, whole := range titled(t) {
		cases = append(cases, decoded(whole))
	}

	for name, whole := range examples(t) {
		cases = append(cases, decoded(encoded(t, whole)))
		for _, more := range withMore(t, name) {
			cases = append(cases, decoded(more))
		}
	}

	for name, whole := range examples(t) {
		for _, place := range placesOf("", whole) {
			if !endsInPlace.MatchString(place) {
				path := strings.Split(place, "/")[1:]
				cases = append(cases, decoded(encoded(t, edited(t, example(t, name), path, nil))))
			}
		}
	}

	if few := os.Getenv("RULES"); few != "" {
		rules = strings.Fields(few)

		for name, whole := range examples(t) {
			for _, place := range placesOf("", whole) {
				for _, value := range brokenValues() {
					path := strings.Split(place, "/")[1:]
					cases = append(cases, decoded(encoded(t, edited(t, example(t, name), path, value))))
				}
			}
		}
	}

	held, answers := readContract(t).held, make([]bool, len(cases))
	for index, one := range cases {
		answers[index] = held.Validate(one) == nil
	}

	var wait sync.WaitGroup

	free, lost := make(chan bool, 12), make([]bool, len(rules))

	for index, rule := range rules {
		free <- true

		wait.Go(func() {
			defer func() { <-free }()

			content, _ := json.Marshal(without(decoded(raw), strings.Split(rule, "/")[1:]))

			schema := new(jsonschema.Schema)
			if schema.UnmarshalJSON(content) != nil {
				return
			}

			looser, err := schema.Resolve(&jsonschema.ResolveOptions{BaseURI: "file:///x"})
			if err != nil {
				return
			}

			lost[index] = true

			for place, one := range cases {
				if (looser.Validate(one) == nil) != answers[place] {
					lost[index] = false

					return
				}
			}
		})
	}

	wait.Wait()

	count := 0

	for index, rule := range rules {
		if lost[index] {
			count++

			t.Log(rule)
		}
	}

	t.Log(len(rules), "rules,", len(cases), "cases,", count, "that no case notices")
}

func decoded(content []byte) any {
	var whole any
	if json.Unmarshal(content, &whole) != nil {
		return nil
	}

	return whole
}

func rulesOf(path string, node any, names bool, rules *[]string) {
	words := []string{
		"$ref", "$schema", "definitions", "description", "items", "properties", "title",
	}

	switch inner := node.(type) {
	case map[string]any:
		for _, name := range slices.Sorted(maps.Keys(inner)) {
			if !names && !slices.Contains(words, name) {
				*rules = append(*rules, path+"/"+name)
			}

			rulesOf(path+"/"+name, inner[name],
				!names && (name == "properties" || name == "definitions"), rules)
		}
	case []any:
		for index := range inner {
			place := path + "/" + strconv.Itoa(index)
			if _, text := inner[index].(string); text && len(inner) > 1 {
				*rules = append(*rules, place)
			}

			rulesOf(place, inner[index], false, rules)
		}
	default:
	}
}

func without(node any, path []string) any {
	switch inner := node.(type) {
	case map[string]any:
		if len(path) == 1 {
			delete(inner, path[0])
		} else {
			inner[path[0]] = without(inner[path[0]], path[1:])
		}

		return inner
	case []any:
		index, _ := strconv.Atoi(path[0])
		if len(path) == 1 {
			return slices.Delete(inner, index, index+1)
		}

		inner[index] = without(inner[index], path[1:])

		return inner
	default:
		return node
	}
}
