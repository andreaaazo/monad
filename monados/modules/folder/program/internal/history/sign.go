// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package history

import (
	"context"
	"fmt"
	"strings"
)

// Last is the last change that the others are given, or none.
func (history *History) Last(ctx context.Context) (string, error) {
	return history.at(ctx, Shared)
}

// Own is the last change on the branch of the owner, or none.
func (history *History) Own(ctx context.Context) (string, error) {
	return history.at(ctx, owned)
}

// Sign gives the others the state of the folder: first each change that the owner
// wrote by hand, with their words, then the rest under the subject. The branch of
// the owner follows, unless they moved it meanwhile.
func (history *History) Sign(ctx context.Context, tree, subject string) (string, error) {
	shared, err := history.Last(ctx)
	if err != nil {
		return "", err
	}
	tip, err := history.Own(ctx)
	if err != nil {
		return "", err
	}
	last, err := history.byHand(ctx, shared, tip)
	if err != nil {
		return "", err
	}
	if last, err = history.rest(ctx, last, tree, subject); err != nil {
		return "", err
	}

	return last, history.give(ctx, last, shared, tip)
}

// Settle makes the index of the owner the one of their branch, so that git restore
// and git status tell the truth.
func (history *History) Settle(ctx context.Context) error {
	same, err := history.git.Answers(ctx, "diff-index", "--cached", "--quiet", owned)
	if err == nil && !same {
		_, err = history.git.Text(ctx, "read-tree", owned)
	}
	if err != nil {
		return fmt.Errorf("the index of the folder: %w", err)
	}

	return nil
}

func (history *History) at(ctx context.Context, name string) (string, error) {
	there, err := history.git.Answers(ctx, "show-ref", "--verify", "--quiet", name)
	if err != nil || !there {
		return "", err //nolint:wrapcheck // Git names itself.
	}

	return history.git.Text(ctx, "rev-parse", "--verify", name) //nolint:wrapcheck // As above.
}

// byHand signs again what the owner wrote after the last change that was given. When
// they took that one away, as by git reset, their work counts by its content alone.
func (history *History) byHand(ctx context.Context, shared, tip string) (string, error) {
	if tip == "" || tip == shared {
		return shared, nil
	}

	words := []string{"rev-list", "--reverse", "--topo-order", tip}
	if shared != "" {
		follows, err := history.git.Answers(ctx, "merge-base", "--is-ancestor", shared, tip)
		if err != nil || !follows {
			return shared, err //nolint:wrapcheck // Git names itself.
		}
		words = append(words, "^"+shared)
	}
	listed, err := history.git.Text(ctx, words...)
	if err != nil {
		return "", fmt.Errorf("the changes by hand: %w", err)
	}

	signed := make(map[string]string)
	for change := range strings.FieldsSeq(listed) {
		if signed[change], err = history.signAgain(ctx, change, signed); err != nil {
			return "", err
		}
	}

	return signed[tip], nil
}

// give moves both names in one step.
func (history *History) give(ctx context.Context, last, shared, tip string) error {
	var moves strings.Builder

	for name, before := range map[string]string{Shared: shared, owned: tip} {
		if before == "" {
			before = strings.Repeat("0", len(last))
		}
		fmt.Fprintf(&moves, "update %s %s %s\n", name, last, before)
	}
	if _, err := history.git.Output(ctx, []byte(moves.String()), "update-ref", "--stdin"); err != nil {
		return fmt.Errorf("a new change is not kept: %w", err)
	}

	return history.Settle(ctx)
}

func (history *History) rest(ctx context.Context, last, tree, subject string) (string, error) {
	words := []string{"commit-tree", "-S", "-m", subject, tree}
	if last != "" {
		same, err := history.git.Answers(ctx, "diff-tree", "--quiet", last, tree)
		if err != nil || same {
			return last, err //nolint:wrapcheck // Git names itself.
		}
		words = append(words, "-p", last)
	}
	change, err := history.git.Text(ctx, words...)
	if err != nil {
		return "", fmt.Errorf("a change is not signed: %w", err)
	}

	return change, nil
}

func (history *History) signAgain(
	ctx context.Context,
	change string,
	signed map[string]string,
) (string, error) {
	said, err := history.git.Output(ctx, nil,
		"show", "--no-patch", "--format=%an%n%ae%n%aI%n%T %P%n%B", change)
	if err != nil {
		return "", fmt.Errorf("a change by hand: %w", err)
	}

	const parts = 5

	told := strings.SplitN(string(said), "\n", parts)
	from := strings.Fields(told[3])
	words := []string{"commit-tree", "-S", "-F", "-", from[0]}
	for _, parent := range from[1:] {
		if again := signed[parent]; again != "" {
			parent = again
		}
		words = append(words, "-p", parent)
	}
	again, err := history.git.With("GIT_AUTHOR_NAME="+told[0], "GIT_AUTHOR_EMAIL="+told[1],
		"GIT_AUTHOR_DATE="+told[2]).Output(ctx, []byte(told[4]), words...)
	if err != nil {
		return "", fmt.Errorf("a change by hand is not signed: %w", err)
	}

	return strings.TrimSpace(string(again)), nil
}
