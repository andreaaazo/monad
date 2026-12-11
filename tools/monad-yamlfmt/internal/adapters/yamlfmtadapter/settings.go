// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

//nolint:maintidx // The schema-to-library mapping is intentionally exhaustive.
package yamlfmtadapter

import "github.com/andreaaazo/monad/tools/monad-yamlfmt/internal/config"

func settingsFromRules(
	rules *config.YAMLFmtRulesConfig,
) map[string]any {
	return map[string]any{
		"array_indent":                 rules.ArrayIndent,
		"disable_alias_key_correction": rules.DisableAliasKeyCorrection,
		"disallow_anchors":             rules.DisallowAnchors,
		"drop_merge_tag":               rules.DropMergeTag,
		"eof_newline":                  rules.EOFNewline,
		"force_array_style":            rules.ForceArrayStyle,
		"force_quote_style":            rules.ForceQuoteStyle,
		"include_document_start":       rules.IncludeDocumentStart,
		"indent":                       rules.Indent,
		"indent_root_array":            rules.IndentRootArray,
		"indentless_arrays":            rules.IndentlessArrays,
		"line_ending":                  rules.LineEnding,
		"max_line_length":              rules.MaxLineLength,
		"pad_line_comments":            rules.PadLineComments,
		"retain_line_breaks":           rules.RetainLineBreaks,
		"retain_line_breaks_single":    rules.RetainLineBreaksSingle,
		"scan_folded_as_literal":       rules.ScanFoldedAsLiteral,
		"strip_directives":             rules.StripDirectives,
		"trim_trailing_whitespace":     rules.TrimTrailingWhitespace,
	}
}
