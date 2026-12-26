// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Each refusal keeps its name and its words here.
package result

import (
	"errors"
	"fmt"
	"strconv"
)

// The refusals of a result that leaves its contract.
var (
	ErrAbsent  = errors.New("result: a member that the contract asks for is absent")
	ErrChoice  = errors.New("result: a value the contract does not know")
	ErrCount   = errors.New("result: too few or too many")
	ErrEmpty   = errors.New("result: a null, or a text with no word on one line")
	ErrKind    = errors.New("result: no kind of the contract")
	ErrMember  = errors.New("result: a member that this kind does not have")
	ErrNames   = errors.New("result: two things have one name")
	ErrNumber  = errors.New("result: a number that is negative, or that cannot be written")
	ErrPlace   = errors.New("result: a text without the place that the data fills")
	ErrRead    = errors.New("result: not readable")
	ErrRule    = errors.New("result: a rule that asks nothing")
	ErrStop    = errors.New("result: a text with the full stop that its sentence has")
	ErrTyped   = errors.New("result: typed by hand, and the data says it")
	ErrUnnamed = errors.New("result: a claim of a series that is not there")
)

const (
	addIt      = "add it"
	leaveItOut = "leave it out"
)

// RefusalError is a part of a result that leaves the contract: where it stands, what was found
// there, and what to write instead.
type RefusalError struct {
	Cause   error
	Field   string
	Found   string
	Instead string
}

// Error says the refusal in one line.
func (refusal *RefusalError) Error() string {
	if refusal.Found == "" {
		return fmt.Sprintf("%v: %s: %s", refusal.Cause, refusal.Field, refusal.Instead)
	}

	return fmt.Sprintf(
		"%v: %s has %q: %s", refusal.Cause, refusal.Field, refusal.Found, refusal.Instead,
	)
}

// Unwrap gives the name of the refusal.
func (refusal *RefusalError) Unwrap() error {
	return refusal.Cause
}

func at(field string, place int) string {
	return field + "/" + strconv.Itoa(place)
}

func refuse(cause error, field, found, instead string) error {
	return &RefusalError{Cause: cause, Field: "/" + field, Found: found, Instead: instead}
}
