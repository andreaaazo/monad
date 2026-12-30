// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // Checks stay linear; every error here already names its cause.
package css

import (
	"bytes"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"github.com/andreaaazo/monad/armorer/internal/dtcg"
)

type oldNames map[string][]string

func takeOldNames(permutations []dtcg.Permutation) ([]dtcg.Permutation, oldNames, error) {
	inUse := slices.Clone(permutations)
	old := make(oldNames)
	paths := make(map[string]string)

	for index, permutation := range permutations {
		err := checkProperties(permutation.Tokens, paths)
		if err == nil {
			err = old.add(permutation.Tokens)
		}

		if err != nil {
			return nil, nil, err
		}

		inUse[index].Tokens = slices.DeleteFunc(
			slices.Clone(permutation.Tokens),
			func(token dtcg.Token) bool { return token.Deprecated != "" },
		)
	}

	return inUse, old, nil
}

func (old oldNames) add(tokens []dtcg.Token) error {
	for _, token := range tokens {
		if token.Deprecated == "" {
			continue
		}

		err := checkName(strings.TrimSuffix(token.Path, root))
		if err != nil {
			return err
		}

		written := property
		if _, isStyle := token.Value.(dtcg.Typography); isStyle {
			written = class
		}

		from, into := written(token.Path), written(token.Alias)
		if from != into && !slices.Contains(old[into], from) {
			old[into] = append(old[into], from)
			slices.Sort(old[into])
		}
	}

	return nil
}

func (old oldNames) beside(values []declaration) []declaration {
	written := make([]declaration, 0, len(values))

	for _, own := range values {
		written = append(written, own)

		for _, name := range old[own.Name] {
			written = append(written, declaration{Name: name, Value: "var(" + own.Name + ")"})
		}
	}

	return written
}

func (old oldNames) check(sheet []byte) error {
	for _, name := range slices.Sorted(maps.Keys(old)) {
		isWritten := regexp.MustCompile(regexp.QuoteMeta(name) + `[^a-z0-9-]`).Match(sheet)

		for _, from := range old[name] {
			if bytes.Contains(sheet, []byte("var("+name+")")) {
				return fmt.Errorf("%s for %s: %w", from, name, ErrOld)
			}

			if !isWritten && groupOf(from) != groupOf(name) {
				return fmt.Errorf("%s: %w %s", from, ErrLost, name)
			}
		}
	}

	return nil
}

func (old oldNames) join(parts *filled) {
	for _, list := range parts.lists() {
		*list = old.beside(*list)
	}

	for _, own := range parts.Blocks {
		for index, written := range own.Rules {
			own.Rules[index].Selector = old.selector(written.Selector)
		}
	}
}

func (old oldNames) selector(text string) string {
	return regexp.MustCompile(`\.[a-z0-9-]+`).ReplaceAllStringFunc(text, func(name string) string {
		if len(old[name]) == 0 {
			return name
		}

		return ":is(" + name + ", " + strings.Join(old[name], ", ") + ")"
	})
}

func (parts *filled) lists() []*[]declaration {
	lists := []*[]declaration{&parts.Roles, &parts.Printed}

	for index := range parts.Sections {
		lists = append(lists, &parts.Sections[index].Roles)
	}

	for _, own := range parts.Blocks {
		for index := range own.Rules {
			lists = append(lists, &own.Rules[index].Values)
		}
	}

	return lists
}

func (parts *filled) write() ([]byte, error) {
	var content bytes.Buffer

	err := template.Must(template.New("sheet").Parse(source)).Execute(&content, parts)
	if err != nil {
		return nil, fmt.Errorf("fill the style sheet: %w", err)
	}

	return content.Bytes(), nil
}

func groupOf(name string) string {
	return strings.Split(strings.TrimLeft(name, ".-"), "-")[0]
}
