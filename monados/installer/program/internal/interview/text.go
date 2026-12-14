// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx,wrapcheck // The check stays next to the question; group names the field.
package interview

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

func (interview *Interview) text(ctx context.Context, asked *question) (any, error) {
	pattern, patternErr := regexp.Compile("^(?:" + asked.field.Pattern + ")$")
	if patternErr != nil {
		return nil, fmt.Errorf("read its pattern: %w", patternErr)
	}

	folder, hasFolder := interview.folders[asked.name]
	check := func(typed string) error {
		if asked.field.Pattern != "" && !pattern.MatchString(typed) {
			return fmt.Errorf("%w %s", errPattern, asked.field.Pattern)
		}
		if !hasFolder {
			return nil
		}
		if _, statErr := os.Stat(filepath.Join(folder, typed)); statErr != nil {
			return errUnknown
		}

		return nil
	}

	answer, askErr := interview.person.Text(ctx, asked.String()+"Answer: ", check)
	if askErr != nil {
		return nil, askErr
	}

	return answer, nil
}
