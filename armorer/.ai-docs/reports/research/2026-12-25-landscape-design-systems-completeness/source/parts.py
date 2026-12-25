# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import re
import sys

COMPONENTS = {
    "button": r"button",
    "checkbox": r"checkbox(es)?",
    "radio": r"radio(s|-button|-buttons|-group)?",
    "select or combobox": r"select|dropdown|picker|combo-?box|form-combobox|dropdown-combobox|native-select|autosuggest",
    "text field": r"(text-?)?(field|input)|textfield|form-input-group|form-fields",
    "text area": r"text-?area|text-input",
    "form field: label, help, error": r"form|form-?field|form-group|form-control|fieldset|field|label|error-message|form-layout|inline-error",
    "switch": r"toggle|switch|toggle-switch|toggle-button",
    "slider": r"(range-)?slider|range",
    "date": r"date-?picker(-compat|-preview)?|date-input|date-time-picker|calendar",
    "file upload": r"file-(uploader|upload|input)|drop-zone",
    "search": r"search(-field)?|text-filter",
    "link": r"link|anchor",
    "breadcrumb": r"breadcrumbs?(-group)?",
    "tabs": r"tabs|tab-nav|underline-nav|tab-panels",
    "side navigation": r"side-?nav(igation)?|sidebar|nav|nav-list|nav-item|ui-shell-left-panel|navigation-system",
    "pagination": r"pagination",
    "menu": r"menu|action-menu|dropdown-menu|dropdown-disclosure|overflow-menu|button-dropdown|action-list",
    "dialog": r"dialog|modal|modal-dialog|alert-dialog",
    "drawer or panel": r"drawer|sheet|split-panel|panel-layout",
    "tooltip": r"tooltip",
    "popover": r"popover|popup|toggletip|hover-card|inline-dialog",
    "message in the page": r"alert|(notification-|site-)?banner|inline-(message|alert)|section-message|message-bar|notification|flashbar|inset-text|warning-text",
    "toast": r"toast|flag|sonner|notification|flashbar",
    "progress": r"progress(-bar)?|meter",
    "spinner or loading": r"spinner|loading|inline-loading|progress-circle|loading-bar|progress",
    "skeleton": r"skeleton(-loader|-text|-box|-body-text)?",
    "badge or tag": r"badge|tags?|lozenge|status-light|status-indicator|state-label|token",
    "table": r"(data-|dynamic-|index-)?table(-view)?",
    "list": r"list|list-view|contained-list|description-list|resource-list|item|collection|cards",
    "key and value": r"summary-list|description-list|attribute-list|key-value-pairs|structured-list|labeled-value|summary-box",
    "card or container": r"card|tile|container",
    "accordion or disclosure": r"accordion|disclosure|details|collapse|collapsible|expandable-section",
    "steps": r"progress-(indicator|tracker)|step-indicator|steps|wizard|form-multi-step|process-list|task-list|path",
    "empty state": r"empty|empty-state|blankslate|illustrated-message",
    "avatar": r"avatar",
    "divider": r"divider|separator|section-break",
    "tree": r"tree(-view)?|table-tree",
    "code": r"code|code-(snippet|block|view|editor)|markdown",
    "chart": r"chart|data-visualizations|(line|bar|area|cartesian|pie|mixed-line-bar)-chart|charts|dashboard-panel",
    "parts for AI": r"ai-label|ai-components|chat-bubble|prompt-input|message|bubble|trace|questionnaire",
}
PATTERNS = {
    "forms and validation": r"form|validation|question-pages|create$|edit$",
    "loading": r"loading",
    "empty states": r"empty",
    "errors": r"error|problem-with|page-not-found|degraded|service-unavailable",
    "messages": r"notification|messaging|user-feedback|saving-and-feedback",
    "navigation": r"navigat|global-header",
    "search and filter": r"filter|search",
    "deleting": r"destructive|delete$|common-actions",
    "disabled and read only": r"disabled|read-only",
    "data and dashboards": r"data-vis|dashboard|service-dashboard$",
    "onboarding, new features": r"onboarding|feature-discovery|new-features|announcing",
    "disclosure": r"disclosure|show-more|overflow",
    "AI": r"ai-human|agent|duo",
}


def matches(names, pattern, whole):
    test = re.fullmatch if whole else re.search
    return [n for n in names if test(pattern, n)]


def table(title, kinds, systems, part, whole):
    print(f"## {title}: {len(systems)} systems")
    rows = []
    for kind, pattern in kinds.items():
        found = {s: matches(systems[s][part], pattern, whole) for s in systems}
        have = [s for s in systems if found[s]]
        rows.append(
            (len(have), kind, [s for s in systems if not found[s]], found)
        )
    for total, kind, missing, found in sorted(rows, key=lambda r: -r[0]):
        print(
            f"{total:2d} {kind}"
            + (f"; not in: {', '.join(missing)}" if missing else "")
        )
        if "-v" in sys.argv:
            for s, names in found.items():
                print(f"     {s}: {' '.join(names)}")
    print()


def main():
    with open(sys.argv[1]) as source:
        systems = json.load(source)
    for name, parts in systems.items():
        print(
            f"{name}: {len(parts['components'])} components, {len(parts['patterns'])} patterns"
        )
    print()
    table("Components", COMPONENTS, systems, "components", True)
    table(
        "Patterns",
        PATTERNS,
        {n: p for n, p in systems.items() if p["patterns"]},
        "patterns",
        False,
    )


if __name__ == "__main__":
    main()
