// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // Comparisons of texts stay linear.
package installation

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

type hardwareReport struct {
	Hardware map[string]json.RawMessage `json:"hardware"`
}

func changes(before, after []byte) ([]string, error) {
	old, oldErr := models(before)
	if oldErr != nil {
		return nil, fmt.Errorf("read the old one: %w", oldErr)
	}

	found, foundErr := models(after)
	if foundErr != nil {
		return nil, fmt.Errorf("read the new one: %w", foundErr)
	}

	return append(missing(old, found, "- "), missing(found, old, "+ ")...), nil
}

func header(written string) string {
	if !strings.HasPrefix(written, "#") {
		written = "# " + strings.ReplaceAll(strings.TrimSpace(license()), "\n", "\n# ") + "\n"
		written = strings.ReplaceAll(written, "# \n", "#\n")
	}

	kept := make([]string, 0)
	for comment := range strings.Lines(written) {
		if !strings.HasPrefix(comment, "#") {
			break
		}
		kept = append(kept, comment)
	}

	return strings.Join(kept, "") + "\n"
}

func license() string {
	return fmt.Sprintf(
		"SPDX-FileCopyrightText: %d Andrea Zorzi\n\nSPDX-License-Identifier: AGPL-3.0-or-later\n",
		time.Now().Year(),
	)
}

func missing(from, against []string, mark string) []string {
	lines := make([]string, 0, len(from))
	for _, model := range from {
		if !slices.Contains(against, model) {
			lines = append(lines, mark+model)
		}
	}

	return lines
}

func models(report []byte) ([]string, error) {
	var decoded hardwareReport
	if decodeErr := json.Unmarshal(report, &decoded); decodeErr != nil {
		return nil, fmt.Errorf("decode the report: %w", decodeErr)
	}

	found := make([]string, 0, len(decoded.Hardware))
	for kind, content := range decoded.Hardware {
		if !strings.HasPrefix(string(content), "[") {
			continue
		}

		var items []map[string]any
		if decodeErr := json.Unmarshal(content, &items); decodeErr != nil {
			return nil, fmt.Errorf("decode %s: %w", kind, decodeErr)
		}
		for _, item := range items {
			found = append(found, kind+": "+nameOf(item))
		}
	}
	slices.Sort(found)

	return slices.Compact(found), nil
}

func nameOf(item map[string]any) string {
	for _, field := range []string{"model", "model_name"} {
		if name, isText := item[field].(string); isText {
			return strings.TrimSpace(name)
		}
	}

	ids := make([]string, 0, len(item))
	for _, field := range []string{"vendor", deviceWord} {
		if id, isID := item[field].(map[string]any); isID && id["hex"] != nil {
			ids = append(ids, fmt.Sprint(id["hex"]))
		}
	}

	return fmt.Sprintf(
		"its name is left out on purpose, as it can hold a serial number; its ids are %v", ids,
	)
}
