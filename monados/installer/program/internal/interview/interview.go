// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package interview asks the person what a file of a host, or of a person, does
// not say yet, and what it says but does not match the machine.
//
//nolint:maintidx,wrapcheck // One explicit function for each kind of field; group names the field.
package interview

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/andreaaazo/monad/monados/installer/program/internal/machine"
	"github.com/andreaaazo/monad/monados/installer/program/internal/schema"
)

const roleField = "role"

var (
	errNoDisk  = errors.New("there is no other disk to install on")
	errPattern = errors.New("it must match")
	errRole    = errors.New("name one alone, with its settings in braces")
	errTaken   = errors.New("there is already a person with this name")
	errUnknown = errors.New("there is nothing with this name")
	errWorked  = errors.New("the installer works it out, with all that is beside it")
)

// Questioner asks the person.
type Questioner interface {
	Choose(ctx context.Context, question string, options []string) (int, error)
	ChooseSome(ctx context.Context, question string, options []string, least int) ([]int, error)
	Confirm(ctx context.Context, question string) (bool, error)
	Say(message string) error
	Text(ctx context.Context, question string, check func(answer string) error) (string, error)
}

// Interview knows what it does not need to ask.
type Interview struct {
	person  Questioner
	folders map[string]string
	given   map[string]string
	likely  map[string]string
	rest    []map[string]string
	taken   map[string]bool
	facts   *machine.Facts
	release string
	others  Others
}

// Others is who and what the folder already holds: the names that are taken,
// who of them is a real person, to be offered, and what their machines chose.
type Others struct {
	Real   func(ctx context.Context) ([]Person, error)
	Chosen Choices
	People []string
}

// Person is a person of the folder, with the SSH keys that let them in.
type Person struct {
	Keys map[string]string
	Name string
}

type question struct {
	field    *schema.Field
	current  any
	siblings map[string]any
	name     string
	path     string
	known    bool
}

// New returns an Interview. The folders hold, for some text fields, one file
// for each answer that exists.
func New(
	person Questioner,
	facts *machine.Facts,
	release string,
	folders map[string]string,
	others Others,
) *Interview {
	return &Interview{
		facts:   facts,
		folders: folders,
		others:  others,
		person:  person,
		release: release,
		taken:   make(map[string]bool),
	}
}

// Complete returns the current answers with every field of the schema.
func (interview *Interview) Complete(
	ctx context.Context,
	asked *schema.Field,
	current map[string]any,
) (map[string]any, error) {
	answers := make(map[string]any, len(asked.Fields))
	maps.Copy(answers, current)

	if role, hasRole := asked.Fields[roleField]; hasRole {
		if roleErr := interview.settleRole(ctx, role, answers); roleErr != nil {
			return nil, fmt.Errorf(roleField+": %w", roleErr)
		}
	}

	return interview.group(ctx, "", asked, answers)
}

func (interview *Interview) answer(ctx context.Context, asked *question) (any, error) {
	if asked.path == cloudDisk {
		return interview.place(ctx, asked)
	}
	if asked.path == serverDisks {
		return interview.server(ctx, asked)
	}

	switch asked.name {
	case batteryField:
		return interview.battery(ctx, asked)
	case deviceField:
		return interview.device(ctx, asked)
	case releaseField:
		return interview.version(asked), nil
	case typeField:
		return interview.diskType(ctx, asked)
	case userField:
		return interview.user(ctx, asked)
	default:
		return interview.choice(ctx, asked)
	}
}

func (interview *Interview) ask(ctx context.Context, asked *question) (any, error) {
	switch asked.field.Kind {
	case schema.Choice:
		return interview.one(ctx, asked)
	case schema.Group:
		return interview.optional(ctx, asked)
	case schema.List:
		return interview.some(ctx, asked)
	case schema.Switch:
		return interview.person.Confirm(ctx, asked.String())
	case schema.Table:
		return make(map[string]any), nil
	case schema.Text:
		return interview.text(ctx, asked)
	case schema.Variant:
		return interview.variant(ctx, asked)
	case schema.Worked:
		return nil, errWorked
	default:
		return nil, errUnknown
	}
}

func (interview *Interview) choice(ctx context.Context, asked *question) (any, error) {
	if !asked.known {
		if given, isGiven := interview.given[asked.path]; isGiven {
			return given, nil
		}

		return interview.ask(ctx, asked)
	}

	current, isGroup := asked.current.(map[string]any)
	if !isGroup {
		return asked.current, nil
	}

	if asked.field.Kind == schema.Variant {
		return interview.variants(ctx, asked, current)
	}

	return interview.group(ctx, asked.path, asked.field, current)
}

func (interview *Interview) group(
	ctx context.Context,
	path string,
	field *schema.Field,
	current map[string]any,
) (map[string]any, error) {
	answers := make(map[string]any, len(field.Fields))
	maps.Copy(answers, current)

	for _, name := range inOrder(field.Names()) {
		value, known := answers[name]
		asked := &question{
			current:  value,
			field:    field.Fields[name],
			known:    known,
			name:     name,
			path:     join(path, name),
			siblings: answers,
		}

		answer, askErr := interview.answer(ctx, asked)
		if askErr != nil {
			return nil, fmt.Errorf("%s: %w", name, askErr)
		}
		answers[name] = answer
		if name == userField {
			if offerErr := interview.offer(ctx, field, answers); offerErr != nil {
				return nil, fmt.Errorf("the other machines of %v: %w", answer, offerErr)
			}
		}
	}

	return answers, nil
}

func (interview *Interview) one(ctx context.Context, asked *question) (any, error) {
	chosen, askErr := interview.person.Choose(ctx, asked.String(), asked.field.Values)

	return asked.field.Values[chosen], askErr
}

func (interview *Interview) optional(ctx context.Context, asked *question) (any, error) {
	if !asked.field.Optional {
		return interview.group(ctx, asked.path, asked.field, nil)
	}

	wanted, askErr := interview.person.Confirm(ctx, asked.String()+"Is there one?")
	if askErr != nil {
		return nil, askErr
	}
	if !wanted {
		return nil, nil //nolint:nilnil // In a host file this is the value null.
	}

	return interview.group(ctx, asked.path, asked.field, nil)
}

func (interview *Interview) pick(ctx context.Context, asked *question) (map[string]any, error) {
	names := asked.field.Names()

	chosen, askErr := interview.person.Choose(ctx, asked.String(), names)
	if askErr != nil {
		return nil, askErr
	}

	return map[string]any{names[chosen]: make(map[string]any)}, nil
}

func (interview *Interview) settleRole(
	ctx context.Context,
	field *schema.Field,
	answers map[string]any,
) error {
	if _, known := answers[roleField]; !known {
		role, askErr := interview.pick(ctx, &question{field: field, path: roleField})
		if askErr != nil {
			return askErr
		}
		answers[roleField] = role
	}

	roles, isGroup := answers[roleField].(map[string]any)
	role := schema.Role(answers)
	if !isGroup || len(roles) != 1 || field.Fields[role] == nil {
		return fmt.Errorf("%w: %s", errRole, strings.Join(field.Names(), ", "))
	}
	if role == serverRole {
		return interview.lacks()
	}
	if role == workstationRole && interview.facts.BIOS {
		return errBIOS
	}

	return nil
}

func (interview *Interview) some(ctx context.Context, asked *question) (any, error) {
	least := 0
	if asked.field.Required {
		least = 1
	}

	chosen, askErr := interview.person.ChooseSome(ctx, asked.String(), asked.field.Values, least)
	if askErr != nil {
		return nil, askErr
	}

	values := make([]any, 0, len(chosen))
	for _, position := range chosen {
		values = append(values, asked.field.Values[position])
	}

	return values, nil
}

func (interview *Interview) variant(ctx context.Context, asked *question) (any, error) {
	picked, askErr := interview.pick(ctx, asked)
	if askErr != nil {
		return nil, askErr
	}

	return interview.variants(ctx, asked, picked)
}

func (interview *Interview) variants(
	ctx context.Context,
	asked *question,
	current map[string]any,
) (any, error) {
	answers := maps.Clone(current)
	for name, value := range current {
		settings, isSettings := value.(map[string]any)
		field, isKnown := asked.field.Fields[name]
		if !isSettings || !isKnown {
			continue
		}

		answer, askErr := interview.group(ctx, join(asked.path, name), field, settings)
		if askErr != nil {
			return nil, askErr
		}
		answers[name] = answer
	}

	return answers, nil
}

// version keeps the release that the host file has, and gives the one of the image to a new host.
func (interview *Interview) version(asked *question) any {
	if asked.known {
		return asked.current
	}

	return interview.release
}

// String is the question as the person reads it.
func (asked *question) String() string {
	return "\n" + asked.path + "\n" + asked.field.Description + "\n"
}

func join(path, name string) string {
	if path == "" {
		return name
	}

	return path + "." + name
}
