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
	"slices"
)

func (interview *Interview) text(ctx context.Context, asked *question) (any, error) {
	pattern, patternErr := patternOf(asked)
	if patternErr != nil {
		return nil, patternErr
	}

	question := asked.String()
	likely, isLikely := interview.likely[asked.path]
	if isLikely {
		question += fmt.Sprintf(likelyFormat, likely) + interview.unlike(asked.path)
	}
	answer, askErr := interview.person.Text(
		ctx, question+"Answer: ",
		func(typed string) error {
			if isLikely && typed == "" {
				return nil
			}

			return interview.refuse(asked, pattern, typed)
		},
	)
	if askErr != nil {
		return nil, askErr
	}
	if isLikely && answer == "" {
		return likely, nil
	}

	return answer, nil
}

func (interview *Interview) refuse(
	asked *question,
	pattern *regexp.Regexp,
	typed string,
) error {
	if asked.field.Pattern != "" && !pattern.MatchString(typed) {
		return fmt.Errorf("%w %s", errPattern, asked.field.Pattern)
	}
	if asked.name == userField && slices.Contains(interview.others.People, typed) {
		return errTaken
	}

	folder, hasFolder := interview.folders[asked.name]
	if !hasFolder {
		return nil
	}
	found, statErr := os.Stat(filepath.Join(folder, typed))
	if statErr != nil || !found.Mode().IsRegular() {
		return errUnknown
	}

	return nil
}

func patternOf(asked *question) (*regexp.Regexp, error) {
	pattern, patternErr := regexp.Compile("^(?:" + asked.field.Pattern + ")$")
	if patternErr != nil {
		return nil, fmt.Errorf("read its pattern: %w", patternErr)
	}

	return pattern, nil
}
