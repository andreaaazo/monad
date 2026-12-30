// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Both ways to ask Nix stay explicit.
package installation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	aboutFormat    = "%w %s"
	decodeFailure  = "decode: %w"
	jsonFlag       = "--json"
	nixInstantiate = "nix-instantiate"
	addWord        = "add"
	gitProgram     = "git"
	nixProgram     = "nix"
	strictFlag     = "--strict"
	textFlag       = "--argstr"
)

var errNoSize = errors.New("nix gives no size for")

func (installation *Installation) buildOne(
	ctx context.Context,
	derivation string,
) (string, error) {
	printed, buildErr := installation.programs.Read(
		ctx, "", nixProgram, "build", "--no-link", "--print-out-paths", derivation+"^out",
	)
	if buildErr != nil {
		return "", fmt.Errorf("build %s: %w", derivation, buildErr)
	}

	return strings.TrimSpace(string(printed)), nil
}

func (installation *Installation) measure(ctx context.Context, system string) (uint64, error) {
	printed, readErr := installation.programs.Read(
		ctx, "", nixProgram, "path-info", "--closure-size", jsonFlag, "--json-format", "2", system,
	)
	if readErr != nil {
		return 0, fmt.Errorf("ask nix: %w", readErr)
	}

	var measured struct {
		Info map[string]struct {
			ClosureSize uint64 `json:"closureSize"`
		} `json:"info"`
	}
	if decodeErr := json.Unmarshal(printed, &measured); decodeErr != nil {
		return 0, fmt.Errorf(decodeFailure, decodeErr)
	}

	size := measured.Info[filepath.Base(system)].ClosureSize
	if size == 0 {
		return 0, fmt.Errorf(aboutFormat, errNoSize, system)
	}

	return size, nil
}

func (installation *Installation) readNix(
	ctx context.Context,
	value any,
	input string,
	arguments []string,
) error {
	printed, readErr := installation.programs.Read(
		ctx, input, nixInstantiate, append(arguments, jsonFlag, "--option", "pure-eval", "true")...,
	)
	if readErr != nil {
		return fmt.Errorf("evaluate: %w", readErr)
	}

	if decodeErr := json.Unmarshal(printed, value); decodeErr != nil {
		return fmt.Errorf(decodeFailure, decodeErr)
	}

	return nil
}

func expression(text string, arguments ...string) []string {
	return append([]string{"--eval", strictFlag, "--expr", text}, arguments...)
}
